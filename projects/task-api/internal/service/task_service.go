package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/domain"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/repository"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/repository/filetask"
)

var ErrInvalidTitle = errors.New("title is required")

type CreateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTaskInput struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      domain.TaskStatus `json:"status"`
}

type TaskService struct {
	repo repository.TaskRepository
	now  func() time.Time
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *TaskService) Create(ctx context.Context, input CreateTaskInput) (domain.Task, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.Task{}, ErrInvalidTitle
	}

	now := s.now().UTC()
	task := domain.Task{
		ID:          fmt.Sprintf("task-%d", now.UnixNano()),
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      domain.TaskStatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.repo.List(ctx)
}

func (s *TaskService) Get(ctx context.Context, id string) (domain.Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) Update(ctx context.Context, id string, input UpdateTaskInput) (domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		return domain.Task{}, ErrInvalidTitle
	}

	task.Title = title
	task.Description = strings.TrimSpace(input.Description)
	if input.Status == domain.TaskStatusDone {
		task.Status = domain.TaskStatusDone
	} else {
		task.Status = domain.TaskStatusPending
	}
	task.UpdatedAt = s.now().UTC()

	if err := s.repo.Update(ctx, task); err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

func (s *TaskService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func IsNotFound(err error) bool {
	return errors.Is(err, filetask.ErrNotFound)
}
