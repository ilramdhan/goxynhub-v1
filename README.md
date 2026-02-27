# Dynamic Landing Page CMS — Monorepo

A full-stack, production-ready monorepo for a **dynamic landing page** with a **headless CMS admin panel**. Built with Go (Gin) for the backend and Next.js for the frontend.

---

## 📁 Monorepo Structure

```
/
├── apps/
│   ├── api/                    # Go backend (Gin framework)
│   │   ├── cmd/
│   │   │   └── server/         # Application entrypoint
│   │   ├── internal/
│   │   │   ├── config/         # App configuration (env, viper)
│   │   │   ├── database/       # DB connection, migrations
│   │   │   ├── domain/         # Domain models & interfaces
│   │   │   ├── handler/        # HTTP handlers (controllers)
│   │   │   ├── middleware/     # Auth, CORS, rate limit, logging
│   │   │   ├── repository/     # Data access layer (Supabase/PostgreSQL)
│   │   │   ├── service/        # Business logic layer
│   │   │   └── util/           # Helpers (JWT, hash, validator)
│   │   ├── migrations/         # SQL migration files
│   │   ├── .env.example
│   │   ├── Dockerfile
│   │   ├── go.mod
│   │   └── go.sum
│   │
│   └── web/                    # Next.js frontend
│       ├── src/
│       │   ├── app/            # Next.js App Router
│       │   │   ├── (public)/   # Public landing page routes
│       │   │   ├── admin/      # Admin panel routes (protected)
│       │   │   └── api/        # Next.js API routes (proxy/BFF)
│       │   ├── components/
│       │   │   ├── ui/         # Reusable UI components
│       │   │   ├── landing/    # Landing page sections
│       │   │   └── admin/      # Admin panel components
│       │   ├── lib/
│       │   │   ├── api/        # API client (fetch wrappers)
│       │   │   ├── auth/       # Auth helpers
│       │   │   └── utils/      # Utility functions
│       │   ├── hooks/          # Custom React hooks
│       │   ├── store/          # State management (Zustand)
│       │   └── types/          # TypeScript type definitions
│       ├── public/
│       ├── .env.example
│       ├── Dockerfile
│       ├── next.config.ts
│       └── package.json
│
├── packages/
│   └── shared-types/           # Shared TypeScript types (optional)
│
├── docker-compose.yml          # Local development orchestration
├── docker-compose.prod.yml     # Production orchestration
├── Makefile                    # Developer shortcuts
├── .rules.md                   # Development rules & conventions
└── README.md                   # This file
```

---

## 🏗️ Architecture Overview

### Backend (Go + Gin)

```
Request → Middleware Stack → Handler → Service → Repository → Supabase/PostgreSQL
                ↓
         [Auth, CORS, RateLimit, Logger, Recovery]
```

**Layers:**
- **Handler** — HTTP request/response, input validation
- **Service** — Business logic, orchestration
- **Repository** — Data access, SQL queries
- **Domain** — Models, interfaces, DTOs

### Frontend (Next.js 15 + App Router)

```
Public Landing Page  →  Fetches content from API (SSR/ISR)
Admin Panel          →  Protected routes, JWT auth, CMS editor
```

---

## 🗄️ Database Design (Supabase / PostgreSQL)

### Core Tables

| Table | Purpose |
|-------|---------|
| `users` | Admin users with roles |
| `refresh_tokens` | JWT refresh token store |
| `sites` | Multi-site support (one site = one landing page) |
| `site_settings` | Global site settings (SEO, OG, analytics) |
| `sections` | Landing page sections (hero, features, etc.) |
| `section_items` | Items within sections (feature cards, testimonials) |
| `media` | Uploaded media files (images, videos) |
| `menus` | Navigation menus |
| `menu_items` | Menu links |
| `audit_logs` | Admin action audit trail |

### ERD Summary

```
users (1) ──── (N) refresh_tokens
users (1) ──── (N) audit_logs
sites (1) ──── (1) site_settings
sites (1) ──── (N) sections
sections (1) ── (N) section_items
sections (N) ── (1) media [cover_image]
section_items (N) ── (1) media [image]
sites (1) ──── (N) menus
menus (1) ──── (N) menu_items
```

---

## 🔐 Authentication & Security

- **JWT Access Token** — Short-lived (15 min), signed with RS256
- **Refresh Token** — Long-lived (7 days), stored in DB + HttpOnly cookie
- **Password Hashing** — bcrypt with cost factor 12
- **Rate Limiting** — Per-IP and per-user limits
- **CORS** — Strict origin whitelist
- **Helmet** — Security headers
- **Input Validation** — `go-playground/validator`
- **SQL Injection** — Parameterized queries only
- **Audit Logging** — All admin actions logged

---

## 🚀 Getting Started

### Prerequisites

- Go 1.22+
- Bun / Node.js 20+
- Docker & Docker Compose
- Supabase account (or local PostgreSQL)

### 1. Clone & Setup

```bash
git clone <repo>
cd <repo>
cp apps/api/.env.example apps/api/.env
cp apps/web/.env.example apps/web/.env.local
```

### 2. Configure Environment

Edit `apps/api/.env`:
```env
DATABASE_URL=postgresql://user:pass@host:5432/dbname
JWT_ACCESS_SECRET=<generate-rs256-private-key>
JWT_REFRESH_SECRET=<generate-strong-secret>
ALLOWED_ORIGINS=http://localhost:3000
```

