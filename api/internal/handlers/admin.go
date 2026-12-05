package handlers

import (
	"database/sql"
	"net/http"
	"sort"
	"strings"

	"github.com/ArminDashti/knowledge-center-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func getSetting(c *gin.Context, db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRowContext(c.Request.Context(), `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	return value, err
}

func setSetting(db *sql.DB, key, value string) error {
	_, err := db.Exec(`
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

// GetInviteCode returns the current invite code (admin only).
func (a *API) GetInviteCode(c *gin.Context) {
	code, err := getSetting(c, a.db, "invite_code")
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load invite code")
		return
	}
	c.JSON(http.StatusOK, gin.H{"invite_code": code})
}

// UpdateInviteCode sets the invite code (admin only).
func (a *API) UpdateInviteCode(c *gin.Context) {
	var req struct {
		InviteCode string `json:"invite_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}
	code := strings.TrimSpace(req.InviteCode)
	if code == "" {
		writeError(c, http.StatusBadRequest, "invite_code required")
		return
	}
	if err := setSetting(a.db, "invite_code", code); err != nil {
		writeError(c, http.StatusInternalServerError, "could not update invite code")
		return
	}
	c.JSON(http.StatusOK, gin.H{"invite_code": code})
}

// AdminListQuizzes returns all quizzes including disabled (admin).
func (a *API) AdminListQuizzes(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), quizSelect+` ORDER BY name`)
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

// AdminCreateQuiz creates a quiz.
func (a *API) AdminCreateQuiz(c *gin.Context) {
	var req struct {
		Name        string   `json:"name"`
		Title       string   `json:"title"`
		Slug        string   `json:"slug"`
		Category    string   `json:"category"`
		Description string   `json:"description"`
		Attachments []string `json:"attachments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = strings.TrimSpace(req.Title)
	}
	if name == "" {
		writeError(c, http.StatusBadRequest, "title required")
		return
	}
	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		slug = slugify(name)
	} else {
		slug = slugify(slug)
	}
	if slug == "" {
		writeError(c, http.StatusBadRequest, "invalid slug")
		return
	}
	attJSON, err := encodeAttachments(req.Attachments)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid attachments")
		return
	}

	id := uuid.NewString()
	now := nowISO()
	_, err = a.db.ExecContext(c.Request.Context(), `
		INSERT INTO quizzes (id, name, slug, category, description, attachments, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
	`, id, name, slug, strings.TrimSpace(req.Category), strings.TrimSpace(req.Description), attJSON, now, now)
	if err != nil {
		if fmtUniqueViolation(err) {
			writeError(c, http.StatusConflict, "quiz slug already exists")
			return
		}
		writeError(c, http.StatusInternalServerError, "could not create quiz")
		return
	}
	q, err := a.getQuizBySlug(c, slug)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}
	c.JSON(http.StatusCreated, q)
}

// AdminUpdateQuiz patches a quiz by slug.
func (a *API) AdminUpdateQuiz(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	q, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	var req struct {
		Name        *string   `json:"name"`
		Title       *string   `json:"title"`
		Slug        *string   `json:"slug"`
		Category    *string   `json:"category"`
		Description *string   `json:"description"`
		Attachments *[]string `json:"attachments"`
		Enabled     *bool     `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	name := q.Name
	newSlug := q.Slug
	category := q.Category
	desc := q.Description
	enabled := q.Enabled
	attJSON, err := encodeAttachments(q.Attachments)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "invalid attachments")
		return
	}
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
		name = strings.TrimSpace(*req.Title)
	}
	if req.Slug != nil {
		newSlug = slugify(*req.Slug)
		if newSlug == "" {
			writeError(c, http.StatusBadRequest, "invalid slug")
			return
		}
	}
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	if req.Attachments != nil {
		attJSON, err = encodeAttachments(*req.Attachments)
		if err != nil {
			writeError(c, http.StatusBadRequest, "invalid attachments")
			return
		}
	}
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	enabledInt := 0
	if enabled {
		enabledInt = 1
	}
	_, err = a.db.ExecContext(c.Request.Context(), `
		UPDATE quizzes
		SET name = ?, slug = ?, category = ?, description = ?, attachments = ?, enabled = ?, updated_at = ?
		WHERE id = ?
	`, name, newSlug, category, desc, attJSON, enabledInt, nowISO(), q.ID)
	if err != nil {
		if fmtUniqueViolation(err) {
			writeError(c, http.StatusConflict, "quiz slug already exists")
			return
		}
		writeError(c, http.StatusInternalServerError, "could not update quiz")
		return
	}
	q, err = a.getQuizBySlug(c, newSlug)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}
	c.JSON(http.StatusOK, q)
}

