package handlers

import (
	"database/sql"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ArminDashti/knowledge-center-api/internal/auth"
	"github.com/ArminDashti/knowledge-center-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type updateAccountRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Username  *string `json:"username"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// UpdateAccount patches the current user's profile fields.
func (a *API) UpdateAccount(c *gin.Context) {
	var req updateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	userID := auth.UserIDFromContext(c)
	user, err := a.getUserByID(c, userID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}

	first := user.FirstName
	last := user.LastName
	username := user.Username
	if req.FirstName != nil {
		first = strings.TrimSpace(*req.FirstName)
	}
	if req.LastName != nil {
		last = strings.TrimSpace(*req.LastName)
	}
	if req.Username != nil {
		u := strings.TrimSpace(*req.Username)
		if u == "" {
			username = nil
		} else {
			username = &u
		}
	}

	_, err = a.db.ExecContext(c.Request.Context(), `
		UPDATE users
		SET first_name = ?, last_name = ?, username = ?, updated_at = ?
		WHERE id = ?
	`, first, last, nullString(username), nowISO(), userID)
	if err != nil {
		if fmtUniqueViolation(err) {
			writeError(c, http.StatusConflict, "username already taken")
			return
		}
		writeError(c, http.StatusInternalServerError, "could not update account")
		return
	}

	user, err = a.getUserByID(c, userID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	c.JSON(http.StatusOK, a.userPublic(user))
}

// UploadAvatar stores a profile picture for the current user.
func (a *API) UploadAvatar(c *gin.Context) {
	userID := auth.UserIDFromContext(c)
	file, err := c.FormFile("avatar")
	if err != nil {
		writeError(c, http.StatusBadRequest, "avatar file required")
		return
	}
	if file.Size > 2<<20 {
		writeError(c, http.StatusBadRequest, "avatar too large (max 2MB)")
		return
	}

	ext := safeExt(file.Filename)
	rel := avatarRelPath(userID, ext)
	abs := absUpload(a.cfg.UploadDir, rel)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		writeError(c, http.StatusInternalServerError, "could not store avatar")
		return
	}

	src, err := file.Open()
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not read upload")
		return
	}
	defer src.Close()

	dst, err := os.Create(abs)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not store avatar")
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		writeError(c, http.StatusInternalServerError, "could not store avatar")
		return
	}

	if _, err = a.db.ExecContext(c.Request.Context(), `
		UPDATE users SET avatar_path = ?, updated_at = ? WHERE id = ?
	`, rel, nowISO(), userID); err != nil {
		writeError(c, http.StatusInternalServerError, "could not update avatar")
		return
	}

	user, err := a.getUserByID(c, userID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	c.JSON(http.StatusOK, a.userPublic(user))
}

