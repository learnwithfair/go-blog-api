# Blog REST API

A production-ready Blog REST API built with Golang, Gin, PostgreSQL, GORM, and JWT Authentication following Clean Architecture principles.

---

## Folder Structure

```
blog-api/
├── cmd/
│   └── main.go                     # Application entry point
├── config/
│   └── config.go                   # Environment configuration loader
├── controllers/
│   ├── auth_controller.go          # Auth HTTP handlers
│   └── blog_controller.go          # Blog HTTP handlers
├── database/
│   └── database.go                 # PostgreSQL connection & auto-migration
├── dto/
│   ├── auth_dto.go                 # Auth request/response DTOs
│   └── blog_dto.go                 # Blog request/query DTOs
├── middleware/
│   ├── auth_middleware.go          # JWT auth middleware
│   ├── cors_middleware.go          # CORS headers middleware
│   ├── logger_middleware.go        # Request logger middleware
│   └── recovery_middleware.go      # Panic recovery middleware
├── migrations/
│   ├── 000001_init_schema.up.sql   # Forward migration
│   └── 000001_init_schema.down.sql # Rollback migration
├── models/
│   ├── user.go                     # User GORM model
│   └── blog.go                     # Blog GORM model
├── pkg/
│   ├── apperror/
│   │   └── errors.go               # Typed application errors
│   └── response/
│       └── response.go             # Structured JSON response helpers
├── repositories/
│   ├── user_repository.go          # User DB operations
│   └── blog_repository.go          # Blog DB operations
├── routes/
│   └── routes.go                   # Route registration
├── services/
│   ├── auth_service.go             # Auth business logic
│   └── blog_service.go             # Blog business logic
├── utils/
│   ├── hash.go                     # bcrypt helpers
│   ├── jwt.go                      # JWT generate/validate
│   ├── pagination.go               # Pagination calculator
│   ├── slug.go                     # Slug generator
│   └── validator.go                # Validation error formatter
├── .env                            # Local environment variables (git-ignored)
├── .env.example                    # Environment variable template
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── Makefile
└── README.md
```

---

## Tech Stack

| Layer        | Technology                    |
|--------------|-------------------------------|
| Language     | Go 1.21+                      |
| Framework    | Gin v1.9                      |
| Database     | PostgreSQL 16                 |
| ORM          | GORM v1.25                    |
| Auth         | JWT (golang-jwt/jwt v5)       |
| Password     | bcrypt                        |
| UUID         | google/uuid                   |
| Slug         | gosimple/slug                 |
| Config       | joho/godotenv                 |
| Container    | Docker + Docker Compose       |

---

## API Endpoints

### Auth

| Method | Path                  | Auth Required | Description     |
|--------|-----------------------|---------------|-----------------|
| POST   | /api/v1/auth/register | No            | Register user   |
| POST   | /api/v1/auth/login    | No            | Login user      |
| POST   | /api/v1/auth/logout   | Yes           | Logout user     |

### Blogs

| Method | Path                       | Auth Required | Description          |
|--------|----------------------------|---------------|----------------------|
| GET    | /api/v1/blogs              | No            | List all blogs       |
| GET    | /api/v1/blogs/:id          | No            | Get blog by UUID     |
| GET    | /api/v1/blogs/slug/:slug   | No            | Get blog by slug     |
| POST   | /api/v1/blogs              | Yes           | Create blog          |
| PUT    | /api/v1/blogs/:id          | Yes           | Update blog          |
| DELETE | /api/v1/blogs/:id          | Yes           | Delete blog          |

### Query Parameters (GET /api/v1/blogs)

| Param  | Type   | Default | Description              |
|--------|--------|---------|--------------------------|
| page   | int    | 1       | Page number              |
| limit  | int    | 10      | Results per page (max 100)|
| search | string | ""      | Search by title (ILIKE)  |

---

## Request & Response Examples

### Register

