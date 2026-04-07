package service

import (
	"context"
	"fmt"
	"time"

	"github.com/narsimha-j/taskflow/backend/internal/domain"
)

// TaskService orchestrates task business logic.
type TaskService struct {
	repo domain.TaskRepository
}

// NewTaskService creates a new TaskService.
func NewTaskService(repo domain.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

// CreateTask validates and persists a new task.
func (s *TaskService) CreateTask(ctx context.Context, task *domain.Task) error {
	if task.Title == "" {
		return fmt.Errorf("%w: title is required", domain.ErrInvalidInput)
	}
	if len(task.Title) > 200 {
		return fmt.Errorf("%w: title must be 200 characters or less", domain.ErrInvalidInput)
	}
	if task.Status == "" {
		task.Status = domain.TaskStatusTodo
	}
	if task.Priority == "" {
		task.Priority = domain.TaskPriorityMedium
	}
	now := time.Now().UTC()
	task.CreatedAt = now
	task.UpdatedAt = now
	if err := s.repo.Create(ctx, task); err != nil {
		return fmt.Errorf("creating task: %w", err)
	}
	return nil
}

// GetTask retrieves a task by ID.
func (s *TaskService) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting task %q: %w", id, err)
	}
	return task, nil
}

// ListTasks returns filtered tasks with total count.
func (s *TaskService) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, int, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	tasks, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("listing tasks: %w", err)
	}
	return tasks, total, nil
}

// UpdateTask validates and updates an existing task.
func (s *TaskService) UpdateTask(ctx context.Context, task *domain.Task) error {
	if task.Title == "" {
		return fmt.Errorf("%w: title is required", domain.ErrInvalidInput)
	}
	task.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, task); err != nil {
		return fmt.Errorf("updating task %q: %w", task.ID, err)
	}
	return nil
}

// DeleteTask soft-deletes a task.
func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting task %q: %w", id, err)
	}
	return nil
}