// ChangePassword updates the current user's password.
func (a *API) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	userID := auth.UserIDFromContext(c)
	user, err := a.getUserByID(c, userID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		writeError(c, http.StatusForbidden, "current password is incorrect")
		return
	}

	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not hash password")
		return
	}
	if _, err = a.db.ExecContext(c.Request.Context(), `
		UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?
	`, hash, nowISO(), userID); err != nil {
		writeError(c, http.StatusInternalServerError, "could not update password")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// DeleteAccount removes the current user and related data.
func (a *API) DeleteAccount(c *gin.Context) {
	userID := auth.UserIDFromContext(c)
	user, err := a.getUserByID(c, userID)
	if err != nil && err != sql.ErrNoRows {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	if user.AvatarPath != nil {
		_ = os.Remove(absUpload(a.cfg.UploadDir, *user.AvatarPath))
	}
	if _, err = a.db.ExecContext(c.Request.Context(), `DELETE FROM users WHERE id = ?`, userID); err != nil {
		writeError(c, http.StatusInternalServerError, "could not delete account")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GetProfile returns a public profile by username with recent scores.
func (a *API) GetPublicProfile(c *gin.Context) {
	username := strings.TrimSpace(c.Param("username"))
	if username == "" {
		writeError(c, http.StatusBadRequest, "username required")
		return
	}

	user, err := scanUser(a.db.QueryRowContext(c.Request.Context(), userSelect+` WHERE username = ?`, username))
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "profile not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load profile")
		return
	}

	rows, err := a.db.QueryContext(c.Request.Context(), `
		SELECT s.id, s.user_id, s.kind, COALESCE(s.quiz_id, ''), COALESCE(q.slug, ''), s.correct, s.total, s.created_at
		FROM scores s
		LEFT JOIN quizzes q ON q.id = s.quiz_id
		WHERE s.user_id = ?
		ORDER BY s.created_at DESC
		LIMIT 50
	`, user.ID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load scores")
		return
	}
	defer rows.Close()

	scores := make([]models.Score, 0)
	for rows.Next() {
		var s models.Score
		if err := rows.Scan(&s.ID, &s.UserID, &s.Kind, &s.QuizID, &s.QuizSlug, &s.Correct, &s.Total, &s.CreatedAt); err != nil {
			writeError(c, http.StatusInternalServerError, "could not load scores")
			return
		}
		scores = append(scores, s)
	}

	c.JSON(http.StatusOK, gin.H{
		"username":   derefString(user.Username),
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"avatar_url": a.avatarURL(user.AvatarPath),
		"scores":     scores,
	})
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ListScores returns the public geography scoreboard.
func (a *API) ListScores(c *gin.Context) {
	quizType := strings.TrimSpace(c.Query("quiz_type"))
	if quizType != "" && quizType != "flag" && quizType != "map" {
		writeError(c, http.StatusBadRequest, "quiz_type must be flag or map")
		return
	}

	limit := 50
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(c, http.StatusBadRequest, "invalid limit")
			return
		}
		if n > 100 {
			n = 100
		}
		limit = n
	}

	query := `
		SELECT s.id, u.username, s.kind, COALESCE(q.slug, ''), s.correct, s.total, s.created_at
		FROM scores s
		INNER JOIN users u ON u.id = s.user_id
		LEFT JOIN quizzes q ON q.id = s.quiz_id
		WHERE u.username IS NOT NULL
	`
	args := make([]any, 0, 2)
	if quizType != "" {
		query += ` AND s.kind IN ('geo_flag', 'geo_map') AND s.kind = ?`
		args = append(args, "geo_"+quizType)
	}
	query += ` ORDER BY s.correct DESC, s.created_at DESC LIMIT ?`
	args = append(args, limit)

	rows, err := a.db.QueryContext(c.Request.Context(), query, args...)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load scores")
		return
	}
	defer rows.Close()

	out := make([]gin.H, 0)
	for rows.Next() {
		var id, username, kind, quizSlug string
		var correct, total int
		var createdAt string
		if err := rows.Scan(&id, &username, &kind, &quizSlug, &correct, &total, &createdAt); err != nil {
			writeError(c, http.StatusInternalServerError, "could not load scores")
			return
		}
		out = append(out, gin.H{
			"id":         id,
			"username":   username,
			"kind":       kind,
			"quiz_type":  strings.TrimPrefix(kind, "geo_"),
			"quiz_slug":  quizSlug,
			"correct":    correct,
			"total":      total,
			"created_at": createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		writeError(c, http.StatusInternalServerError, "could not load scores")
		return
	}
	c.JSON(http.StatusOK, out)
}

// CreateScore stores a geography quiz score for the current user.
func (a *API) CreateScore(c *gin.Context) {
	var req struct {
		QuizType string `json:"quiz_type" binding:"required"`
		Correct  int    `json:"correct"`
		Total    int    `json:"total"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}
	if req.QuizType != "flag" && req.QuizType != "map" {
		writeError(c, http.StatusBadRequest, "quiz_type must be flag or map")
		return
	}
	if req.Correct < 0 || req.Total <= 0 || req.Correct > req.Total {
		writeError(c, http.StatusBadRequest, "invalid score values")
		return
	}

	userID := auth.UserIDFromContext(c)
	kind := "geo_" + req.QuizType
	id := uuid.NewString()
	created := nowISO()
	if _, err := a.db.ExecContext(c.Request.Context(), `
		INSERT INTO scores (id, user_id, quiz_id, kind, correct, total, created_at)
		VALUES (?, ?, NULL, ?, ?, ?, ?)
	`, id, userID, kind, req.Correct, req.Total, created); err != nil {
		writeError(c, http.StatusInternalServerError, "could not save score")
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id":         id,
		"kind":       kind,
		"quiz_type":  req.QuizType,
		"correct":    req.Correct,
		"total":      req.Total,
		"created_at": created,
	})
}
