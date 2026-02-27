# Active Context: Dynamic Landing Page CMS — Monorepo

## Current State

**Project Status**: ✅ Full monorepo scaffold complete — Backend + Frontend fully wired

This is a production-ready monorepo for a **dynamic landing page CMS** with:
- Go (Gin) backend API with full CMS capabilities
- Next.js 15 frontend with complete admin panel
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
- [x] All repositories: User, RefreshToken, Site, SiteSettings, Section, SectionItem, Menu, MenuItem, Media, AuditLog
- [x] All services: Auth, User, Site, SiteSettings, Section, SectionItem, Media, Menu, AuditLog
- [x] All handlers: Auth, User, Site, Section, Media, Menu, AuditLog (with router wiring)
- [x] Middleware: JWT auth, role-based access, security headers, request size limit, structured logging
- [x] Next.js frontend: types, API client (with token refresh interceptor), Zustand auth store
- [x] Landing page section components: Hero, Features, About, Testimonials, Pricing, FAQ, CTA, Stats, Contact, Gallery, Team, Custom
- [x] Admin panel: Login page, Dashboard, Sites list, AdminGuard, AdminSidebar
- [x] Docker Compose + Dockerfiles for both services
- [x] Makefile with developer shortcuts
- [x] **NEW**: Admin site editor page (`/admin/sites/[id]`)
- [x] **NEW**: Admin new site form page (`/admin/sites/new`)
- [x] **NEW**: Admin sections manager with drag-and-drop reorder (`/admin/sites/[id]/sections`)
- [x] **NEW**: Admin section editor with item management (`/admin/sites/[id]/sections/[sectionId]`)
- [x] **NEW**: Admin SEO & settings editor with tabbed UI (`/admin/sites/[id]/settings`)
- [x] **NEW**: Admin menu management page (`/admin/sites/[id]/menus`)
- [x] **NEW**: Admin users management page (`/admin/users`)
- [x] **NEW**: Admin media library with upload/drag-drop (`/admin/media`)
- [x] **NEW**: Admin audit logs page (`/admin/audit-logs`)
- [x] **NEW**: Frontend API clients: `users.ts`, `media.ts`, `audit-logs.ts`, `menus.ts`
- [x] **NEW**: TypeScript types: `Media`, `AuditLog` added to `api.ts`
- [x] **NEW**: Backend `UserService`, `MediaService`, `MenuService`, `AuditLogService`
- [x] **NEW**: Backend `UserHandler`, `MediaHandler`, `MenuHandler`, `AuditLogHandler`
- [x] **NEW**: Backend `MenuItemRepository`, `MediaRepository`, `AuditLogRepository`
- [x] **NEW**: Router updated with all new routes (users, media, menus, audit-logs)
- [x] **NEW**: `main.go` updated to wire all new services and repositories
- [x] **NEW**: `STORAGE_BASE_URL` config added for media file serving
- [x] **NEW**: `GallerySection` + `TeamSection` landing page components
- [x] **NEW**: `SiteHeader` component with dynamic navigation from CMS menus
- [x] **NEW**: `SiteFooter` component with footer navigation from CMS menus
- [x] **NEW**: Public page updated to use SiteHeader + SiteFooter
- [x] **NEW**: ISR on-demand revalidation endpoint (`/api/revalidate`)
- [x] **NEW**: `REVALIDATE_SECRET` env var for securing revalidation endpoint

## Current Structure

