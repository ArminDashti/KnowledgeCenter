package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/ArminDashti/knowledge-center-api/internal/models"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

func New(conn *sql.DB) *Store {
	return &Store{db: conn}
}

func toMillis(t time.Time) int64 {
	return t.UTC().UnixMilli()
}

func fromMillis(value int64) time.Time {
	return time.UnixMilli(value).UTC()
}

func fromNullMillis(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}
	ts := fromMillis(value.Int64)
	return &ts
}

func likePattern(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + replacer.Replace(value) + "%"
}

func (s *Store) CreateImport(ctx context.Context, rawURL, host string, category models.Category) (*models.Import, error) {
	now := time.Now().UTC()
	item := &models.Import{
		ID:        uuid.NewString(),
		URL:       rawURL,
		Host:      host,
		Category:  category,
		Status:    models.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO imports (id, url, host, category, status, error_message, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, '', ?, ?)
	`, item.ID, item.URL, item.Host, item.Category, item.Status, toMillis(item.CreatedAt), toMillis(item.UpdatedAt))
	if err != nil {
		return nil, fmt.Errorf("insert import: %w", err)
	}
	return item, nil
}

func scanImport(row interface{ Scan(...any) error }) (*models.Import, error) {
	var item models.Import
	var createdAt, updatedAt int64
	var scrapedAt sql.NullInt64
	err := row.Scan(
		&item.ID, &item.URL, &item.Host, &item.Category, &item.Status, &item.ErrorMessage,
		&createdAt, &updatedAt, &scrapedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	item.CreatedAt = fromMillis(createdAt)
	item.UpdatedAt = fromMillis(updatedAt)
	item.ScrapedAt = fromNullMillis(scrapedAt)
	return &item, nil
}

func (s *Store) ListImports(ctx context.Context) ([]models.Import, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, url, host, category, status, error_message, created_at, updated_at, scraped_at
		FROM imports
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Import, 0)
	for rows.Next() {
		item, err := scanImport(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (s *Store) GetImport(ctx context.Context, id string) (*models.Import, error) {
	return scanImport(s.db.QueryRowContext(ctx, `
		SELECT id, url, host, category, status, error_message, created_at, updated_at, scraped_at
		FROM imports WHERE id = ?
	`, id))
}

func (s *Store) UpdateImportStatus(ctx context.Context, id string, status models.ImportStatus, errMsg string, scrapedAt *time.Time) error {
	var scraped any
	if scrapedAt != nil {
		scraped = toMillis(*scrapedAt)
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE imports
		SET status = ?, error_message = ?, updated_at = ?, scraped_at = ?
		WHERE id = ?
	`, status, errMsg, toMillis(time.Now().UTC()), scraped, id)
	return err
}

