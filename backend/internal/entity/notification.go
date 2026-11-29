package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Notification is one entry in a participant's bell menu on the web app.
type Notification struct {
	NotificationID uuid.UUID  `gorm:"primaryKey;default:gen_random_uuid()" json:"notification_id"`
	UserID         uuid.UUID  `json:"user_id"`
	Title          string     `json:"title"`
	Body           string     `json:"body"`
	LinkURL        string     `json:"link_url"`
	Category       string     `json:"category"`
	BlastID        *uuid.UUID `json:"blast_id"`
	ReadAt         *time.Time `json:"read_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (Notification) TableName() string { return "notifications" }

// Blast is a message an admin sent to many participants at once.
type Blast struct {
	BlastID      uuid.UUID      `gorm:"primaryKey;default:gen_random_uuid()" json:"blast_id"`
	Title        string         `json:"title"`
	Message      string         `json:"message"`
	LinkURL      string         `json:"link_url"`
	LinkLabel    string         `json:"link_label"`
	EmailSubject string         `json:"email_subject"`
	Channels     pq.StringArray `gorm:"type:text[]" json:"channels"`
	Audience     string         `json:"audience"`
	ProgramID    *uuid.UUID     `json:"program_id"`
	PackageCodes pq.StringArray `gorm:"type:text[]" json:"package_codes"`
	Status       string         `json:"status"`
	Recipients   int            `json:"recipients"`
	WebSent      int            `json:"web_sent"`
	EmailSent    int            `json:"email_sent"`
	EmailFailed  int            `json:"email_failed"`
	CreatedBy    *uuid.UUID     `json:"created_by"`
	CreatedAt    time.Time      `json:"created_at"`
	FinishedAt   *time.Time     `json:"finished_at"`
}

func (Blast) TableName() string { return "blasts" }

const (
	BlastChannelWeb   = "web"
	BlastChannelEmail = "email"

	NotificationCategoryInfo    = "info"
	NotificationCategoryBlast   = "blast"
	NotificationCategoryPayment = "payment"
)
