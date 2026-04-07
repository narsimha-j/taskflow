package domain

import (
	"time"
)

// Project groups related tasks together.
type Project struct {
	ID          string
	Name        string
	Description string
	Color       string
	TaskCount   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
