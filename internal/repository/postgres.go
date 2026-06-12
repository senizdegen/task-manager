package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/senizdegen/taskmanager/internal/domain"
)

type PostgresTaskRepository struct {
	db *pgxpool.Pool
}

func NewPostgresTaskRepository(db *pgxpool.Pool) *PostgresTaskRepository{
	return &PostgresTaskRepository{db: db}
}

func (r *PostgresTaskRepository) Create(ctx context.Context, t *domain.Task) (*domain.Task, error){
	q := `INSERT INTO tasks (title, done) VALUES($1, $2)
	RETURNING id, title, done, created_at`

	err := r.db.QueryRow(ctx, q, t.Title, t.Done).
		Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return t, nil
}

func (r *PostgresTaskRepository) GetById(ctx context.Context, id int64) (*domain.Task, error) {
	q := `SELECT id, title, done, created_at FROM tasks WHERE id = $1`
	var t domain.Task
	err := r.db.QueryRow(ctx, q, id).
		Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows){
		return nil, domain.ErrTaskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get task %d: %w", id, err)
	}
	return &t, nil
}

func (r *PostgresTaskRepository) GetAll(ctx context.Context) ([]*domain.Task, error){
	q := `SELECT id, title, done, created_at FROM tasks ORDER BY created_at`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get all tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, &t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return tasks, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, t *domain.Task) (*domain.Task, error){
	q := `UPDATE tasks SET title=$1, done=$2 WHERE id=$3
		  RETURNING id, title, done, created_at`
	err := r.db.QueryRow(ctx, q, t.Title, t.Done, t.ID).
		Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows){
		return nil, domain.ErrTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("update task %d: %w", t.ID, err)
	}

	return t, nil
}

func (r *PostgresTaskRepository) Delete(ctx context.Context, id int64) error {
	q := `DELETE FROM tasks WHERE id=$1`
	tag, err := r.db.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}