// AdminDeleteQuiz deletes a quiz by slug.
func (a *API) AdminDeleteQuiz(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	res, err := a.db.ExecContext(c.Request.Context(), `DELETE FROM quizzes WHERE slug = ?`, slug)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not delete quiz")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

const questionAdminSelect = `
	SELECT id, quiz_id, prompt, option_a, option_b, option_c, option_d, correct_index,
	       question_type, difficulty, sort_order, created_at, updated_at
	FROM questions`

func scanQuestionAdmin(row interface{ Scan(dest ...any) error }) (models.Question, error) {
	var q models.Question
	var correct int
	err := row.Scan(
		&q.ID, &q.QuizID, &q.Prompt, &q.OptionA, &q.OptionB, &q.OptionC, &q.OptionD,
		&correct, &q.QuestionType, &q.Difficulty, &q.SortOrder, &q.CreatedAt, &q.UpdatedAt,
	)
	if err != nil {
		return q, err
	}
	q.CorrectIndex = &correct
	return q, nil
}

func normalizeDifficulty(d string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(d)) {
	case "easy", "medium", "hard":
		return strings.ToLower(strings.TrimSpace(d)), true
	default:
		return "", false
	}
}

func normalizeQuestionType(t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return "multiple_choice"
	}
	return t
}

// AdminListQuestions lists questions for a quiz including answers.
func (a *API) AdminListQuestions(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	quiz, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	rows, err := a.db.QueryContext(c.Request.Context(), questionAdminSelect+`
		WHERE quiz_id = ?
		ORDER BY sort_order, created_at
	`, quiz.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not list questions")
		return
	}
	defer rows.Close()

	out := make([]models.Question, 0)
	for rows.Next() {
		q, err := scanQuestionAdmin(rows)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "could not list questions")
			return
		}
		out = append(out, q)
	}
	c.JSON(http.StatusOK, out)
}

// AdminFindSimilarQuestions returns prompt matches before a create or update.
func (a *API) AdminFindSimilarQuestions(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	quiz, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}
	prompt := strings.TrimSpace(c.Query("prompt"))
	if len(prompt) < 3 {
		writeError(c, http.StatusBadRequest, "prompt must contain at least 3 characters")
		return
	}

	rows, err := a.db.QueryContext(c.Request.Context(), questionAdminSelect+` WHERE quiz_id = ?`, quiz.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not compare questions")
		return
	}
	defer rows.Close()

	type match struct {
		models.Question
		Similarity float64 `json:"similarity"`
	}
	out := make([]match, 0)
	for rows.Next() {
		item, err := scanQuestionAdmin(rows)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "could not compare questions")
			return
		}
		similarity := questionSimilarity(prompt, item.Prompt)
		if similarity >= 0.35 {
			out = append(out, match{Question: item, Similarity: similarity})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Similarity > out[j].Similarity })
	if len(out) > 10 {
		out = out[:10]
	}
	c.JSON(http.StatusOK, out)
}

func questionSimilarity(left, right string) float64 {
	words := func(value string) map[string]struct{} {
		out := make(map[string]struct{})
		for _, word := range strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
			return (r < 'a' || r > 'z') && (r < '0' || r > '9')
		}) {
			if len(word) > 1 {
				out[word] = struct{}{}
			}
		}
		return out
	}
	a, b := words(left), words(right)
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	intersection := 0
	for word := range a {
		if _, ok := b[word]; ok {
			intersection++
		}
	}
	return float64(intersection) / float64(len(a)+len(b)-intersection)
}

