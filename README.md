# TaskFlow

A cross-platform task management application built with **Go** (backend) and **Flutter** (frontend).

## Architecture

- **Backend**: Go REST API with clean architecture (domain/service/handler/repository layers)
- **Frontend**: Flutter with BLoC pattern and clean architecture
- **Database**: PostgreSQL

## Project Structure

```
taskflow/
  docs/specs/        # Technical specifications
  docs/api/          # API documentation
  docs/adr/          # Architecture Decision Records
  backend/           # Go REST API
    cmd/server/      # Server entrypoint
    internal/        # Application code
    migrations/      # Database migrations
  frontend/          # Flutter app
    lib/             # Application code (clean architecture)
    test/            # Tests
  .github/workflows/ # CI/CD pipelines
```

## Development

### Backend
```bash
cd backend
go run ./cmd/server
```

### Frontend
```bash
cd frontend
flutter pub get
flutter run
```

## Standards

See [STANDARDS.md](../STANDARDS.md) for engineering standards and conventions.
See [docs/specs/](docs/specs/) for technical specifications.
