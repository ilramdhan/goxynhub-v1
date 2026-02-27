-- ============================================================
-- Migration: 001_init.sql
-- Description: Initial schema for Dynamic Landing Page CMS
-- ============================================================

-- +migrate Up

-- Enable extensions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- ENUMS
-- ============================================================

CREATE TYPE user_role AS ENUM ('super_admin', 'admin', 'editor');

CREATE TYPE section_type AS ENUM (
    'hero',
    'features',
    'about',
    'testimonials',
    'pricing',
    'faq',
    'cta',
    'gallery',
    'team',
    'stats',
    'contact',
    'custom'
);

-- ============================================================
-- USERS
-- ============================================================

CREATE TABLE users (
    id              TEXT PRIMARY KEY,
    email           TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    name            TEXT NOT NULL,
    role            user_role NOT NULL DEFAULT 'editor',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role ON users(role) WHERE deleted_at IS NULL;

-- ============================================================
-- REFRESH TOKENS
-- ============================================================

CREATE TABLE refresh_tokens (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  TEXT NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at  TIMESTAMPTZ,
    user_agent  TEXT,
    ip_address  TEXT
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- ============================================================
-- SITES
-- ============================================================

CREATE TABLE sites (
    id          TEXT PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_by  TEXT NOT NULL REFERENCES users(id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_sites_slug ON sites(slug) WHERE deleted_at IS NULL;
CREATE INDEX idx_sites_is_active ON sites(is_active) WHERE deleted_at IS NULL;

-- ============================================================
-- SITE SETTINGS
-- ============================================================

CREATE TABLE site_settings (
    id                      TEXT PRIMARY KEY,
    site_id                 TEXT NOT NULL UNIQUE REFERENCES sites(id) ON DELETE CASCADE,

    -- Basic SEO
    meta_title              TEXT NOT NULL DEFAULT '',
    meta_description        TEXT NOT NULL DEFAULT '',
    meta_keywords           TEXT NOT NULL DEFAULT '',
    canonical_url           TEXT NOT NULL DEFAULT '',

    -- Open Graph
    og_title                TEXT NOT NULL DEFAULT '',
    og_description          TEXT NOT NULL DEFAULT '',
    og_image                TEXT NOT NULL DEFAULT '',
    og_type                 TEXT NOT NULL DEFAULT 'website',
    og_site_name            TEXT NOT NULL DEFAULT '',
    og_locale               TEXT NOT NULL DEFAULT 'en_US',

    -- Twitter Card
    twitter_card            TEXT NOT NULL DEFAULT 'summary_large_image',
    twitter_site            TEXT NOT NULL DEFAULT '',
    twitter_creator         TEXT NOT NULL DEFAULT '',
    twitter_title           TEXT NOT NULL DEFAULT '',
    twitter_description     TEXT NOT NULL DEFAULT '',
    twitter_image           TEXT NOT NULL DEFAULT '',

    -- Favicon & Icons
    favicon_url             TEXT NOT NULL DEFAULT '',
    apple_touch_icon        TEXT NOT NULL DEFAULT '',

    -- Analytics
    google_analytics_id     TEXT NOT NULL DEFAULT '',
    google_tag_manager_id   TEXT NOT NULL DEFAULT '',
    facebook_pixel_id       TEXT NOT NULL DEFAULT '',

    -- Branding
    logo_url                TEXT NOT NULL DEFAULT '',
    logo_dark_url           TEXT NOT NULL DEFAULT '',
    primary_color           TEXT NOT NULL DEFAULT '#3B82F6',
    secondary_color         TEXT NOT NULL DEFAULT '#1E40AF',
    font_family             TEXT NOT NULL DEFAULT 'Inter',

    -- Custom HTML injection
    custom_head_html        TEXT NOT NULL DEFAULT '',
    custom_body_html        TEXT NOT NULL DEFAULT '',

    -- Extensible metadata (JSONB for future fields)
    extra_meta              JSONB NOT NULL DEFAULT '{}',

    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- SECTIONS
-- ============================================================

CREATE TABLE sections (
    id                  TEXT PRIMARY KEY,
    site_id             TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    type                section_type NOT NULL,
    title               TEXT NOT NULL DEFAULT '',
    subtitle            TEXT NOT NULL DEFAULT '',
    content             TEXT NOT NULL DEFAULT '',
    image_url           TEXT NOT NULL DEFAULT '',
    video_url           TEXT NOT NULL DEFAULT '',
    background_color    TEXT NOT NULL DEFAULT '',
    background_image    TEXT NOT NULL DEFAULT '',
    text_color          TEXT NOT NULL DEFAULT '',
    is_visible          BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order          INTEGER NOT NULL DEFAULT 0,

    -- Type-specific settings (JSONB for extensibility)
    settings            JSONB NOT NULL DEFAULT '{}',

    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);

CREATE INDEX idx_sections_site_id ON sections(site_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_sections_sort_order ON sections(site_id, sort_order) WHERE deleted_at IS NULL;
CREATE INDEX idx_sections_type ON sections(type) WHERE deleted_at IS NULL;
CREATE INDEX idx_sections_is_visible ON sections(site_id, is_visible) WHERE deleted_at IS NULL;

-- ============================================================
-- SECTION ITEMS
-- ============================================================

CREATE TABLE section_items (
    id              TEXT PRIMARY KEY,
    section_id      TEXT NOT NULL REFERENCES sections(id) ON DELETE CASCADE,

    -- Common fields
    title           TEXT NOT NULL DEFAULT '',
    subtitle        TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    image_url       TEXT NOT NULL DEFAULT '',
    icon_name       TEXT NOT NULL DEFAULT '',
    link_url        TEXT NOT NULL DEFAULT '',
    link_text       TEXT NOT NULL DEFAULT '',
    badge_text      TEXT NOT NULL DEFAULT '',

    -- Author/Testimonial fields
    author_name     TEXT NOT NULL DEFAULT '',
    author_title    TEXT NOT NULL DEFAULT '',
    author_image    TEXT NOT NULL DEFAULT '',
    rating          SMALLINT NOT NULL DEFAULT 0 CHECK (rating >= 0 AND rating <= 5),

    -- Pricing fields
    price           TEXT NOT NULL DEFAULT '',
    price_period    TEXT NOT NULL DEFAULT '',
    is_highlighted  BOOLEAN NOT NULL DEFAULT FALSE,

    -- Display
    is_visible      BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order      INTEGER NOT NULL DEFAULT 0,

    -- Extensible data (JSONB for future fields)
    extra_data      JSONB NOT NULL DEFAULT '{}',

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_section_items_section_id ON section_items(section_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_section_items_sort_order ON section_items(section_id, sort_order) WHERE deleted_at IS NULL;

-- ============================================================
-- MEDIA
-- ============================================================

CREATE TABLE media (
    id              TEXT PRIMARY KEY,
    uploaded_by     TEXT NOT NULL REFERENCES users(id),
    file_name       TEXT NOT NULL,
    file_size       BIGINT NOT NULL DEFAULT 0,
    mime_type       TEXT NOT NULL,
    url             TEXT NOT NULL,
    storage_path    TEXT NOT NULL,
    alt_text        TEXT NOT NULL DEFAULT '',
    width           INTEGER NOT NULL DEFAULT 0,
    height          INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX idx_media_uploaded_by ON media(uploaded_by) WHERE deleted_at IS NULL;
CREATE INDEX idx_media_mime_type ON media(mime_type) WHERE deleted_at IS NULL;

-- ============================================================
-- MENUS
-- ============================================================

CREATE TABLE menus (
    id          TEXT PRIMARY KEY,
    site_id     TEXT NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    location    TEXT NOT NULL DEFAULT 'header', -- header, footer, sidebar
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_menus_site_id ON menus(site_id);

-- ============================================================
-- MENU ITEMS
-- ============================================================

CREATE TABLE menu_items (
    id          TEXT PRIMARY KEY,
    menu_id     TEXT NOT NULL REFERENCES menus(id) ON DELETE CASCADE,
    parent_id   TEXT REFERENCES menu_items(id) ON DELETE SET NULL,
    label       TEXT NOT NULL,
    url         TEXT NOT NULL,
    target      TEXT NOT NULL DEFAULT '_self', -- _self, _blank
    icon_name   TEXT NOT NULL DEFAULT '',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_menu_items_menu_id ON menu_items(menu_id);
CREATE INDEX idx_menu_items_parent_id ON menu_items(parent_id);

-- ============================================================
-- AUDIT LOGS
-- ============================================================

CREATE TABLE audit_logs (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL REFERENCES users(id),
    action      TEXT NOT NULL,       -- create, update, delete, login, logout
    resource    TEXT NOT NULL,       -- site, section, user, etc.
    resource_id TEXT NOT NULL DEFAULT '',
    old_data    JSONB,
    new_data    JSONB,
    ip_address  TEXT NOT NULL DEFAULT '',
    user_agent  TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource, resource_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at DESC);

-- ============================================================
-- UPDATED_AT TRIGGER FUNCTION
-- ============================================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply trigger to all tables with updated_at
CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_sites_updated_at
    BEFORE UPDATE ON sites
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_site_settings_updated_at
    BEFORE UPDATE ON site_settings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_sections_updated_at
    BEFORE UPDATE ON sections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_section_items_updated_at
    BEFORE UPDATE ON section_items
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_menus_updated_at
    BEFORE UPDATE ON menus
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER trg_menu_items_updated_at
    BEFORE UPDATE ON menu_items
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +migrate Down

DROP TRIGGER IF EXISTS trg_menu_items_updated_at ON menu_items;
DROP TRIGGER IF EXISTS trg_menus_updated_at ON menus;
DROP TRIGGER IF EXISTS trg_section_items_updated_at ON section_items;
DROP TRIGGER IF EXISTS trg_sections_updated_at ON sections;
DROP TRIGGER IF EXISTS trg_site_settings_updated_at ON site_settings;
DROP TRIGGER IF EXISTS trg_sites_updated_at ON sites;
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS menu_items;
DROP TABLE IF EXISTS menus;
DROP TABLE IF EXISTS media;
DROP TABLE IF EXISTS section_items;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS site_settings;
DROP TABLE IF EXISTS sites;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS section_type;
DROP TYPE IF EXISTS user_role;
