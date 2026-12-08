package model

import (
	"time"

	"github.com/google/uuid"
)

// TutorProgram is a program a tutor teaches.
type TutorProgram struct {
	ProgramID uuid.UUID `json:"program_id"`
	Name      string    `json:"name"`
}

// TutorResponse is a tutor account with its programs (CMS).
type TutorResponse struct {
	UserID     uuid.UUID      `json:"user_id"`
	Username   string         `json:"username"`
	Name       string         `json:"name"`
	Email      string         `json:"email"`
	PictureURL string         `json:"picture_url"`
	Badges     UserBadges     `json:"badges"`
	Programs   []TutorProgram `json:"programs"`
	CreatedAt  time.Time      `json:"created_at"`
}

// CreateTutorRequest makes a new tutor account.
type CreateTutorRequest struct {
	Name       string   `json:"name"`
	Username   string   `json:"username"`
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	ProgramIDs []string `json:"program_ids"`
}

// PromoteTutorRequest turns an existing participant account into a tutor.
type PromoteTutorRequest struct {
	UserID     string   `json:"user_id"`
	ProgramIDs []string `json:"program_ids"`
}

// TutorPasswordRequest sets a new password for a tutor (admin reset).
type TutorPasswordRequest struct {
	Password string `json:"password"`
}

// TutorProgramsRequest sets the programs of a tutor.
type TutorProgramsRequest struct {
	ProgramIDs []string `json:"program_ids"`
}

// TutorTryout is a tryout in one of the tutor's programs.
type TutorTryout struct {
	TryoutID     uuid.UUID `json:"tryout_id"`
	Title        string    `json:"title"`
	ScoringMode  string    `json:"scoring_mode"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	IsPublished  bool      `json:"is_published"`
	Questions    int       `json:"questions"`
	Participants int       `json:"participants"`
}

// TutorProgramDetail is one program on the tutor's page, with its tryouts.
type TutorProgramDetail struct {
	ProgramID uuid.UUID     `json:"program_id"`
	Name      string        `json:"name"`
	Tryouts   []TutorTryout `json:"tryouts"`
}

// TutorQuestionStats is how participants answered one question.
type TutorQuestionStats struct {
	Answered int `json:"answered"`
	// Chosen counts each option (by its position) chosen by participants.
	Chosen []int `json:"chosen"`
}

// TutorReviewResponse is the full discussion of a tryout for a tutor.
type TutorReviewResponse struct {
	TryoutID     uuid.UUID                     `json:"tryout_id"`
	Title        string                        `json:"title"`
	ProgramName  string                        `json:"program_name"`
	ScoringMode  string                        `json:"scoring_mode"`
	Participants int                           `json:"participants"`
	Questions    []TutorReviewQuestion         `json:"questions"`
	Stats        map[string]TutorQuestionStats `json:"stats"`
}

// TutorReviewQuestion is a question with its key and explanation.
type TutorReviewQuestion struct {
	QuestionID    uuid.UUID `json:"question_id"`
	LocalID       int       `json:"local_id"`
	Type          string    `json:"type"`
	Text          string    `json:"text"`
	ImageUrl      string    `json:"image_url"`
	Options       []string  `json:"options"`
	CorrectAnswer string    `json:"correct_answer"`
	OptionScores  []int64   `json:"option_scores"`
	Explanation   string    `json:"explanation"`
}
