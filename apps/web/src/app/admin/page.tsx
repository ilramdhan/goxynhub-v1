'use client';

import { useQuery } from '@tanstack/react-query';
import Link from 'next/link';
import { sitesApi } from '@/lib/api/sites';
import { useAuthStore } from '@/store/auth.store';

export default function AdminDashboard() {
  const { user } = useAuthStore();

  const { data: sitesResponse } = useQuery({
    queryKey: ['admin', 'sites'],
    queryFn: () => sitesApi.list({ per_page: 5 }),
  });

  const sites = sitesResponse?.data || [];
  const totalSites = sitesResponse?.meta?.total || 0;

  return (
    <div>
      {/* Header */}
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900">
          Welcome back, {user?.name}!
        </h1>
        <p className="text-gray-500 mt-1">Here's an overview of your landing pages.</p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div className="bg-white rounded-xl p-6 shadow-sm border border-gray-200">
          <p className="text-sm font-medium text-gray-500">Total Sites</p>
          <p className="text-3xl font-bold text-gray-900 mt-1">{totalSites}</p>
        </div>
        <div className="bg-white rounded-xl p-6 shadow-sm border border-gray-200">
          <p className="text-sm font-medium text-gray-500">Your Role</p>
          <p className="text-3xl font-bold text-gray-900 mt-1 capitalize">
            {user?.role?.replace('_', ' ')}
          </p>
        </div>
        <div className="bg-white rounded-xl p-6 shadow-sm border border-gray-200">
          <p className="text-sm font-medium text-gray-500">Status</p>
          <p className="text-3xl font-bold text-green-600 mt-1">Active</p>
        </div>
      </div>

      {/* Recent Sites */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200">
        <div className="p-6 border-b border-gray-200 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">Recent Sites</h2>
          <Link
            href="/admin/sites"
            className="text-sm text-blue-600 hover:text-blue-700 font-medium"
          >
            View all →
          </Link>
        </div>

        <div className="divide-y divide-gray-100">
          {sites.length === 0 ? (
            <div className="p-8 text-center text-gray-500">
              <p className="mb-4">No sites yet.</p>
              <Link
                href="/admin/sites/new"
                className="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
              >
                Create your first site
              </Link>
            </div>
          ) : (
            sites.map((site) => (
              <div key={site.id} className="p-4 flex items-center justify-between hover:bg-gray-50">
                <div>
                  <p className="font-medium text-gray-900">{site.name}</p>
                  <p className="text-sm text-gray-500">/{site.slug}</p>
                </div>
                <div className="flex items-center gap-3">
                  <span
                    className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                      site.is_active
                        ? 'bg-green-100 text-green-700'
                        : 'bg-gray-100 text-gray-600'
                    }`}
                  >
                    {site.is_active ? 'Active' : 'Inactive'}
                  </span>
                  <Link
                    href={`/admin/sites/${site.id}`}
                    className="text-sm text-blue-600 hover:text-blue-700"
                  >
                    Edit
                  </Link>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
