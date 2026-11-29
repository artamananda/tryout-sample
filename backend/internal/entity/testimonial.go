package entity

import (
	"time"

	"github.com/google/uuid"
)

// Testimonial is a quote shown on the landing page. UserID links it to the
// participant's account (badges and, without its own photo, their picture).
type Testimonial struct {
	TestimonialID uuid.UUID  `gorm:"primaryKey;default:gen_random_uuid()" json:"testimonial_id"`
	UserID        *uuid.UUID `json:"user_id"`
	Name          string     `json:"name"`
	Subtext       string     `json:"subtext"`
	Message       string     `json:"message"`
	PhotoURL      string     `json:"photo_url"`
	SortOrder     int        `json:"sort_order"`
	IsPublished   bool       `json:"is_published"`
	// SubmittedByUser: written by the participant from the web, not by an admin.
	SubmittedByUser bool `json:"submitted_by_user"`
	// ReviewedAt: last admin review; nil on a participant's testimonial means
	// it is waiting for approval.
	ReviewedAt *time.Time `json:"reviewed_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (Testimonial) TableName() string { return "testimonials" }

// Testimonial statuses, derived from IsPublished / SubmittedByUser / ReviewedAt.
const (
	TestimonialPublished = "published" // shown on the landing page
	TestimonialPending   = "pending"   // written by a participant, waiting for an admin
	TestimonialHidden    = "hidden"    // reviewed and not shown
)

func (testimonial Testimonial) Status() string {
	switch {
	case testimonial.IsPublished:
		return TestimonialPublished
	case testimonial.SubmittedByUser && testimonial.ReviewedAt == nil:
		return TestimonialPending
	default:
		return TestimonialHidden
	}
}
