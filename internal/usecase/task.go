package usecase

import (
	"context"
	"strings"

	"github.com/senizdegen/taskmanager/internal/domain"
)

type TaskUseCase struct {
	repo domain.TaskRepository
}

func NewTaskUseCase(repo domain.TaskRepository) *TaskUseCase {
	return &TaskUseCase{repo: repo}
}

func (uc *TaskUseCase) Create(ctx context.Context, title string) (*domain.Task, error){
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrEmptyTitle
	}
	return uc.repo.Create(ctx, &domain.Task{Title: title, Done: false})
}

func (uc *TaskUseCase) Get(ctx context.Context, id int64) (*domain.Task, error) {
	return uc.repo.GetById(ctx, id)
}

func (uc *TaskUseCase) List(ctx context.Context) ([]*domain.Task, error) {
	return uc.repo.GetAll(ctx)
}

func (uc *TaskUseCase) Update(ctx context.Context, id int64, title string, done bool) (*domain.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrEmptyTitle
	}

	return uc.repo.Update(ctx, &domain.Task{ID: id, Title: title, Done: done})
}

func (uc *TaskUseCase) Delete(ctx context.Context, id int64) error {
	return uc.repo.Delete(ctx, id)
}