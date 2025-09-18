package types

import "time"

// Task represents a to-do item with a description and completion status.
type Task struct {
	ID          int
	Description string
	CreatedAt   time.Time
	DueDate     *time.Time
	Completed   bool
}
