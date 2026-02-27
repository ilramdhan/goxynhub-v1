// ============================================================
// API Response Types
// ============================================================

export interface ApiResponse<T> {
  success: boolean;
  data: T | null;
  error: string | null;
  meta?: PaginationMeta;
}

export interface PaginationMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
}

// ============================================================
// User Types
// ============================================================

export type UserRole = 'super_admin' | 'admin' | 'editor';

export interface User {
  id: string;
  email: string;
  name: string;
  role: UserRole;
  is_active: boolean;
  last_login_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: User;
}

// ============================================================
// Site Types
// ============================================================

export type SectionType =
  | 'hero'
  | 'features'
  | 'about'
  | 'testimonials'
  | 'pricing'
  | 'faq'
  | 'cta'
  | 'gallery'
  | 'team'
  | 'stats'
  | 'contact'
  | 'custom';

export interface Site {
  id: string;
  slug: string;
  name: string;
  description: string;
  is_active: boolean;
  created_by: string;
  created_at: string;
  updated_at: string;
  settings?: SiteSettings;
  sections?: Section[];
  menus?: Menu[];
}

export interface SiteSettings {
  id: string;
  site_id: string;

  // SEO
  meta_title: string;
  meta_description: string;
  meta_keywords: string;
  canonical_url: string;

  // Open Graph
  og_title: string;
  og_description: string;
  og_image: string;
  og_type: string;
  og_site_name: string;
  og_locale: string;

  // Twitter
  twitter_card: string;
  twitter_site: string;
  twitter_creator: string;
  twitter_title: string;
  twitter_description: string;
  twitter_image: string;

  // Icons
  favicon_url: string;
  apple_touch_icon: string;

  // Analytics
  google_analytics_id: string;
  google_tag_manager_id: string;
  facebook_pixel_id: string;

  // Branding
  logo_url: string;
  logo_dark_url: string;
  primary_color: string;
  secondary_color: string;
  font_family: string;

  // Custom HTML
  custom_head_html: string;
  custom_body_html: string;

  // Extensible
  extra_meta: Record<string, unknown>;

  created_at: string;
  updated_at: string;
}

export interface Section {
  id: string;
  site_id: string;
  type: SectionType;
  title: string;
  subtitle: string;
  content: string;
  image_url: string;
  video_url: string;
  background_color: string;
  background_image: string;
  text_color: string;
  is_visible: boolean;
  sort_order: number;
  settings: Record<string, unknown>;
  created_at: string;
  updated_at: string;
  items?: SectionItem[];
}

export interface SectionItem {
  id: string;
  section_id: string;
  title: string;
  subtitle: string;
  description: string;
  image_url: string;
  icon_name: string;
  link_url: string;
  link_text: string;
  badge_text: string;
  author_name: string;
  author_title: string;
  author_image: string;
  rating: number;
  price: string;
  price_period: string;
  is_highlighted: boolean;
  is_visible: boolean;
  sort_order: number;
  extra_data: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface Menu {
  id: string;
  site_id: string;
  name: string;
  location: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  items?: MenuItem[];
}

export interface MenuItem {
  id: string;
  menu_id: string;
  parent_id: string | null;
  label: string;
  url: string;
  target: string;
  icon_name: string;
  sort_order: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  children?: MenuItem[];
}

export interface Media {
  id: string;
  uploaded_by: string;
  file_name: string;
  file_size: number;
  mime_type: string;
  url: string;
  storage_path: string;
  alt_text: string;
  width: number;
  height: number;
  created_at: string;
}

export interface AuditLog {
  id: string;
  user_id: string;
  action: string;
  resource: string;
  resource_id: string;
  old_data: Record<string, unknown> | null;
  new_data: Record<string, unknown> | null;
  ip_address: string;
  user_agent: string;
  created_at: string;
}

// ============================================================
// Request Types
// ============================================================

export interface CreateSiteRequest {
  slug: string;
  name: string;
  description?: string;
}

export interface UpdateSiteRequest {
  slug?: string;
  name?: string;
  description?: string;
  is_active?: boolean;
}

export interface UpdateSiteSettingsRequest {
  meta_title?: string;
  meta_description?: string;
  meta_keywords?: string;
  canonical_url?: string;
  og_title?: string;
  og_description?: string;
  og_image?: string;
  og_type?: string;
  og_site_name?: string;
  og_locale?: string;
  twitter_card?: string;
  twitter_site?: string;
  twitter_creator?: string;
  twitter_title?: string;
  twitter_description?: string;
  twitter_image?: string;
  favicon_url?: string;
  apple_touch_icon?: string;
  google_analytics_id?: string;
  google_tag_manager_id?: string;
  facebook_pixel_id?: string;
  logo_url?: string;
  logo_dark_url?: string;
  primary_color?: string;
  secondary_color?: string;
  font_family?: string;
  custom_head_html?: string;
  custom_body_html?: string;
  extra_meta?: Record<string, unknown>;
}

export interface CreateSectionRequest {
  type: SectionType;
  title?: string;
  subtitle?: string;
  content?: string;
  image_url?: string;
  video_url?: string;
  background_color?: string;
  background_image?: string;
  text_color?: string;
  is_visible?: boolean;
  sort_order?: number;
  settings?: Record<string, unknown>;
}

export interface UpdateSectionRequest {
  type?: SectionType;
  title?: string;
  subtitle?: string;
  content?: string;
  image_url?: string;
  video_url?: string;
  background_color?: string;
  background_image?: string;
  text_color?: string;
  is_visible?: boolean;
  sort_order?: number;
  settings?: Record<string, unknown>;
}

export interface CreateSectionItemRequest {
  title?: string;
  subtitle?: string;
  description?: string;
  image_url?: string;
  icon_name?: string;
  link_url?: string;
  link_text?: string;
  badge_text?: string;
  author_name?: string;
  author_title?: string;
  author_image?: string;
  rating?: number;
  price?: string;
  price_period?: string;
  is_highlighted?: boolean;
  is_visible?: boolean;
  sort_order?: number;
  extra_data?: Record<string, unknown>;
}
