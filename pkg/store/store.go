package store

import (
	"time"
	"todoapp/pkg/types"
)

// Store defines the interface for task storage operations

type Store interface {
	AddTask(description string, dueDate *time.Time) error
	MarkComplete(taskId int) error
	DeleteTask(taskId int) error
	ListTasks() ([]types.Task, error)
	Clear() error
}
