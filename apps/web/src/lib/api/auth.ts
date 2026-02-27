import { apiPost, apiGet } from './client';
import type { LoginRequest, LoginResponse, User, ApiResponse } from '@/types/api';

export const authApi = {
  login: (data: LoginRequest) =>
    apiPost<LoginResponse>('/auth/login', data),

  refresh: () =>
    apiPost<LoginResponse>('/auth/refresh'),

  logout: () =>
    apiPost<null>('/auth/logout'),

  me: () =>
    apiGet<User>('/auth/me'),
};
