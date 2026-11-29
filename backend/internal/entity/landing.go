package entity

import (
	"time"

	"github.com/google/uuid"
)

// GalleryItem is a photo in the landing page's Galeri (and hero collage).
type GalleryItem struct {
	GalleryID   uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"gallery_id"`
	Title       string    `json:"title"`
	ImageURL    string    `json:"image_url"`
	SortOrder   int       `json:"sort_order"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (GalleryItem) TableName() string { return "gallery_items" }

// TeamMember is a person in the landing page's "TIM Telisik".
type TeamMember struct {
	MemberID    uuid.UUID `gorm:"primaryKey;default:gen_random_uuid()" json:"member_id"`
	Name        string    `json:"name"`
	Job         string    `json:"job"`
	University  string    `json:"university"`
	PhotoURL    string    `json:"photo_url"`
	SortOrder   int       `json:"sort_order"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (TeamMember) TableName() string { return "team_members" }
