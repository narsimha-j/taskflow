# TaskFlow - Task Management API & App

## Status: Approved
## Author: architect
## Date: 2026-04-07

### 1. Overview
TaskFlow is a cross-platform task management application with a Go REST API backend and Flutter frontend. Users can create, read, update, and delete tasks, organize them into projects, and track completion status.

### 2. Requirements

#### Functional Requirements
- **FR-001**: Users can create tasks with title, description, priority, and due date
- **FR-002**: Users can list tasks with filtering by status, priority, and project
- **FR-003**: Users can update task status (todo, in_progress, done)
- **FR-004**: Users can delete tasks (soft delete)
- **FR-005**: Users can create projects to group tasks
- **FR-006**: Users can assign tasks to projects

#### Non-Functional Requirements
- **NFR-001**: API response time < 200ms for list operations
- **NFR-002**: Support 1000 concurrent users
- **NFR-003**: Cross-platform: Android, iOS, Web, macOS, Linux, Windows
- **NFR-004**: Offline-first with sync capability (future phase)

### 3. API Contract

#### Base URL: `/api/v1`

#### Tasks
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/tasks` | Create a task |
| GET | `/tasks` | List tasks (query params: status, priority, project_id, page, limit) |
| GET | `/tasks/:id` | Get task by ID |
| PUT | `/tasks/:id` | Update a task |
| DELETE | `/tasks/:id` | Soft delete a task |

#### Projects
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/projects` | Create a project |
| GET | `/projects` | List projects |
| GET | `/projects/:id` | Get project with tasks |
| PUT | `/projects/:id` | Update a project |
| DELETE | `/projects/:id` | Soft delete a project |

#### Task Schema
```json
{
  "id": "uuid",
  "title": "string (required, 1-200 chars)",
  "description": "string (optional, max 2000 chars)",
  "status": "todo | in_progress | done",
  "priority": "low | medium | high | urgent",
  "project_id": "uuid (optional)",
  "due_date": "RFC3339 (optional)",
  "created_at": "RFC3339",
  "updated_at": "RFC3339",
  "deleted_at": "RFC3339 (null if not deleted)"
}
```

#### Project Schema
```json
{
  "id": "uuid",
  "name": "string (required, 1-100 chars)",
  "description": "string (optional, max 500 chars)",
  "color": "string (hex color, optional)",
  "task_count": "integer",
  "created_at": "RFC3339",
  "updated_at": "RFC3339"
}
```

#### Error Response
```json
{
  "error": {
    "code": "string",
    "message": "string"
  }
}
```

### 4. Data Model

#### tasks
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() |
| title | VARCHAR(200) | NOT NULL |
| description | TEXT | |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'todo' |
| priority | VARCHAR(10) | NOT NULL, DEFAULT 'medium' |
| project_id | UUID | FK -> projects(id), NULLABLE |
| due_date | TIMESTAMPTZ | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() |
| deleted_at | TIMESTAMPTZ | |

#### projects
| Column | Type | Constraints |
|--------|------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() |
| name | VARCHAR(100) | NOT NULL |
| description | VARCHAR(500) | |
| color | VARCHAR(7) | |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() |
| deleted_at | TIMESTAMPTZ | |

### 5. Backend Tasks
- [ ] Initialize Go module with project layout
- [ ] Define domain entities (Task, Project)
- [ ] Implement repository interfaces
- [ ] Implement PostgreSQL repository (using sqlc)
- [ ] Implement service layer with business logic
- [ ] Implement HTTP handlers with chi router
- [ ] Add middleware (logging, recovery, CORS, request ID)
- [ ] Write database migrations
- [ ] Write unit tests for service layer
- [ ] Write integration tests for handlers

### 6. Frontend Tasks
- [ ] Initialize Flutter project with clean architecture structure
- [ ] Set up dependency injection (get_it + injectable)
- [ ] Implement task domain layer (entities, use cases, repository interface)
- [ ] Implement task data layer (API client, models, repository impl)
- [ ] Implement task BLoC (list, create, update, delete events)
- [ ] Implement task list page with filtering
- [ ] Implement task detail / edit page
- [ ] Implement project list and selection
- [ ] Add responsive layout (mobile/tablet/desktop)
- [ ] Write BLoC tests
- [ ] Write widget tests for pages

### 7. Testing Strategy
- **Backend unit tests**: Service layer with mocked repositories
- **Backend integration tests**: Handler tests with real HTTP server, mocked service
- **Frontend BLoC tests**: Test all state transitions
- **Frontend widget tests**: Test page rendering for all states
- **E2E**: Manual testing via Flutter app against running backend

### 8. Acceptance Criteria
- [ ] All CRUD operations work for tasks and projects
- [ ] API returns proper status codes and error messages
- [ ] Flutter app renders task list, supports create/edit/delete
- [ ] Filter tasks by status, priority, and project
- [ ] Responsive layout works at mobile, tablet, and desktop widths
- [ ] Backend test coverage >= 80%
- [ ] Frontend test coverage >= 80%
- [ ] No linter warnings in either codebase
