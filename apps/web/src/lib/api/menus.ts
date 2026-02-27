import { apiGet, apiPost, apiPut, apiDelete } from './client';
import type { Menu, MenuItem } from '@/types/api';

export interface CreateMenuRequest {
  name: string;
  location: 'header' | 'footer' | 'sidebar';
}

export interface UpdateMenuRequest {
  name: string;
  location: 'header' | 'footer' | 'sidebar';
  is_active: boolean;
}

export interface CreateMenuItemRequest {
  parent_id?: string | null;
  label: string;
  url: string;
  target?: '_self' | '_blank';
  icon_name?: string;
  sort_order?: number;
  is_active?: boolean;
}

export const menusApi = {
  list: (siteId: string) =>
    apiGet<Menu[]>(`/admin/sites/${siteId}/menus`),

  create: (siteId: string, data: CreateMenuRequest) =>
    apiPost<Menu>(`/admin/sites/${siteId}/menus`, data),

  update: (id: string, data: UpdateMenuRequest) =>
    apiPut<Menu>(`/admin/menus/${id}`, data),

  delete: (id: string) =>
    apiDelete(`/admin/menus/${id}`),

  addItem: (menuId: string, data: CreateMenuItemRequest) =>
    apiPost<MenuItem>(`/admin/menus/${menuId}/items`, data),

  updateItem: (id: string, data: Partial<CreateMenuItemRequest>) =>
    apiPut<MenuItem>(`/admin/menu-items/${id}`, data),

  deleteItem: (id: string) =>
    apiDelete(`/admin/menu-items/${id}`),
};
