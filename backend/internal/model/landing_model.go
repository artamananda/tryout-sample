package model

type GalleryItemRequest struct {
	Title       string `json:"title"`
	SortOrder   int    `json:"sort_order"`
	IsPublished *bool  `json:"is_published"`
}

type TeamMemberRequest struct {
	Name        string `json:"name"`
	Job         string `json:"job"`
	University  string `json:"university"`
	SortOrder   int    `json:"sort_order"`
	IsPublished *bool  `json:"is_published"`
}
