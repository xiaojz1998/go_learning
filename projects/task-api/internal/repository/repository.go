package repository

import (
	"context"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/domain"
)

type TaskRepository interface {
	Create(ctx context.Context, task domain.Task) error
	List(ctx context.Context) ([]domain.Task, error)
	GetByID(ctx context.Context, id string) (domain.Task, error)
	Update(ctx context.Context, task domain.Task) error
	Delete(ctx context.Context, id string) error
}
