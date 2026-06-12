package domain

import (
	"context"
	"errors"
	"time"
)

type Task struct {
	ID int64 `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrEmptyTitle = errors.New("title can not by empty")
)

type TaskRepository interface {
	Create(ctx context.Context, t *Task) (*Task, error)
	GetById(ctx context.Context, id int64) (*Task, error)
	GetAll(ctx context.Context) ([]*Task, error)
	Update(ctx context.Context, t *Task) (*Task, error)
	Delete(ctx context.Context, id int64) error
}