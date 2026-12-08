package entity

import (
	"time"

	"github.com/google/uuid"
)

// ProgramTutor links a tutor account to a program they teach.
type ProgramTutor struct {
	ProgramID uuid.UUID `gorm:"primaryKey" json:"program_id"`
	UserID    uuid.UUID `gorm:"primaryKey" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (ProgramTutor) TableName() string { return "program_tutors" }
