package service_test

import (
	"context"
	"testing"

	"github.com/narsimha-j/taskflow/backend/internal/domain"
	"github.com/narsimha-j/taskflow/backend/internal/service"
)

// mockTaskRepo implements domain.TaskRepository for testing.
type mockTaskRepo struct {
	tasks map[string]*domain.Task
}

func newMockTaskRepo() *mockTaskRepo {
	return &mockTaskRepo{tasks: make(map[string]*domain.Task)}
}

func (m *mockTaskRepo) Create(_ context.Context, task *domain.Task) error {
	task.ID = "test-id-1"
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) GetByID(_ context.Context, id string) (*domain.Task, error) {
	task, ok := m.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return task, nil
}

func (m *mockTaskRepo) List(_ context.Context, _ domain.TaskFilter) ([]domain.Task, int, error) {
	var tasks []domain.Task
	for _, t := range m.tasks {
		tasks = append(tasks, *t)
	}
	return tasks, len(tasks), nil
}

func (m *mockTaskRepo) Update(_ context.Context, task *domain.Task) error {
	if _, ok := m.tasks[task.ID]; !ok {
		return domain.ErrNotFound
	}
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) Delete(_ context.Context, id string) error {
	if _, ok := m.tasks[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}

func TestCreateTask_Success(t *testing.T) {
	tests := []struct {
		name string
		task domain.Task
	}{
		{
			name: "minimal task",
			task: domain.Task{Title: "Buy groceries"},
		},
		{
			name: "task with all fields",
			task: domain.Task{
				Title:       "Deploy v2",
				Description: "Deploy version 2 to production",
				Status:      domain.TaskStatusInProgress,
				Priority:    domain.TaskPriorityHigh,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockTaskRepo()
			svc := service.NewTaskService(repo)

			err := svc.CreateTask(context.Background(), &tt.task)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.task.ID == "" {
				t.Fatal("expected task ID to be set")
			}
			if tt.task.CreatedAt.IsZero() {
				t.Fatal("expected CreatedAt to be set")
			}
		})
	}
}

func TestCreateTask_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		task    domain.Task
		wantErr string
	}{
		{
			name:    "empty title",
			task:    domain.Task{},
			wantErr: "title is required",
		},
		{
			name: "title too long",
			task: domain.Task{
				Title: string(make([]byte, 201)),
			},
			wantErr: "title must be 200 characters or less",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockTaskRepo()
			svc := service.NewTaskService(repo)

			err := svc.CreateTask(context.Background(), &tt.task)
			if err == nil {
				t.Fatal("expected error")
			}
			if !contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestGetTask_NotFound(t *testing.T) {
	repo := newMockTaskRepo()
	svc := service.NewTaskService(repo)

	_, err := svc.GetTask(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListTasks_DefaultPagination(t *testing.T) {
	repo := newMockTaskRepo()
	svc := service.NewTaskService(repo)

	_ = svc.CreateTask(context.Background(), &domain.Task{Title: "Task 1"})
	_ = svc.CreateTask(context.Background(), &domain.Task{Title: "Task 2"})

	tasks, total, err := svc.ListTasks(context.Background(), domain.TaskFilter{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if total < 1 {
		t.Fatalf("expected at least 1 task, got %d", total)
	}
	if len(tasks) < 1 {
		t.Fatal("expected tasks in result")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
