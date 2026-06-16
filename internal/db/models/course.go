package models

import "time"

type Course struct {
	ID          string
	ProviderID  string
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