**POST** `/api/v1/auth/register`
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "secret123"
}
```

**Response 201**
```json
{
  "success": true,
  "message": "registration successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com"
    }
  }
}
```

### Login

**POST** `/api/v1/auth/login`
```json
{
  "email": "john@example.com",
  "password": "secret123"
}
```

### Create Blog

**POST** `/api/v1/blogs`

Header: `Authorization: Bearer <token>`
```json
{
  "title": "My First Blog Post",
  "content": "This is the full content of the blog post."
}
```

**Response 201**
```json
{
  "success": true,
  "message": "blog created successfully",
  "data": {
    "id": "...",
    "user_id": "...",
    "title": "My First Blog Post",
    "slug": "my-first-blog-post",
    "content": "This is the full content of the blog post.",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z",
    "author": {
      "id": "...",
      "name": "John Doe",
      "email": "john@example.com"
    }
  }
}
```

### List Blogs with Pagination

**GET** `/api/v1/blogs?page=1&limit=5&search=golang`

**Response 200**
```json
{
  "success": true,
  "message": "blogs retrieved successfully",
  "data": [...],
  "meta": {
    "page": 1,
    "limit": 5,
    "total": 42,
    "total_pages": 9
  }
}
```

---

## Environment Variables

Copy `.env.example` to `.env` and fill in your values:

```bash
cp .env.example .env
```

| Variable         | Description                        | Default       |
|------------------|------------------------------------|---------------|
| APP_PORT         | HTTP server port                   | 8080          |
| APP_ENV          | Environment (development/production)| development  |
| DB_HOST          | PostgreSQL host                    | localhost     |
| DB_PORT          | PostgreSQL port                    | 5432          |
| DB_USER          | PostgreSQL user                    | postgres      |
| DB_PASSWORD      | PostgreSQL password                | secret        |
| DB_NAME          | PostgreSQL database name           | blog_db       |
| DB_SSLMODE       | PostgreSQL SSL mode                | disable       |
| JWT_SECRET       | JWT signing secret (change this!)  | changeme      |
| JWT_EXPIRY_HOURS | JWT token validity in hours        | 72            |

---

## Installation & Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- Docker & Docker Compose (optional)

### 1. Clone the repository

```bash
git clone https://github.com/learnwithfair/go-blog-api.git
cd go-blog-api
```

### 2. Install Go dependencies

```bash
go mod tidy
```

### 3. Configure environment

```bash
cp .env.example .env
# Edit .env with your database credentials and JWT secret
```

### 4. Create the PostgreSQL database

```bash
psql -U postgres -c "CREATE DATABASE blog_db;"
```

### 5. Run database migrations (manual SQL)

```bash
psql -U postgres -d blog_db -f migrations/000001_init_schema.up.sql
```

> GORM AutoMigrate also runs on startup and handles schema creation automatically.

### 6. Run the application

```bash
go run ./cmd/main.go
```

Or using Make:

```bash
make run
```

---

## Docker Setup

### Run with Docker Compose (recommended)

```bash
# Build and start all services (app + postgres)
docker compose up -d

# View logs
docker compose logs -f app

# Stop all services
docker compose down

# Stop and remove volumes
docker compose down -v
```

### Build Docker image manually

```bash
docker build -t blog-api:latest .

docker run -d \
  -p 8080:8080 \
  --env-file .env \
  --name blog_api \
  blog-api:latest
```

---

## Go Package Installation

```bash
go get github.com/gin-gonic/gin@v1.9.1
go get github.com/golang-jwt/jwt/v5@v5.2.1
go get github.com/google/uuid@v1.6.0
go get github.com/gosimple/slug@v1.14.0
go get github.com/joho/godotenv@v1.5.1
go get golang.org/x/crypto@v0.22.0
go get gorm.io/driver/postgres@v1.5.7
go get gorm.io/gorm@v1.25.9
```

---

## Build for Production

```bash
# Build binary
go build -ldflags="-w -s" -o ./bin/blog-api ./cmd/main.go

# Run binary
./bin/blog-api
```

Or using Make:

```bash
make build
./bin/blog-api
```

---

## Migration Commands

```bash
# Apply migration
psql -U postgres -d blog_db -f migrations/000001_init_schema.up.sql

# Rollback migration
psql -U postgres -d blog_db -f migrations/000001_init_schema.down.sql

# Using DATABASE_URL
DATABASE_URL="postgres://postgres:secret@localhost:5432/blog_db?sslmode=disable"
psql "$DATABASE_URL" -f migrations/000001_init_schema.up.sql
```

---

## Makefile Commands

```bash
make run           # Run locally with go run
make build         # Compile binary to ./bin/
make tidy          # Run go mod tidy
make test          # Run all tests
make lint          # Run golangci-lint
make docker-build  # Build Docker image
make docker-up     # Start Docker Compose stack
make docker-down   # Stop Docker Compose stack
make docker-logs   # Tail app container logs
make migrate-up    # Apply SQL migration via psql
make migrate-down  # Rollback SQL migration via psql
```

---

## Architecture Overview

```
HTTP Request
    │
    ▼
[Middleware]  ← CORS, Logger, Recovery, Auth (JWT)
    │
    ▼
[Controller]  ← Bind & validate request, call service, return response
    │
    ▼
[Service]     ← Business logic, orchestration, ownership checks
    │
    ▼
[Repository]  ← Database queries via GORM (no raw SQL)
    │
    ▼
[PostgreSQL]
```

Each layer depends only on the layer below it through interfaces, enabling easy unit testing and swappable implementations.

---

## Security Notes

- Passwords are hashed with bcrypt (cost 10)
- JWT tokens are signed with HS256
- All DB queries go through GORM — no raw string interpolation (SQL injection safe)
- User ownership is validated at the service layer before any mutation
- JWT secret must be changed from the default before deploying to production
