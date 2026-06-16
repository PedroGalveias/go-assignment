package models

import "time"

type VideoMetadata struct {
	ID           string
	ProviderID   string
	LessonID     string
	Title        string
	Description  *string
	FileID       string
	SubtitleText *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