// AdminCreateQuestion adds a question to a quiz.
func (a *API) AdminCreateQuestion(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	quiz, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	var req struct {
		Prompt       string `json:"prompt" binding:"required"`
		OptionA      string `json:"option_a" binding:"required"`
		OptionB      string `json:"option_b" binding:"required"`
		OptionC      string `json:"option_c" binding:"required"`
		OptionD      string `json:"option_d" binding:"required"`
		CorrectIndex int    `json:"correct_index"`
		QuestionType string `json:"question_type"`
		Difficulty   string `json:"difficulty"`
		SortOrder    *int   `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}
	if req.CorrectIndex < 0 || req.CorrectIndex > 3 {
		writeError(c, http.StatusBadRequest, "correct_index must be 0-3")
		return
	}
	qType := normalizeQuestionType(req.QuestionType)
	diff := "medium"
	if req.Difficulty != "" {
		var ok bool
		diff, ok = normalizeDifficulty(req.Difficulty)
		if !ok {
			writeError(c, http.StatusBadRequest, "difficulty must be easy, medium, or hard")
			return
		}
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	} else {
		_ = a.db.QueryRowContext(c.Request.Context(), `
			SELECT COALESCE(MAX(sort_order), 0) + 1 FROM questions WHERE quiz_id = ?
		`, quiz.ID).Scan(&sortOrder)
	}

	id := uuid.NewString()
	now := nowISO()
	_, err = a.db.ExecContext(c.Request.Context(), `
		INSERT INTO questions (id, quiz_id, prompt, option_a, option_b, option_c, option_d, correct_index, question_type, difficulty, sort_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, quiz.ID, strings.TrimSpace(req.Prompt), req.OptionA, req.OptionB, req.OptionC, req.OptionD,
		req.CorrectIndex, qType, diff, sortOrder, now, now)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not create question")
		return
	}
	q, err := scanQuestionAdmin(a.db.QueryRowContext(c.Request.Context(), questionAdminSelect+` WHERE id = ?`, id))
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load question")
		return
	}
	c.JSON(http.StatusCreated, q)
}

// AdminUpdateQuestion updates a question.
func (a *API) AdminUpdateQuestion(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	qid := strings.TrimSpace(c.Param("id"))
	quiz, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}

	existing, err := scanQuestionAdmin(a.db.QueryRowContext(c.Request.Context(), questionAdminSelect+`
		WHERE id = ? AND quiz_id = ?
	`, qid, quiz.ID))
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "question not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load question")
		return
	}

	var req struct {
		Prompt       *string `json:"prompt"`
		OptionA      *string `json:"option_a"`
		OptionB      *string `json:"option_b"`
		OptionC      *string `json:"option_c"`
		OptionD      *string `json:"option_d"`
		CorrectIndex *int    `json:"correct_index"`
		QuestionType *string `json:"question_type"`
		Difficulty   *string `json:"difficulty"`
		SortOrder    *int    `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	prompt := existing.Prompt
	optionA, optionB, optionC, optionD := existing.OptionA, existing.OptionB, existing.OptionC, existing.OptionD
	correct := *existing.CorrectIndex
	qType := existing.QuestionType
	diff := existing.Difficulty
	sortOrder := existing.SortOrder
	if req.Prompt != nil {
		prompt = strings.TrimSpace(*req.Prompt)
	}
	if req.OptionA != nil {
		optionA = *req.OptionA
	}
	if req.OptionB != nil {
		optionB = *req.OptionB
	}
	if req.OptionC != nil {
		optionC = *req.OptionC
	}
	if req.OptionD != nil {
		optionD = *req.OptionD
	}
	if req.CorrectIndex != nil {
		if *req.CorrectIndex < 0 || *req.CorrectIndex > 3 {
			writeError(c, http.StatusBadRequest, "correct_index must be 0-3")
			return
		}
		correct = *req.CorrectIndex
	}
	if req.QuestionType != nil {
		qType = normalizeQuestionType(*req.QuestionType)
	}
	if req.Difficulty != nil {
		var ok bool
		diff, ok = normalizeDifficulty(*req.Difficulty)
		if !ok {
			writeError(c, http.StatusBadRequest, "difficulty must be easy, medium, or hard")
			return
		}
	}
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	_, err = a.db.ExecContext(c.Request.Context(), `
		UPDATE questions
		SET prompt = ?, option_a = ?, option_b = ?, option_c = ?, option_d = ?,
		    correct_index = ?, question_type = ?, difficulty = ?, sort_order = ?, updated_at = ?
		WHERE id = ?
	`, prompt, optionA, optionB, optionC, optionD, correct, qType, diff, sortOrder, nowISO(), existing.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not update question")
		return
	}
	q, err := scanQuestionAdmin(a.db.QueryRowContext(c.Request.Context(), questionAdminSelect+` WHERE id = ?`, existing.ID))
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load question")
		return
	}
	c.JSON(http.StatusOK, q)
}

// AdminDeleteQuestion deletes a question.
func (a *API) AdminDeleteQuestion(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	qid := strings.TrimSpace(c.Param("id"))
	quiz, err := a.getQuizBySlug(c, slug)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "quiz not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load quiz")
		return
	}
	res, err := a.db.ExecContext(c.Request.Context(), `
		DELETE FROM questions WHERE id = ? AND quiz_id = ?
	`, qid, quiz.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not delete question")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(c, http.StatusNotFound, "question not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
