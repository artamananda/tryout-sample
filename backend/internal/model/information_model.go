package model

type InformationRequest struct {
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	LinkURL     string `json:"link_url"`
	LinkLabel   string `json:"link_label"`
	IsPinned    bool   `json:"is_pinned"`
	IsPublished *bool  `json:"is_published"`
	// PublishedAt (RFC 3339) is the date shown; empty keeps it (or now).
	PublishedAt string `json:"published_at"`
}