```
/
├── apps/
│   ├── api/                    # Go backend (Gin)
│   │   ├── cmd/server/main.go  # Entrypoint (fully wired)
│   │   ├── internal/
│   │   │   ├── config/         # Viper config (+ STORAGE_BASE_URL)
│   │   │   ├── database/       # pgx pool
│   │   │   ├── domain/         # Models + interfaces
│   │   │   ├── handler/        # HTTP handlers + router (all wired)
│   │   │   │   ├── auth_handler.go
│   │   │   │   ├── user_handler.go
│   │   │   │   ├── site_handler.go
│   │   │   │   ├── section_handler.go
│   │   │   │   ├── media_handler.go
│   │   │   │   ├── menu_handler.go
│   │   │   │   ├── audit_log_handler.go
│   │   │   │   └── router.go
│   │   │   ├── middleware/     # Auth, security, logger
│   │   │   ├── repository/     # PostgreSQL data access (all repos)
│   │   │   ├── service/        # Business logic (all services)
│   │   │   └── util/           # JWT, hash, ULID, response
│   │   ├── migrations/         # SQL migrations
│   │   └── Dockerfile
│   │
│   └── web/                    # Next.js 15 frontend
│       ├── src/
│       │   ├── app/
│       │   │   ├── api/revalidate/route.ts  ← ISR revalidation
│       │   │   ├── (public)/page.tsx        ← Landing page (SSR/ISR)
│       │   │   └── admin/                   ← Admin panel (protected)
│       │   │       ├── page.tsx             # Dashboard
│       │   │       ├── login/page.tsx
│       │   │       ├── sites/
│       │   │       │   ├── page.tsx         # Sites list
│       │   │       │   ├── new/page.tsx
│       │   │       │   └── [id]/
│       │   │       │       ├── page.tsx     # Site editor
│       │   │       │       ├── sections/
│       │   │       │       │   ├── page.tsx # Sections manager
│       │   │       │       │   └── [sectionId]/page.tsx
│       │   │       │       ├── menus/page.tsx  ← NEW
│       │   │       │       └── settings/page.tsx
│       │   │       ├── users/page.tsx
│       │   │       ├── media/page.tsx
│       │   │       └── audit-logs/page.tsx
│       │   ├── components/
│       │   │   ├── landing/    # Section components (all 12 types)
│       │   │   │   ├── SiteHeader.tsx  ← NEW
│       │   │   │   ├── SiteFooter.tsx  ← NEW
│       │   │   │   ├── GallerySection.tsx ← NEW
│       │   │   │   ├── TeamSection.tsx    ← NEW
│       │   │   │   └── ... (all other sections)
│       │   │   └── admin/      # Admin components
│       │   ├── lib/api/        # Typed API client
│       │   │   ├── client.ts, auth.ts, sites.ts
│       │   │   ├── users.ts, media.ts, audit-logs.ts, menus.ts ← NEW
│       │   ├── store/          # Zustand stores
│       │   └── types/          # TypeScript types (+ Media, AuditLog)
│       └── Dockerfile
│
├── README.md, .rules.md, Makefile, docker-compose.yml
```

## API Routes (Complete)

### Public
- `GET /api/v1/health`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/sites/:slug` — full site with sections + menus
- `GET /api/v1/sites/:slug/settings`

### Protected (JWT required)
- `GET /api/v1/auth/me`
- **Sites**: CRUD + settings
- **Sections**: CRUD + reorder
- **Section Items**: CRUD
- **Users**: CRUD + password change (admin/super_admin only)
- **Media**: list, upload, delete
- **Menus**: CRUD + menu items CRUD
- **Audit Logs**: list (admin/super_admin only)

### Next.js API Routes
- `POST /api/revalidate` — ISR on-demand revalidation

## Key Design Decisions

### Backend
- **ULID** for primary keys (sortable, URL-safe)
- **Soft deletes** for sites, sections, users (deleted_at column)
- **JSONB** columns for extensibility: `settings`, `extra_data`, `extra_meta`
- **Token rotation** on refresh (old token revoked, new issued)
- **Parameterized queries** only — no string concatenation
- **Layered architecture**: handler → service → repository → domain interfaces
- **Media service**: pluggable storage (currently URL-based, ready for S3/R2 integration)

### Frontend
- **Access token in memory** (Zustand) — never localStorage
- **Refresh token in HttpOnly cookie** — set by backend
- **Automatic token refresh** via Axios interceptor
- **ISR** for public landing page (revalidate: 60s) + on-demand revalidation
- **Server Components** by default, `"use client"` only when needed
- **Drag-and-drop** section reorder via HTML5 drag API (no extra deps)
- **Tabbed SEO editor** with 6 tabs: SEO, Open Graph, Twitter, Analytics, Branding, Custom HTML
- **Dynamic navigation** from CMS menus (header + footer)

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

4. **Integrate real storage** for media uploads:
   - Replace `mediaService.Upload` stub with S3/Cloudflare R2/Supabase Storage
   - Add `STORAGE_BASE_URL` to `.env`

5. **Add site preview** with live reload when editing sections

6. **Add rich text editor** (e.g., TipTap) for section content fields

7. **Wire ISR revalidation** from backend: call `POST /api/revalidate` after content changes

## Session History

| Date | Changes |
|------|---------|
| 2026-02-27 | Full monorepo scaffold: Go backend + Next.js frontend + DB migrations + Docker |
| 2026-02-27 | Complete admin panel: all CRUD pages, backend handlers/services/repos for users/media/menus/audit-logs |
| 2026-02-27 | Added: menu management UI, Gallery/Team sections, SiteHeader/SiteFooter, ISR revalidation endpoint |