Edit `apps/web/.env.local`:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### 3. Run Database Migrations

```bash
# Using psql or Supabase SQL editor
psql $DATABASE_URL -f apps/api/migrations/001_init.sql
psql $DATABASE_URL -f apps/api/migrations/002_seed.sql
```

### 4. Start Development

```bash
# Start all services
make dev

# Or individually:
make dev-api    # Go backend on :8080
make dev-web    # Next.js on :3000
```

---

## 📡 API Endpoints

### Public (No Auth)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/sites/:slug` | Get full site content |
| `GET` | `/api/v1/sites/:slug/sections` | Get all sections |
| `GET` | `/api/v1/sites/:slug/settings` | Get site SEO/OG settings |
| `GET` | `/api/v1/health` | Health check |

### Auth

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/auth/login` | Login, returns access + refresh token |
| `POST` | `/api/v1/auth/refresh` | Refresh access token |
| `POST` | `/api/v1/auth/logout` | Revoke refresh token |
| `GET` | `/api/v1/auth/me` | Get current user |

### Admin (Requires Auth)

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/v1/admin/sites` | List all sites |
| `POST` | `/api/v1/admin/sites` | Create site |
| `PUT` | `/api/v1/admin/sites/:id` | Update site |
| `DELETE` | `/api/v1/admin/sites/:id` | Delete site |
| `GET` | `/api/v1/admin/sites/:id/settings` | Get site settings |
| `PUT` | `/api/v1/admin/sites/:id/settings` | Update site settings (SEO, OG, meta) |
| `GET` | `/api/v1/admin/sites/:id/sections` | List sections |
| `POST` | `/api/v1/admin/sites/:id/sections` | Create section |
| `PUT` | `/api/v1/admin/sections/:id` | Update section |
| `DELETE` | `/api/v1/admin/sections/:id` | Delete section |
| `PUT` | `/api/v1/admin/sections/reorder` | Reorder sections |
| `GET` | `/api/v1/admin/sections/:id/items` | List section items |
| `POST` | `/api/v1/admin/sections/:id/items` | Create section item |
| `PUT` | `/api/v1/admin/items/:id` | Update section item |
| `DELETE` | `/api/v1/admin/items/:id` | Delete section item |
| `POST` | `/api/v1/admin/media` | Upload media |
| `GET` | `/api/v1/admin/media` | List media |
| `DELETE` | `/api/v1/admin/media/:id` | Delete media |
| `GET` | `/api/v1/admin/menus` | List menus |
| `POST` | `/api/v1/admin/menus` | Create menu |
| `PUT` | `/api/v1/admin/menus/:id` | Update menu |
| `GET` | `/api/v1/admin/users` | List users (super admin) |
| `POST` | `/api/v1/admin/users` | Create user (super admin) |
| `PUT` | `/api/v1/admin/users/:id` | Update user |
| `GET` | `/api/v1/admin/audit-logs` | View audit logs |

---

## 🎨 Landing Page Sections (CMS)

Each section has a `type` field that determines its layout:

| Type | Description |
|------|-------------|
| `hero` | Hero banner with title, subtitle, CTA buttons, background image |
| `features` | Feature grid with icons, titles, descriptions |
| `about` | About section with text and image |
| `testimonials` | Testimonial carousel/grid |
| `pricing` | Pricing table |
| `faq` | Accordion FAQ |
| `cta` | Call-to-action banner |
| `gallery` | Image gallery |
| `team` | Team members grid |
| `stats` | Statistics/numbers section |
| `contact` | Contact form section |
| `custom` | Custom HTML/content block |

---

## 🛠️ Tech Stack

### Backend
- **Go 1.22** — Language
- **Gin** — HTTP framework
- **pgx/v5** — PostgreSQL driver
- **golang-jwt/jwt** — JWT tokens
- **bcrypt** — Password hashing
- **viper** — Configuration
- **zap** — Structured logging
- **go-playground/validator** — Input validation
- **ulid** — ID generation

### Frontend
- **Next.js 15** — React framework
- **TypeScript** — Type safety
- **Tailwind CSS 4** — Styling
- **Zustand** — State management
- **React Hook Form + Zod** — Form validation
- **TanStack Query** — Server state management
- **Axios** — HTTP client

### Infrastructure
- **Supabase** — PostgreSQL + Storage
- **Docker** — Containerization
- **GitHub Actions** — CI/CD

---

## 📋 Development Workflow

See [`.rules.md`](.rules.md) for full development conventions.

```bash
make help       # Show all available commands
make dev        # Start all services
make test       # Run all tests
make lint       # Lint all code
make build      # Build all services
make migrate    # Run DB migrations
```

---

## 🔄 Extending the CMS

### Adding a New Section Type

1. Add the type to `section_type` enum in DB
2. Add handler in `apps/api/internal/handler/section_handler.go`
3. Add frontend component in `apps/web/src/components/landing/`
4. Register in section renderer

### Adding New Site Settings

The `site_settings` table uses a flexible JSONB `extra_meta` column for extensibility. Add new structured fields to the migration.

---

## 📦 Deployment

```bash
# Build Docker images
make build-docker

# Deploy with Docker Compose
docker-compose -f docker-compose.prod.yml up -d
```

Environment variables for production:
- Set strong `JWT_ACCESS_SECRET` and `JWT_REFRESH_SECRET`
- Configure `ALLOWED_ORIGINS` to your domain
- Set `GIN_MODE=release`
- Configure Supabase connection string
