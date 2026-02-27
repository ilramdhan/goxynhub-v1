import { apiGet, apiPost, apiPut, apiDelete } from './client';
import type { User, UserRole } from '@/types/api';

export interface CreateUserRequest {
  name: string;
  email: string;
  password: string;
  role: UserRole;
}

export interface UpdateUserRequest {
  name?: string;
  email?: string;
  role?: UserRole;
  is_active?: boolean;
}

export const usersApi = {
  list: (params?: { page?: number; per_page?: number; search?: string }) =>
    apiGet<User[]>('/admin/users', params as Record<string, unknown>),

  get: (id: string) =>
    apiGet<User>(`/admin/users/${id}`),

  create: (data: CreateUserRequest) =>
    apiPost<User>('/admin/users', data),

  update: (id: string, data: UpdateUserRequest) =>
    apiPut<User>(`/admin/users/${id}`, data),

  delete: (id: string) =>
    apiDelete(`/admin/users/${id}`),

  changePassword: (id: string, data: { current_password?: string; new_password: string }) =>
    apiPut(`/admin/users/${id}/password`, data),
};
