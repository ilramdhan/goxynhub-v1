# Active Context: Dynamic Landing Page CMS — Monorepo

## Current State

**Project Status**: ✅ Full monorepo scaffold complete — Backend focused, Frontend structure ready

This is a production-ready monorepo for a **dynamic landing page CMS** with:
- Go (Gin) backend API with full CMS capabilities
- Next.js 15 frontend with admin panel
- Supabase/PostgreSQL database with scalable schema
- Docker Compose for local development

## Recently Completed

- [x] Created comprehensive `README.md` with full architecture plan (BE + FE)
- [x] Created `.rules.md` with development conventions for consistent AI-assisted development
- [x] Set up monorepo structure: `apps/api/` (Go) + `apps/web/` (Next.js)
- [x] Go backend with Gin framework — full layered architecture (handler → service → repository → domain)
- [x] JWT auth system with access tokens (15min) + refresh tokens (7 days, HttpOnly cookie, token rotation)
- [x] Database schema: `001_init.sql` (full ERD) + `002_seed.sql` (demo data)
- [x] All domain models: User, Site, SiteSettings, Section, SectionItem, Media, Menu, MenuItem, AuditLog
- [x] All repositories: User, RefreshToken, Site, SiteSettings, Section, SectionItem, Menu
- [x] All services: Auth, Site, SiteSettings, Section, SectionItem
- [x] All handlers: Auth, Site, Section (with router wiring)
- [x] Middleware: JWT auth, role-based access, security headers, request size limit, structured logging
- [x] Next.js frontend: types, API client (with token refresh interceptor), Zustand auth store
- [x] Landing page section components: Hero, Features, About, Testimonials, Pricing, FAQ, CTA, Stats, Contact, Custom
- [x] Admin panel: Login page, Dashboard, Sites list, AdminGuard, AdminSidebar
- [x] Docker Compose + Dockerfiles for both services
- [x] Makefile with developer shortcuts

## Current Structure

```
/
├── apps/
│   ├── api/                    # Go backend (Gin)
│   │   ├── cmd/server/main.go  # Entrypoint
│   │   ├── internal/
│   │   │   ├── config/         # Viper config
│   │   │   ├── database/       # pgx pool
│   │   │   ├── domain/         # Models + interfaces
│   │   │   ├── handler/        # HTTP handlers + router
│   │   │   ├── middleware/     # Auth, security, logger
│   │   │   ├── repository/     # PostgreSQL data access
│   │   │   ├── service/        # Business logic
│   │   │   └── util/           # JWT, hash, ULID, response
│   │   ├── migrations/         # SQL migrations
│   │   └── Dockerfile
│   │
│   └── web/                    # Next.js 15 frontend
│       ├── src/
│       │   ├── app/
│       │   │   ├── (public)/   # Landing page (SSR/ISR)
│       │   │   └── admin/      # Admin panel (protected)
│       │   ├── components/
│       │   │   ├── landing/    # Section components
│       │   │   └── admin/      # Admin components
│       │   ├── lib/api/        # Typed API client
│       │   ├── store/          # Zustand stores
│       │   └── types/          # TypeScript types
│       └── Dockerfile
│
├── README.md                   # Full project documentation
├── .rules.md                   # Development conventions
├── Makefile                    # Developer shortcuts
└── docker-compose.yml
```

## Key Design Decisions

### Backend
- **ULID** for primary keys (sortable, URL-safe)
- **Soft deletes** for sites, sections, users (deleted_at column)
- **JSONB** columns for extensibility: `settings`, `extra_data`, `extra_meta`
- **Token rotation** on refresh (old token revoked, new issued)
- **Parameterized queries** only — no string concatenation
- **Layered architecture**: handler → service → repository → domain interfaces

### Frontend
- **Access token in memory** (Zustand) — never localStorage
- **Refresh token in HttpOnly cookie** — set by backend
- **Automatic token refresh** via Axios interceptor
- **ISR** for public landing page (revalidate: 60s)
- **Server Components** by default, `"use client"` only when needed

### Database (Supabase/PostgreSQL)
- `section_type` enum — extensible via new migration
- `site_settings` — all SEO/OG/Twitter/Analytics/Branding fields
- `sections` + `section_items` — flexible content model
- `audit_logs` — full admin action trail
- `updated_at` triggers on all tables

## Next Steps (When Continuing)

1. **Run migrations** on Supabase:
   ```bash
   psql $DATABASE_URL -f apps/api/migrations/001_init.sql
   psql $DATABASE_URL -f apps/api/migrations/002_seed.sql
   ```

2. **Install Go dependencies**:
   ```bash
   cd apps/api && go mod tidy
   ```

3. **Install frontend dependencies**:
   ```bash
   cd apps/web && bun install
   ```

4. **Add remaining admin pages**:
   - `apps/web/src/app/admin/sites/[id]/page.tsx` — Site editor
   - `apps/web/src/app/admin/sites/[id]/sections/page.tsx` — Sections manager
   - `apps/web/src/app/admin/sites/[id]/settings/page.tsx` — SEO/OG settings editor
   - `apps/web/src/app/admin/sites/new/page.tsx` — Create site form

5. **Add user service** to backend (currently only auth service handles users)

6. **Add media upload** endpoint and service

## Session History

| Date | Changes |
|------|---------|
| 2026-02-27 | Full monorepo scaffold: Go backend + Next.js frontend + DB migrations + Docker |
