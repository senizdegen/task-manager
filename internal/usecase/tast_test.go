package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/senizdegen/taskmanager/internal/domain"
)

type mockRepo struct {
	createFn func(ctx context.Context, t *domain.Task) (*domain.Task, error)
}

func (m *mockRepo) Create(ctx context.Context, t *domain.Task) (*domain.Task, error) {
	return m.createFn(ctx, t)
}
func (m *mockRepo) GetById(ctx context.Context, id int64) (*domain.Task, error) { return nil, nil }
func (m *mockRepo) GetAll(ctx context.Context) ([]*domain.Task, error)          { return nil, nil }
func (m *mockRepo) Update(ctx context.Context, t *domain.Task) (*domain.Task, error) {
	return nil, nil
}
func (m *mockRepo) Delete(ctx context.Context, id int64) error { return nil }

func TestCreate(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		wantErr   error
		wantTitle string
	}{
		{name: "valid", title: "Learn Go", wantErr: nil, wantTitle: "Learn Go"},
		{name: "trims spaces", title: "  Learn Go  ", wantErr: nil, wantTitle: "Learn Go"},
		{name: "empty title", title: "   ", wantErr: domain.ErrEmptyTitle, wantTitle: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepo{
				createFn: func(ctx context.Context, task *domain.Task) (*domain.Task, error) {
					task.ID = 1 
					return task, nil
				},
			}
			uc := NewTaskUseCase(repo)

			got, err := uc.Create(context.Background(), tt.title)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got.Title != tt.wantTitle {
				t.Errorf("title = %q, want %q", got.Title, tt.wantTitle)
			}
		})
	}
}