import { apiGet, apiPost, apiPut, apiDelete } from './client';
import type {
  Site,
  SiteSettings,
  Section,
  SectionItem,
  Menu,
  CreateSiteRequest,
  UpdateSiteRequest,
  UpdateSiteSettingsRequest,
  CreateSectionRequest,
  UpdateSectionRequest,
  CreateSectionItemRequest,
  ApiResponse,
  PaginationMeta,
} from '@/types/api';

// ============================================================
// Public API
// ============================================================

export const publicApi = {
  getSite: (slug: string) =>
    apiGet<Site>(`/sites/${slug}`),

  getSiteSettings: (slug: string) =>
    apiGet<SiteSettings>(`/sites/${slug}/settings`),
};

// ============================================================
// Admin — Sites
// ============================================================

export const sitesApi = {
  list: (params?: { page?: number; per_page?: number; search?: string }) =>
    apiGet<Site[]>('/admin/sites', params as Record<string, unknown>),

  get: (id: string) =>
    apiGet<Site>(`/admin/sites/${id}`),

  create: (data: CreateSiteRequest) =>
    apiPost<Site>('/admin/sites', data),

  update: (id: string, data: UpdateSiteRequest) =>
    apiPut<Site>(`/admin/sites/${id}`, data),

  delete: (id: string) =>
    apiDelete(`/admin/sites/${id}`),

  getSettings: (id: string) =>
    apiGet<SiteSettings>(`/admin/sites/${id}/settings`),

  updateSettings: (id: string, data: UpdateSiteSettingsRequest) =>
    apiPut<SiteSettings>(`/admin/sites/${id}/settings`, data),
};

// ============================================================
// Admin — Sections
// ============================================================

export const sectionsApi = {
  list: (siteId: string) =>
    apiGet<Section[]>(`/admin/sites/${siteId}/sections`),

  get: (id: string) =>
    apiGet<Section>(`/admin/sections/${id}`),

  create: (siteId: string, data: CreateSectionRequest) =>
    apiPost<Section>(`/admin/sites/${siteId}/sections`, data),

  update: (id: string, data: UpdateSectionRequest) =>
    apiPut<Section>(`/admin/sections/${id}`, data),

  delete: (id: string) =>
    apiDelete(`/admin/sections/${id}`),

  reorder: (siteId: string, ids: string[]) =>
    apiPut('/admin/sections/reorder', { site_id: siteId, ids }),
};

// ============================================================
// Admin — Section Items
// ============================================================

export const sectionItemsApi = {
  list: (sectionId: string) =>
    apiGet<SectionItem[]>(`/admin/sections/${sectionId}/items`),

  create: (sectionId: string, data: CreateSectionItemRequest) =>
    apiPost<SectionItem>(`/admin/sections/${sectionId}/items`, data),

  update: (id: string, data: Partial<CreateSectionItemRequest>) =>
    apiPut<SectionItem>(`/admin/items/${id}`, data),

  delete: (id: string) =>
    apiDelete(`/admin/items/${id}`),
};