func (s *Store) DeleteImport(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM imports WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func scanEntrySummary(row interface{ Scan(...any) error }) (*models.EntrySummary, error) {
	var item models.EntrySummary
	var createdAt int64
	err := row.Scan(&item.ID, &item.ImportID, &item.Category, &item.Subcategory, &item.URL, &item.Title, &item.Text, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	item.CreatedAt = fromMillis(createdAt)
	return &item, nil
}

// ListEntries returns a page of entries, optionally filtered by category and a
// free-text query. Text is trimmed to an excerpt for the grid.
func (s *Store) ListEntries(ctx context.Context, category, search string, limit, offset int) ([]models.EntrySummary, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	where := make([]string, 0, 2)
	args := make([]any, 0, 4)
	if category != "" {
		where = append(where, "category = ?")
		args = append(args, category)
	}
	if search = strings.TrimSpace(search); search != "" {
		pattern := likePattern(search)
		where = append(where, `(title LIKE ? ESCAPE '\' OR text LIKE ? ESCAPE '\' OR url LIKE ? ESCAPE '\')`)
		args = append(args, pattern, pattern, pattern)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM entries"+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, import_id, category, subcategory, url, title, substr(text, 1, 420), created_at
		FROM entries` + clause + `
		ORDER BY created_at DESC, rowid DESC
		LIMIT ? OFFSET ?`
	pageArgs := append(append([]any{}, args...), limit, offset)

	rows, err := s.db.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.EntrySummary, 0, limit)
	for rows.Next() {
		item, err := scanEntrySummary(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *item)
	}
	return items, total, rows.Err()
}

func (s *Store) GetEntry(ctx context.Context, id string) (*models.Entry, error) {
	var entry models.Entry
	var createdAt int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id, import_id, category, subcategory, url, title, text, html, created_at
		FROM entries WHERE id = ?
	`, id).Scan(
		&entry.ID, &entry.ImportID, &entry.Category, &entry.Subcategory, &entry.URL, &entry.Title,
		&entry.Text, &entry.HTML, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	entry.CreatedAt = fromMillis(createdAt)
	return &entry, nil
}

func (s *Store) ListEntriesByImport(ctx context.Context, importID string) ([]models.EntrySummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, import_id, category, subcategory, url, title, substr(text, 1, 420), created_at
		FROM entries WHERE import_id = ?
		ORDER BY created_at ASC, rowid ASC
	`, importID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.EntrySummary, 0)
	for rows.Next() {
		item, err := scanEntrySummary(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (s *Store) InsertEntry(ctx context.Context, importID string, category models.Category, pageURL, title, text, html string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO entries (id, import_id, category, url, title, text, html, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, uuid.NewString(), importID, category, pageURL, title, text, html, toMillis(time.Now().UTC()))
	return err
}

// CreateEntry stores a curated entry together with a completed one-page
// import row, so it appears in the archive without running the scraper.
func (s *Store) CreateEntry(ctx context.Context, category models.Category, subcategory, rawURL, title, text string) (*models.EntrySummary, error) {
	now := time.Now().UTC()
	importID := uuid.NewString()
	entryID := uuid.NewString()
	rawURL = strings.TrimSpace(rawURL)
	subcategory = strings.TrimSpace(subcategory)
	host := ""
	if parsed, err := url.Parse(rawURL); err == nil {
		host = strings.ToLower(parsed.Hostname())
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO imports (id, url, host, category, status, error_message, created_at, updated_at, scraped_at)
		VALUES (?, ?, ?, ?, ?, '', ?, ?, ?)
	`, importID, rawURL, host, category, models.StatusSuccess, toMillis(now), toMillis(now), toMillis(now)); err != nil {
		return nil, fmt.Errorf("insert entry import: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO entries (id, import_id, category, subcategory, url, title, text, html, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, '', ?)
	`, entryID, importID, category, subcategory, rawURL, title, text, toMillis(now)); err != nil {
		return nil, fmt.Errorf("insert entry: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit entry: %w", err)
	}

	return &models.EntrySummary{
		ID:          entryID,
		ImportID:    importID,
		Category:    category,
		Subcategory: subcategory,
		URL:         rawURL,
		Title:       title,
		Text:        text,
		CreatedAt:   now,
	}, nil
}

func (s *Store) TopicCounts(ctx context.Context) ([]models.TopicCount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT category, COUNT(*) FROM entries GROUP BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return nil, err
		}
		counts[key] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	topics := make([]models.TopicCount, 0, len(models.Categories))
	for _, item := range models.Categories {
		topics = append(topics, models.TopicCount{
			Key:         item.Key,
			Label:       item.Label,
			Description: item.Description,
			Count:       counts[string(item.Key)],
		})
	}
	return topics, nil
}

func (s *Store) GetProfileByHost(ctx context.Context, host string) (*models.ScrapeProfile, error) {
	var profile models.ScrapeProfile
	var createdAt, updatedAt int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id, host, title_selector, content_selector, link_selector, exclude_selector, created_at, updated_at
		FROM scrape_profiles WHERE host = ?
	`, strings.ToLower(host)).Scan(
		&profile.ID, &profile.Host, &profile.TitleSelector, &profile.ContentSelector,
		&profile.LinkSelector, &profile.ExcludeSelector, &createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	profile.CreatedAt = fromMillis(createdAt)
	profile.UpdatedAt = fromMillis(updatedAt)
	return &profile, nil
}

func (s *Store) ListProfiles(ctx context.Context) ([]models.ScrapeProfile, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, host, title_selector, content_selector, link_selector, exclude_selector, created_at, updated_at
		FROM scrape_profiles
		ORDER BY host ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.ScrapeProfile, 0)
	for rows.Next() {
		var profile models.ScrapeProfile
		var createdAt, updatedAt int64
		if err := rows.Scan(
			&profile.ID, &profile.Host, &profile.TitleSelector, &profile.ContentSelector,
			&profile.LinkSelector, &profile.ExcludeSelector, &createdAt, &updatedAt,
		); err != nil {
			return nil, err
		}
		profile.CreatedAt = fromMillis(createdAt)
		profile.UpdatedAt = fromMillis(updatedAt)
		items = append(items, profile)
	}
	return items, rows.Err()
}

func (s *Store) GetProfile(ctx context.Context, id string) (*models.ScrapeProfile, error) {
	var profile models.ScrapeProfile
	var createdAt, updatedAt int64
	err := s.db.QueryRowContext(ctx, `
		SELECT id, host, title_selector, content_selector, link_selector, exclude_selector, created_at, updated_at
		FROM scrape_profiles WHERE id = ?
	`, id).Scan(
		&profile.ID, &profile.Host, &profile.TitleSelector, &profile.ContentSelector,
		&profile.LinkSelector, &profile.ExcludeSelector, &createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	profile.CreatedAt = fromMillis(createdAt)
	profile.UpdatedAt = fromMillis(updatedAt)
	return &profile, nil
}

func normalizeProfileFields(req *models.CreateProfileRequest) {
	if strings.TrimSpace(req.TitleSelector) == "" {
		req.TitleSelector = "h1"
	}
	if strings.TrimSpace(req.ContentSelector) == "" {
		req.ContentSelector = "article, main, body"
	}
	req.Host = strings.ToLower(strings.TrimSpace(req.Host))
}

func (s *Store) CreateProfile(ctx context.Context, req models.CreateProfileRequest) (*models.ScrapeProfile, error) {
	normalizeProfileFields(&req)
	now := time.Now().UTC()
	profile := &models.ScrapeProfile{
		ID:              uuid.NewString(),
		Host:            req.Host,
		TitleSelector:   req.TitleSelector,
		ContentSelector: req.ContentSelector,
		LinkSelector:    req.LinkSelector,
		ExcludeSelector: req.ExcludeSelector,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO scrape_profiles (
			id, host, title_selector, content_selector, link_selector, exclude_selector, created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?)
	`, profile.ID, profile.Host, profile.TitleSelector, profile.ContentSelector,
		profile.LinkSelector, profile.ExcludeSelector, toMillis(profile.CreatedAt), toMillis(profile.UpdatedAt))
	if err != nil {
		return nil, err
	}
	return profile, nil
}

func (s *Store) UpdateProfile(ctx context.Context, id string, req models.UpdateProfileRequest) (*models.ScrapeProfile, error) {
	createReq := models.CreateProfileRequest{
		Host:            req.Host,
		TitleSelector:   req.TitleSelector,
		ContentSelector: req.ContentSelector,
		LinkSelector:    req.LinkSelector,
		ExcludeSelector: req.ExcludeSelector,
	}
	normalizeProfileFields(&createReq)
	result, err := s.db.ExecContext(ctx, `
		UPDATE scrape_profiles
		SET host = ?, title_selector = ?, content_selector = ?,
		    link_selector = ?, exclude_selector = ?, updated_at = ?
		WHERE id = ?
	`, createReq.Host, createReq.TitleSelector, createReq.ContentSelector,
		createReq.LinkSelector, createReq.ExcludeSelector, toMillis(time.Now().UTC()), id)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return s.GetProfile(ctx, id)
}

func (s *Store) DeleteProfile(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM scrape_profiles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
