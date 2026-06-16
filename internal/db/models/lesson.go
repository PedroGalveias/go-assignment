package models

import "time"

type Lesson struct {
	ID         string
	ProviderID string
	ChapterID  string
	Title      string
	Position   int32
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
