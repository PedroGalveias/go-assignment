package models

import "time"

type Chapter struct {
	ID              string
	ProviderID      string
	CourseID        string
	ParentChapterID *string
	Title           string
	Position        int32
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
