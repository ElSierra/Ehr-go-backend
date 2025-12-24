# EHR Backend

Electronic Health Records backend API built with Go and PostgreSQL.

## Prerequisites

Before you begin, ensure you have the following installed on your system:

- **[Docker](https://docs.docker.com/get-docker/)** - For running the PostgreSQL database in a container
- **[Goose](https://github.com/pressly/goose)** - Database migration tool
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```
- **[SQLC](https://sqlc.dev/)** - Type-safe SQL code generator
  ```bash
  go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
  ```

## Getting Started

Follow these steps to get the development environment up and running:

### 1. Install Go Dependencies

Download and install all required Go packages:

```bash
go get
```

### 2. Start the Database

Launch the PostgreSQL database container:

```bash
make docker-run
```

The database will be accessible on the configured port with all necessary configurations.

### 3. Run Database Migrations

Apply all database schema migrations:

```bash
make goose-migrate
```

This will create all necessary tables, indexes, and database structures.

### 4. Start Development Server

Run the application in development mode with hot-reload:

```bash
make watch
```

The API server will start on **port 8080** with automatic reloading on code changes.

🎉 **You're all set!** The application is now running at `http://localhost:8080`

## Available Commands

### Development

- `make watch` - Run the application with live reload (development mode)
- `make run` - Run the application without live reload
- `make build` - Build the application binary

### Database

- `make docker-run` - Start the PostgreSQL database container
- `make docker-down` - Stop and remove the database container
- `make goose-migrate` - Run database migrations

### Testing

- `make test` - Run the test suite
- `make itest` - Run integration tests with database

### Utilities

- `make all` - Build and test the application
- `make clean` - Remove build artifacts
- `sqlc generate` - Regenerate Go code from SQL queries
