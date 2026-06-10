# Architecture Diagram

```mermaid
flowchart TD
  Browser -->|HTTP| Nginx
  Nginx --> Frontend[React + Vite]
  Nginx --> Backend[Go API]
  Backend --> Redis[Redis cache]
  Backend --> Postgres[PostgreSQL]
  Backend --> Prometheus[Metrics]
  Grafana --> Prometheus
  Backend -->|Analytics events| Postgres
```

## Overview

- React frontend runs behind Nginx for routing and static delivery.
- Go backend exposes authenticated API endpoints and performs cache-first redirects.
- Redis accelerates short-code lookup and reduces PostgreSQL read latency.
- PostgreSQL stores users, URLs, analytics events, and session metadata.
- Prometheus collects metrics from Go and Grafana visualizes them.
