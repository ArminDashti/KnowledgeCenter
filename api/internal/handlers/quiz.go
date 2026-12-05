package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ArminDashti/knowledge-center-api/internal/auth"
	"github.com/ArminDashti/knowledge-center-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const quizSelect = `SELECT id, name, slug, category, description, attachments, enabled, created_at, updated_at FROM quizzes`

func scanQuiz(row interface{ Scan(dest ...any) error }) (models.Quiz, error) {
	var q models.Quiz
	var attRaw string
	var enabled int
	err := row.Scan(&q.ID, &q.Name, &q.Slug, &q.Category, &q.Description, &attRaw, &enabled, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		return q, err
	}
	q.Enabled = enabled != 0
	q.Attachments = decodeAttachments(attRaw)
	return q, nil
}

func decodeAttachments(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func encodeAttachments(list []string) (string, error) {
	if list == nil {
		list = []string{}
	}
	clean := make([]string, 0, len(list))
	for _, item := range list {
		item = strings.TrimSpace(item)
		if item != "" {
			clean = append(clean, item)
		}
	}
	raw, err := json.Marshal(clean)
	return string(raw), err
}

func (a *API) getQuizBySlug(c *gin.Context, slug string) (models.Quiz, error) {
	return scanQuiz(a.db.QueryRowContext(c.Request.Context(), quizSelect+` WHERE slug = ?`, slug))
}

// ListQuizzes returns enabled quizzes (public).
func (a *API) ListQuizzes(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), quizSelect+` WHERE enabled = 1 ORDER BY name`)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not list quizzes")
		return
	}
	defer rows.Close()

	out := make([]models.Quiz, 0)
	for rows.Next() {
		q, err := scanQuiz(rows)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "could not list quizzes")
			return
		}
		out = append(out, q)
	}
	c.JSON(http.StatusOK, out)
}

// GetQuiz returns quiz metadata by slug (enabled only).
func (a *API) GetQuiz(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	q, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows || (err == nil && !q.Enabled) {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}
	c.JSON(http.StatusOK, q)
}

// PlayQuiz returns questions without correct answers.
func (a *API) PlayQuiz(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	q, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows || (err == nil && !q.Enabled) {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	rows, err := a.db.QueryContext(c.Request.Context(), `
		SELECT id, quiz_id, prompt, option_a, option_b, option_c, option_d, sort_order
		FROM questions
		WHERE quiz_id = ?
		ORDER BY sort_order, created_at
	`, q.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load questions")
		return
	}
	defer rows.Close()

	questions := make([]gin.H, 0)
	for rows.Next() {
		var id, quizID, prompt, optionA, optionB, optionC, optionD string
		var sortOrder int
		if err := rows.Scan(&id, &quizID, &prompt, &optionA, &optionB, &optionC, &optionD, &sortOrder); err != nil {
			writeError(c, http.StatusInternalServerError, "could not load questions")
			return
		}
		questions = append(questions, gin.H{
			"id":         id,
			"quiz_id":    quizID,
			"prompt":     prompt,
			"option_a":   optionA,
			"option_b":   optionB,
			"option_c":   optionC,
			"option_d":   optionD,
			"sort_order": sortOrder,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"quiz":      q,
		"questions": questions,
	})
}

// SubmitQuiz grades answers and stores a CS score.
func (a *API) SubmitQuiz(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	var req struct {
		Answers []struct {
			QuestionID    string `json:"question_id" binding:"required"`
			SelectedIndex int    `json:"selected_index"`
		} `json:"answers" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	q, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows || (err == nil && !q.Enabled) {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	rows, err := a.db.QueryContext(c.Request.Context(), `
		SELECT id, correct_index FROM questions WHERE quiz_id = ?
	`, q.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load questions")
		return
	}
	defer rows.Close()

	correctMap := map[string]int{}
	for rows.Next() {
		var id string
		var correct int
		if err := rows.Scan(&id, &correct); err != nil {
			writeError(c, http.StatusInternalServerError, "could not load questions")
			return
		}
		correctMap[id] = correct
	}
	if len(correctMap) == 0 {
		writeError(c, http.StatusBadRequest, "quiz has no questions")
		return
	}

	correctCount := 0
	seen := map[string]bool{}
	for _, ans := range req.Answers {
		if seen[ans.QuestionID] {
			continue
		}
		expected, ok := correctMap[ans.QuestionID]
		if !ok {
			writeError(c, http.StatusBadRequest, "unknown question")
			return
		}
		seen[ans.QuestionID] = true
		if ans.SelectedIndex >= 0 && ans.SelectedIndex <= 3 && ans.SelectedIndex == expected {
			correctCount++
		}
	}

	total := len(correctMap)
	userID := auth.UserIDFromContext(c)
	scoreID := uuid.NewString()
	created := nowISO()
	if _, err := a.db.ExecContext(c.Request.Context(), `
		INSERT INTO scores (id, user_id, quiz_id, kind, correct, total, created_at)
		VALUES (?, ?, ?, 'cs', ?, ?, ?)
	`, scoreID, userID, q.ID, correctCount, total, created); err != nil {
		writeError(c, http.StatusInternalServerError, "could not save score")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         scoreID,
		"quiz_id":    q.ID,
		"quiz_slug":  q.Slug,
		"kind":       "cs",
		"correct":    correctCount,
		"total":      total,
		"created_at": created,
	})
}
