package entity

import (
	"time"

	"github.com/google/uuid"
)

// InformationPost is an entry on the web's Informasi page: a document (usually
// on Google Drive) such as the CPNS formation list or general information.
type InformationPost struct {
	InformationID uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"information_id"`
	Title         string    `json:"title"`
	// Slug is the readable address: /informasi/<slug>.
	Slug        string    `json:"slug"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	LinkURL     string    `json:"link_url"`
	LinkLabel   string    `json:"link_label"`
	IsPinned    bool      `json:"is_pinned"`
	IsPublished bool      `json:"is_published"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (InformationPost) TableName() string { return "information_posts" }
