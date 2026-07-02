# Task Manager Backend

Go API for the Task Manager app. Built with Gin, GORM, and PostgreSQL.

## Required Environment Variables

```bash
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=task_user
DB_PASSWORD=task_password
DB_NAME=task_db
DB_SSLMODE=disable
JWT_SECRET=change-me
COOKIE_SECURE=false
ALLOWED_ORIGINS=http://localhost:3000
```

For production, set:

```bash
COOKIE_SECURE=true
ALLOWED_ORIGINS=https://your-frontend.vercel.app
DB_SSLMODE=require
```

`ALLOWED_ORIGINS` accepts a comma-separated list.

## Local Run

```bash
go mod download
go run main.go
```

The API listens on `http://localhost:8080`.

## Docker

```bash
docker build -t task-manager-backend .
docker run --env-file .env -p 8080:8080 task-manager-backend
```

## Frontend Integration

Point the frontend Vercel app at this service with:

```bash
BACKEND_ORIGIN=https://your-backend-host
```

The frontend then proxies `/api/proxy/*` and `/uploads/*` to this backend.
