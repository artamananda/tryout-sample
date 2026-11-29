package model

type InformationRequest struct {
	Title string `json:"title"`
	// Slug for /informasi/<slug>; empty = made from the title (new posts) or
	// kept as it is (existing posts, so links already shared keep working).
	Slug        string `json:"slug"`
	Category    string `json:"category"`
	Description string `json:"description"`
	LinkURL     string `json:"link_url"`
	LinkLabel   string `json:"link_label"`
	IsPinned    bool   `json:"is_pinned"`
	IsPublished *bool  `json:"is_published"`
	// PublishedAt (RFC 3339) is the date shown; empty keeps it (or now).
	PublishedAt string `json:"published_at"`
}
