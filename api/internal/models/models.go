package models

import "time"

type ImportStatus string

const (
	StatusPending ImportStatus = "pending"
	StatusRunning ImportStatus = "running"
	StatusSuccess ImportStatus = "success"
	StatusFailed  ImportStatus = "failed"
)

type Category string

const (
	CategoryHistory     Category = "history"
	CategoryTech        Category = "tech"
	CategoryScience     Category = "science"
	CategoryEngineering Category = "engineering"
)

// CategoryInfo describes one of the knowledge sections shown in the UI.
type CategoryInfo struct {
	Key         Category `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
}

var Categories = []CategoryInfo{
	{Key: CategoryHistory, Label: "History", Description: "People, events, and ideas that shaped the world."},
	{Key: CategoryTech, Label: "Tech", Description: "Software, hardware, and the tools we build with."},
	{Key: CategoryScience, Label: "Science", Description: "Research, discovery, and how the universe works."},
	{Key: CategoryEngineering, Label: "Engineering", Description: "Systems, structures, and applied problem solving."},
}

func IsValidCategory(value string) bool {
	for _, item := range Categories {
		if string(item.Key) == value {
			return true
		}
	}
	return false
}

func CategoryLabel(value Category) string {
	for _, item := range Categories {
		if item.Key == value {
			return item.Label
		}
	}
	return string(value)
}

type ScrapeProfile struct {
	ID              string    `json:"id"`
	Host            string    `json:"host"`
	TitleSelector   string    `json:"title_selector"`
	ContentSelector string    `json:"content_selector"`
	LinkSelector    string    `json:"link_selector"`
	ExcludeSelector string    `json:"exclude_selector"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Import struct {
	ID           string       `json:"id"`
	URL          string       `json:"url"`
	Host         string       `json:"host"`
	Category     Category     `json:"category"`
	Status       ImportStatus `json:"status"`
	ErrorMessage string       `json:"error_message"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	ScrapedAt    *time.Time   `json:"scraped_at,omitempty"`
}

type EntrySummary struct {
	ID          string    `json:"id"`
	ImportID    string    `json:"import_id"`
	Category    Category  `json:"category"`
	Subcategory string    `json:"subcategory"`
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Text        string    `json:"text"`
	CreatedAt   time.Time `json:"created_at"`
}

type Entry struct {
	EntrySummary
	HTML string `json:"html"`
}

type ImportDetail struct {
	Import
	Entries []EntrySummary `json:"entries"`
}

type TopicCount struct {
	Key         Category `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Count       int      `json:"count"`
}

type EntryList struct {
	Items  []EntrySummary `json:"items"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

type CreateImportRequest struct {
	URL      string `json:"url" binding:"required"`
	Category string `json:"category"`
}

type CreateEntryRequest struct {
	Title       string `json:"title" binding:"required"`
	Text        string `json:"text" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Subcategory string `json:"subcategory"`
	URL         string `json:"url"`
}

type CreateProfileRequest struct {
	Host            string `json:"host" binding:"required"`
	TitleSelector   string `json:"title_selector"`
	ContentSelector string `json:"content_selector"`
	LinkSelector    string `json:"link_selector"`
	ExcludeSelector string `json:"exclude_selector"`
}

type UpdateProfileRequest struct {
	Host            string `json:"host" binding:"required"`
	TitleSelector   string `json:"title_selector"`
	ContentSelector string `json:"content_selector"`
	LinkSelector    string `json:"link_selector"`
	ExcludeSelector string `json:"exclude_selector"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
