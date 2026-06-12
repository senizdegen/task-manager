package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/senizdegen/taskmanager/internal/domain"
	"github.com/senizdegen/taskmanager/internal/usecase"
)

type mockRepo struct{}

func (m *mockRepo) Create(ctx context.Context, t *domain.Task) (*domain.Task, error) {
	t.ID = 1
	return t, nil
}
func (m *mockRepo) GetById(ctx context.Context, id int64) (*domain.Task, error) { return nil, nil }
func (m *mockRepo) GetAll(ctx context.Context) ([]*domain.Task, error)          { return nil, nil }
func (m *mockRepo) Update(ctx context.Context, t *domain.Task) (*domain.Task, error) {
	return nil, nil
}
func (m *mockRepo) Delete(ctx context.Context, id int64) error { return nil }

func TestCreateHandler(t *testing.T) {
	uc := usecase.NewTaskUseCase(&mockRepo{})
	h := NewTaskHandler(uc)

	body := strings.NewReader(`{"title":"Learn Go"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	rec := httptest.NewRecorder() // "фейковый" ResponseWriter, ловит ответ

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if !strings.Contains(rec.Body.String(), "Learn Go") {
		t.Errorf("body = %q, want to contain title", rec.Body.String())
	}
}