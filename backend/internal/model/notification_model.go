package model

import "github.com/artamananda/tryout-sample/internal/entity"

type NotificationListResponse struct {
	Items  []entity.Notification `json:"items"`
	Unread int64                 `json:"unread"`
	Total  int64                 `json:"total"`
	Page   int                   `json:"page"`
	Limit  int                   `json:"limit"`
}

// BlastRequest is an admin's message to many participants.
type BlastRequest struct {
	Title   string `json:"title"`
	Message string `json:"message"` // HTML from the CMS editor; {nama} = participant name
	// LinkURL is optional: a page in the web app ("/paket") or a full URL.
	LinkURL      string   `json:"link_url"`
	LinkLabel    string   `json:"link_label"`
	EmailSubject string   `json:"email_subject"` // defaults to Title; {nama} allowed
	Channels     []string `json:"channels"`      // "web" and/or "email"
	Audience     string   `json:"audience"`      // "all" or "program"
	ProgramID    string   `json:"program_id"`
	PackageCodes []string `json:"package_codes"` // empty = every package
}

type BlastPreviewResponse struct {
	Recipients      int `json:"recipients"`
	EmailRecipients int `json:"email_recipients"`
}
