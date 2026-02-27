-- ============================================================
-- Migration: 002_seed.sql
-- Description: Seed initial super admin user and demo site
-- ============================================================

-- +migrate Up

-- NOTE: Replace the password hash below with a bcrypt hash of your desired password.
-- Generate with: htpasswd -bnBC 12 "" "YourPassword" | tr -d ':\n'
-- Or use the Go utility: go run ./cmd/tools/hash-password/main.go "YourPassword"
-- Default password: Admin@123456 (CHANGE THIS IN PRODUCTION!)

INSERT INTO users (id, email, password_hash, name, role, is_active, created_at, updated_at)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZZA',
    'admin@example.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj4J/HS.iK8e',  -- Admin@123456
    'Super Admin',
    'super_admin',
    TRUE,
    NOW(),
    NOW()
)
ON CONFLICT (email) DO NOTHING;

-- Demo site
INSERT INTO sites (id, slug, name, description, is_active, created_by, created_at, updated_at)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZZSB',
    'demo',
    'Demo Landing Page',
    'A demo landing page to showcase the CMS capabilities',
    TRUE,
    '01HZZZZZZZZZZZZZZZZZZZZZZA',
    NOW(),
    NOW()
)
ON CONFLICT (slug) DO NOTHING;

-- Demo site settings
INSERT INTO site_settings (
    id, site_id,
    meta_title, meta_description, meta_keywords,
    og_title, og_description, og_type, og_site_name, og_locale,
    twitter_card,
    primary_color, secondary_color, font_family,
    created_at, updated_at
)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZZSS',
    '01HZZZZZZZZZZZZZZZZZZZZZZSB',
    'Demo Landing Page | Powered by CMS',
    'A fully dynamic landing page managed through our headless CMS',
    'landing page, cms, dynamic, nextjs',
    'Demo Landing Page',
    'A fully dynamic landing page managed through our headless CMS',
    'website',
    'Demo CMS',
    'en_US',
    'summary_large_image',
    '#3B82F6',
    '#1E40AF',
    'Inter',
    NOW(),
    NOW()
)
ON CONFLICT (site_id) DO NOTHING;

-- Demo hero section
INSERT INTO sections (id, site_id, type, title, subtitle, content, is_visible, sort_order, created_at, updated_at)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZSH1',
    '01HZZZZZZZZZZZZZZZZZZZZZZSB',
    'hero',
    'Build Amazing Landing Pages',
    'Powered by a fully dynamic CMS',
    'Create, manage, and publish beautiful landing pages without writing a single line of code.',
    TRUE,
    1,
    NOW(),
    NOW()
)
ON CONFLICT DO NOTHING;

-- Demo features section
INSERT INTO sections (id, site_id, type, title, subtitle, is_visible, sort_order, created_at, updated_at)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZSH2',
    '01HZZZZZZZZZZZZZZZZZZZZZZSB',
    'features',
    'Everything You Need',
    'Powerful features to build and manage your landing page',
    TRUE,
    2,
    NOW(),
    NOW()
)
ON CONFLICT DO NOTHING;

-- Demo feature items
INSERT INTO section_items (id, section_id, title, description, icon_name, is_visible, sort_order, created_at, updated_at)
VALUES
    ('01HZZZZZZZZZZZZZZZZZZZZZSI1', '01HZZZZZZZZZZZZZZZZZZZZZSH2', 'Dynamic Content', 'Change any content without touching code', 'edit', TRUE, 1, NOW(), NOW()),
    ('01HZZZZZZZZZZZZZZZZZZZZZSI2', '01HZZZZZZZZZZZZZZZZZZZZZSH2', 'SEO Optimized', 'Full control over meta tags, OG, and Twitter cards', 'search', TRUE, 2, NOW(), NOW()),
    ('01HZZZZZZZZZZZZZZZZZZZZZSI3', '01HZZZZZZZZZZZZZZZZZZZZZSH2', 'Secure Admin', 'JWT-based authentication with role management', 'shield', TRUE, 3, NOW(), NOW())
ON CONFLICT DO NOTHING;

-- Demo navigation menu
INSERT INTO menus (id, site_id, name, location, is_active, created_at, updated_at)
VALUES (
    '01HZZZZZZZZZZZZZZZZZZZZZZMN',
    '01HZZZZZZZZZZZZZZZZZZZZZZSB',
    'Main Navigation',
    'header',
    TRUE,
    NOW(),
    NOW()
)
ON CONFLICT DO NOTHING;

INSERT INTO menu_items (id, menu_id, label, url, target, sort_order, is_active, created_at, updated_at)
VALUES
    ('01HZZZZZZZZZZZZZZZZZZZZZZMI1', '01HZZZZZZZZZZZZZZZZZZZZZZMN', 'Home', '/', '_self', 1, TRUE, NOW(), NOW()),
    ('01HZZZZZZZZZZZZZZZZZZZZZZMI2', '01HZZZZZZZZZZZZZZZZZZZZZZMN', 'Features', '#features', '_self', 2, TRUE, NOW(), NOW()),
    ('01HZZZZZZZZZZZZZZZZZZZZZZMI3', '01HZZZZZZZZZZZZZZZZZZZZZZMN', 'Contact', '#contact', '_self', 3, TRUE, NOW(), NOW())
ON CONFLICT DO NOTHING;

-- +migrate Down

DELETE FROM menu_items WHERE menu_id = '01HZZZZZZZZZZZZZZZZZZZZZZMN';
DELETE FROM menus WHERE id = '01HZZZZZZZZZZZZZZZZZZZZZZMN';
DELETE FROM section_items WHERE section_id IN ('01HZZZZZZZZZZZZZZZZZZZZZSH1', '01HZZZZZZZZZZZZZZZZZZZZZSH2');
DELETE FROM sections WHERE site_id = '01HZZZZZZZZZZZZZZZZZZZZZZSB';
DELETE FROM site_settings WHERE site_id = '01HZZZZZZZZZZZZZZZZZZZZZZSB';
DELETE FROM sites WHERE id = '01HZZZZZZZZZZZZZZZZZZZZZZSB';
DELETE FROM users WHERE id = '01HZZZZZZZZZZZZZZZZZZZZZZA';
