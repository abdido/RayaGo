# RayaGo! — Backend (Go REST API)

Starter repository for RayaGo! attendance app (backend REST API in Go).

## What's included
- Go server using chi router and sqlx
- JWT auth (bcrypt password hashing)
- Check-in endpoint with gamification logic (points, streaks, badges)
- PostgreSQL migrations and seed badges
- Dockerfile & docker-compose.yml
- Unit tests for check-in logic

## Quick start (with Docker)
1. Build and run:
   ```bash
   docker compose up --build
   ```
2. Apply migrations (once DB is running):
   ```bash
   PGPASSWORD=rayagopw psql -h localhost -U rayago -d rayagodemo -f migrations/0001_init.sql
   ```
3. Register, login, and check-in (see README for curl examples).

## Notes
- This repo is a starter. Add production concerns (TLS, secrets, migrations tool, tests).
