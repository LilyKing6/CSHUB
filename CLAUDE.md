# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

CSHub is a document/tutorial sharing platform (文档教程分享平台) with Chinese UI. It uses a frontend/backend separated architecture with Go (Gin) backend, Vue 3 frontend, and MySQL database.

## Development Commands

### Backend (Go + Gin)
```bash
cd backend
go run cmd/main.go                # Start backend server on :8080
```

Environment variables for backend (all optional, with defaults):
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` (default: root/root/cshub)
- `SERVER_PORT` (default: 8080), `GIN_MODE` (default: debug)
- `JWT_SECRET` (default: cshub-secret-key-2024)
- `FRONTEND_URL` (default: http://localhost:5173)
- `UPLOAD_DIR` (default: ./uploads)

Default admin account: admin / admin@cshub.com (see `internal/service/user.go` for default password)

### Frontend (Vue 3 + Vite)
```bash
cd frontend
npm install
npm run dev            # Dev server on :5173 with API proxy to :8080
npm run build          # Production build to dist/
npm run preview        # Preview production build
```

No linter or test runner is configured.

## Architecture

### Backend Structure (`backend/`)
- **Entry point**: `cmd/main.go` — wires all handlers, middleware, and routes. Auto-creates database and runs migrations on startup.
- **Layered architecture**: `handler` → `service` → `repository` → `model`
  - `handler/` — Gin HTTP handlers (request parsing, response formatting)
  - `service/` — Business logic (singleton pattern via `GetXxxService(db)`)
  - `repository/` — GORM database operations (`database.go` for connection + `AutoMigrate`)
  - `model/` — GORM model structs in `models.go`
- **Config**: `internal/config/config.go` — all config from env vars
- **Middleware**: `internal/middleware/middleware.go` — CORS, JWT auth (required/optional), admin role check
- **Utils**: `internal/utils/` — JWT, password hashing, slug generation, email

### Frontend Structure (`frontend/src/`)
- **Single API module**: `api/index.js` — axios instance with Bearer token interceptor and 401 auto-logout. All API calls organized as objects (`authAPI`, `articleAPI`, `adminAPI`, etc.)
- **Single store**: `stores/user.js` — Pinia store for auth state, user profile, and site/settings. Token and user persisted in localStorage.
- **Routing**: `router/index.js` — Vue Router with route guards (`requiresAuth`, `requiresAdmin`, `guest` meta). All views are lazy-loaded.
- **Layouts**: `layouts/MainLayout.vue` — single main layout with sticky header (categories nav, search, user menu), footer
- **Views by domain**:
  - `views/home/` — article listing, category/tag filtering, search
  - `views/article/Detail.vue` — article display with comments and highlight comments
  - `views/user/` — login, register, profile, password reset, email verification
  - `views/admin/` — dashboard, articles CRUD, categories, tags, comments, users, settings
- **Path alias**: `@` → `src/` (configured in `vite.config.js`)

### Key Patterns
- **Article slugs**: Articles and categories/tags use URL-friendly slugs (generated in `internal/utils/slug.go`)
- **Comment system**: Two types — regular comments and highlight comments (Zhihu-style text selection comments). Both support guest comments with email verification and captcha.
- **Settings system**: Key-value settings in `Setting` model, grouped by category (site, user, content, search, email). Public endpoints expose grouped settings; admin endpoints allow CRUD.
- **Auth flow**: JWT tokens (7-day expiry). Frontend stores in localStorage, attaches via axios interceptor. Backend validates via `AuthMiddleware`/`OptionalAuthMiddleware`.
- **Service singletons**: Backend services use `GetXxxService(db)` pattern that returns cached instances.
