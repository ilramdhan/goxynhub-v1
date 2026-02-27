import { apiGet, apiDelete, apiClient } from './client';
import type { Media } from '@/types/api';

export const mediaApi = {
  list: (params?: { page?: number; per_page?: number }) =>
    apiGet<Media[]>('/admin/media', params as Record<string, unknown>),

  get: (id: string) =>
    apiGet<Media>(`/admin/media/${id}`),

  upload: async (file: File): Promise<Media> => {
    const formData = new FormData();
    formData.append('file', file);

    const response = await apiClient.post('/admin/media/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return response.data.data as Media;
  },

  updateAltText: (id: string, altText: string) =>
    apiClient.put(`/admin/media/${id}`, { alt_text: altText }).then((r) => r.data),

  delete: (id: string) =>
    apiDelete(`/admin/media/${id}`),
};
