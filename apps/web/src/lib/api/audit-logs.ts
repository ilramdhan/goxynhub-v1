import { apiGet } from './client';
import type { AuditLog } from '@/types/api';

export const auditLogsApi = {
  list: (params?: {
    page?: number;
    per_page?: number;
    user_id?: string;
    resource?: string;
    resource_id?: string;
    action?: string;
  }) => apiGet<AuditLog[]>('/admin/audit-logs', params as Record<string, unknown>),
};
