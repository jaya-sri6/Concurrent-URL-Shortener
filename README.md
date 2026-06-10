# Concurrent URL Shortener Service

A production-ready full-stack URL shortener built with Go, React, Redis, PostgreSQL, Docker, Prometheus, and Grafana.

## Features

- JWT authentication
- Short URL generation with custom alias support
- Redirect caching with Redis for low-latency redirects
- Analytics tracking for clicks, referrers, browser and device data
- Dashboard UI with responsive Tailwind design
- Docker Compose stack with Nginx reverse proxy
- Prometheus metrics and Grafana visualization
- Graceful shutdown, structured logging, and rate limiting

## Folder structure

- `backend/` — Go API server
- `frontend/` — React + Vite UI
- `nginx/` — reverse proxy config
- `prometheus/` — monitoring configuration
- `.github/workflows/ci.yml` — CI pipeline

## Quick start

1. Copy environment sample:

```bash
cp .env.example .env
cp backend/.env.example backend/.env
```

2. Run the stack:

- On macOS/Linux with GNU Make:

```bash
make up
```

- On Windows PowerShell:

```powershell
.\start.ps1
```

> Make sure Docker Desktop is running and using the Linux container backend before starting the stack.

3. Visit:

- App: `http://localhost`
- Frontend: `http://localhost:5173`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`

## Local development

### Backend

```bash
cd backend
go mod tidy
go test ./...
go run ./cmd/api
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Docker commands

```bash
make up
make down
make logs
```

## Benchmarking

Add K6 or load testing scripts under `benchmark/` and run them against the API. The backend exposes `/metrics` and `/debug/pprof` for performance monitoring.

## Production-ready notes

- Use a secure `JWT_SECRET` in production
- Replace `postgres` and `redis` credentials with strong values
- Configure CORS origins for your deployment domain
- Use managed PostgreSQL and Redis instances for scale

## Architecture overview

```
Browser -> Nginx -> Frontend
                   \-> Backend API -> Redis cache / PostgreSQL
                                              \-> Analytics pipeline
                                              \-> Prometheus metrics
```

## API Endpoints

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/url/shorten`
- `GET /:shortCode`
- `GET /api/url/all`
- `DELETE /api/url/:id`
- `GET /api/analytics/:shortCode`
- `GET /health`

## Monitoring

- Prometheus scrapes `backend:8080/metrics`
- Grafana can be configured to visualize HTTP and analytics KPIs
- Pprof is enabled at `/debug/pprof`
