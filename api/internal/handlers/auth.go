package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/ArminDashti/knowledge-center-api/internal/auth"
	"github.com/ArminDashti/knowledge-center-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// nowISO returns the current UTC time as an ISO-8601 string.
func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

const userSelect = `
	SELECT id, email, password_hash, first_name, last_name, username, avatar_path, is_admin, created_at, updated_at
	FROM users
`

func scanUser(row interface{ Scan(dest ...any) error }) (models.User, error) {
	var u models.User
	var username, avatar sql.NullString
	var isAdmin int
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&username, &avatar, &isAdmin, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return u, err
	}
	u.IsAdmin = isAdmin != 0
	if username.Valid {
		u.Username = &username.String
	}
	if avatar.Valid {
		u.AvatarPath = &avatar.String
	}
	return u, nil
}

func (a *API) avatarURL(avatarPath *string) *string {
	if avatarPath == nil || *avatarPath == "" {
		return nil
	}
	url := "/uploads/" + filepath.ToSlash(*avatarPath)
	return &url
}

func (a *API) userPublic(u models.User) models.User {
	u.AvatarURL = a.avatarURL(u.AvatarPath)
	u.AvatarPath = nil
	return u
}

func (a *API) getUserByID(c *gin.Context, id string) (models.User, error) {
	return scanUser(a.db.QueryRowContext(c.Request.Context(), userSelect+` WHERE id = ?`, id))
}

func (a *API) getUserByEmail(c *gin.Context, email string) (models.User, error) {
	return scanUser(a.db.QueryRowContext(c.Request.Context(), userSelect+` WHERE email = ?`, normalizeEmail(email)))
}

func (a *API) getUserByLogin(c *gin.Context, login string) (models.User, error) {
	login = strings.TrimSpace(login)
	if strings.Contains(login, "@") {
		return a.getUserByEmail(c, login)
	}
	return scanUser(a.db.QueryRowContext(
		c.Request.Context(),
		userSelect+` WHERE LOWER(username) = LOWER(?)`,
		login,
	))
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isAdminEmail(cfgAdmin, email string) bool {
	if cfgAdmin == "" {
		return false
	}
	return normalizeEmail(cfgAdmin) == normalizeEmail(email)
}

func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func nullString(p *string) sql.NullString {
	if p == nil || *p == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}

func fmtUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

func absUpload(cfgUploadDir, rel string) string {
	return filepath.Join(cfgUploadDir, rel)
}

func safeExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return ext
	default:
		return ".jpg"
	}
}

func avatarRelPath(userID, ext string) string {
	return filepath.ToSlash(filepath.Join("avatars", fmt.Sprintf("%s%s", userID, ext)))
}

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	return strings.Trim(out, "-")
}

type registerRequest struct {
	FirstName  string `json:"first_name" binding:"required"`
	LastName   string `json:"last_name" binding:"required"`
	Username   string `json:"username"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	InviteCode string `json:"invite_code" binding:"required"`
}

type loginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password" binding:"required"`
}

// RegisterUser creates a new user account gated by the invite code.
func (a *API) RegisterUser(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	ctx := c.Request.Context()
	invite, err := getSetting(c, a.db, "invite_code")
	if err != nil {
		writeError(c, http.StatusInternalServerError, "invite code unavailable")
		return
	}
	if strings.TrimSpace(req.InviteCode) != invite {
		writeError(c, http.StatusForbidden, "invalid invite code")
		return
	}

	email := normalizeEmail(req.Email)
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not hash password")
		return
	}

	username := strings.TrimSpace(req.Username)
	isAdmin := isAdminEmail(a.cfg.AdminEmail, email)
	now := nowISO()
	id := uuid.NewString()
	_, err = a.db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash, first_name, last_name, username, is_admin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, email, hash, strings.TrimSpace(req.FirstName), strings.TrimSpace(req.LastName), nullString(&username), isAdmin, now, now)
	if err != nil {
		if fmtUniqueViolation(err) {
			msg := "email or username already registered"
			lower := strings.ToLower(err.Error())
			if strings.Contains(lower, "users.email") {
				msg = "email already registered"
			} else if strings.Contains(lower, "users.username") {
				msg = "username already taken"
			}
			writeError(c, http.StatusConflict, msg)
			return
		}
		writeError(c, http.StatusInternalServerError, "could not create user")
		return
	}

	user, err := a.getUserByID(c, id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}

	token, err := auth.IssueToken(a.cfg.JWTSecret, user.ID, user.Email, user.IsAdmin)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not issue token")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": a.userPublic(user)})
}

// Login authenticates by username (preferred) or email.
func (a *API) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request")
		return
	}

	loginID := strings.TrimSpace(req.Username)
	if loginID == "" {
		loginID = strings.TrimSpace(req.Email)
	}
	if loginID == "" {
		writeError(c, http.StatusBadRequest, "username is required")
		return
	}

	user, err := a.getUserByLogin(c, loginID)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		writeError(c, http.StatusUnauthorized, "invalid username or password")
		return
	}

	if isAdminEmail(a.cfg.AdminEmail, user.Email) && !user.IsAdmin {
		_, _ = a.db.ExecContext(c.Request.Context(), `UPDATE users SET is_admin = 1, updated_at = ? WHERE id = ?`, nowISO(), user.ID)
		user.IsAdmin = true
	}

	token, err := auth.IssueToken(a.cfg.JWTSecret, user.ID, user.Email, user.IsAdmin)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not issue token")
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "user": a.userPublic(user)})
}

// Me returns the current user.
func (a *API) Me(c *gin.Context) {
	user, err := a.getUserByID(c, auth.UserIDFromContext(c))
	if err == sql.ErrNoRows {
		writeError(c, http.StatusUnauthorized, "user not found")
		return
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "could not load user")
		return
	}
	c.JSON(http.StatusOK, a.userPublic(user))
}
