package model

import (
	"time"

	"github.com/google/uuid"
)

// TestimonialAccount is the linked participant account, for the CMS.
type TestimonialAccount struct {
	UserID     uuid.UUID `json:"user_id"`
	Name       string    `json:"name"`
	Username   string    `json:"username"`
	Email      string    `json:"email,omitempty"`
	PictureURL string    `json:"picture_url"`
}

type TestimonialResponse struct {
	TestimonialID uuid.UUID  `json:"testimonial_id"`
	UserID        *uuid.UUID `json:"user_id"`
	Name          string     `json:"name"`
	Subtext       string     `json:"subtext"`
	Message       string     `json:"message"`
	// PhotoURL is the testimonial's own photo; DisplayPhotoURL falls back to
	// the linked account's picture.
	PhotoURL        string `json:"photo_url"`
	DisplayPhotoURL string `json:"display_photo_url"`
	SortOrder       int    `json:"sort_order"`
	IsPublished     bool   `json:"is_published"`
	SubmittedByUser bool   `json:"submitted_by_user"`
	// Status: "published", "pending" (waiting for approval) or "hidden".
	Status    string              `json:"status"`
	Badges    *UserBadges         `json:"badges,omitempty"`
	Account   *TestimonialAccount `json:"account,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

type TestimonialRequest struct {
	Name     string `json:"name"`
	Subtext  string `json:"subtext"`
	Message  string `json:"message"`
	PhotoURL string `json:"photo_url"`
	// UserID links an account; empty unlinks it.
	UserID      string `json:"user_id"`
	SortOrder   int    `json:"sort_order"`
	IsPublished *bool  `json:"is_published"`
}

// MyTestimonialRequest is what a participant writes; name and photo come from
// their account.
type MyTestimonialRequest struct {
	Subtext string `json:"subtext"`
	Message string `json:"message"`
}

// MyTestimonialResponse is the participant's own testimonial.
type MyTestimonialResponse struct {
	TestimonialID uuid.UUID `json:"testimonial_id"`
	Name          string    `json:"name"`
	Subtext       string    `json:"subtext"`
	Message       string    `json:"message"`
	IsPublished   bool      `json:"is_published"`
	// Status: "published", "pending" (waiting for approval) or "hidden"
	// (not approved).
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
