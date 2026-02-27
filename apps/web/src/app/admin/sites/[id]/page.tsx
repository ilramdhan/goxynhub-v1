'use client';

import { useState, useEffect } from 'react';
import { useParams, useRouter } from 'next/navigation';
import Link from 'next/link';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { sitesApi } from '@/lib/api/sites';
import { getApiError } from '@/lib/api/client';

export default function SiteEditorPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const queryClient = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'sites', id],
    queryFn: () => sitesApi.get(id),
  });

  const site = data?.data;

  const [form, setForm] = useState({
    name: '',
    slug: '',
    description: '',
    is_active: true,
  });
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    if (site) {
      setForm({
        name: site.name,
        slug: site.slug,
        description: site.description || '',
        is_active: site.is_active,
      });
    }
  }, [site]);

  const updateMutation = useMutation({
    mutationFn: () => sitesApi.update(id, form),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sites', id] });
      queryClient.invalidateQueries({ queryKey: ['admin', 'sites'] });
      setSuccess('Site updated successfully!');
      setTimeout(() => setSuccess(''), 3000);
    },
    onError: (err) => {
      setError(getApiError(err));
    },
  });

  const deleteMutation = useMutation({
    mutationFn: () => sitesApi.delete(id),
    onSuccess: () => {
      router.push('/admin/sites');
    },
    onError: (err) => {
      setError(getApiError(err));
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    updateMutation.mutate();
  };

  const handleDelete = () => {
    if (!confirm(`Are you sure you want to delete "${site?.name}"? This cannot be undone.`)) return;
    deleteMutation.mutate();
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="text-gray-500">Loading...</div>
      </div>
    );
  }

  if (!site) {
    return (
      <div className="text-center py-16">
        <p className="text-gray-500">Site not found.</p>
        <Link href="/admin/sites" className="text-blue-600 hover:underline mt-2 inline-block">
          Back to Sites
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-4xl">
      {/* Header */}
      <div className="mb-8">
        <Link href="/admin/sites" className="text-sm text-gray-500 hover:text-gray-700 mb-2 inline-block">
          ← Back to Sites
        </Link>
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">{site.name}</h1>
            <p className="text-gray-500 mt-1">/{site.slug}</p>
          </div>
          <div className="flex items-center gap-2">
            <a
              href={`/${site.slug}`}
              target="_blank"
              rel="noopener noreferrer"
              className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 transition-colors text-sm font-medium"
            >
              Preview ↗
            </a>
          </div>
        </div>
      </div>

      {/* Quick Nav */}
      <div className="flex gap-2 mb-8 flex-wrap">
        <Link href={`/admin/sites/${id}`} className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium">General</Link>
        <Link href={`/admin/sites/${id}/sections`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">Sections</Link>
        <Link href={`/admin/sites/${id}/menus`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">Menus</Link>
        <Link href={`/admin/sites/${id}/settings`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">SEO & Settings</Link>
      </div>

      <form onSubmit={handleSubmit} className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-6">
        {error && (
          <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
            {error}
          </div>
        )}
        {success && (
          <div className="p-4 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">
            {success}
          </div>
        )}

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Site Name <span className="text-red-500">*</span>
          </label>
          <input
            type="text"
            value={form.name}
            onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
            required
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            URL Slug <span className="text-red-500">*</span>
          </label>
          <input
            type="text"
            value={form.slug}
            onChange={(e) => setForm((f) => ({ ...f, slug: e.target.value }))}
            required
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
          />
          <p className="text-xs text-gray-400 mt-1">Changing the slug will break existing links</p>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Description</label>
          <textarea
            value={form.description}
            onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            rows={3}
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
          />
        </div>

        <div className="flex items-center gap-3">
          <label className="relative inline-flex items-center cursor-pointer">
            <input
              type="checkbox"
              checked={form.is_active}
              onChange={(e) => setForm((f) => ({ ...f, is_active: e.target.checked }))}
              className="sr-only peer"
            />
            <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
          </label>
          <span className="text-sm font-medium text-gray-700">
            {form.is_active ? 'Published (visible to public)' : 'Draft (hidden from public)'}
          </span>
        </div>

        <div className="flex items-center justify-between pt-2 border-t border-gray-100">
          <button
            type="button"
            onClick={handleDelete}
            disabled={deleteMutation.isPending}
            className="px-4 py-2 text-red-600 hover:text-red-700 hover:bg-red-50 rounded-lg transition-colors text-sm font-medium"
          >
            Delete Site
          </button>
          <button
            type="submit"
            disabled={updateMutation.isPending}
            className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium disabled:opacity-50"
          >
            {updateMutation.isPending ? 'Saving...' : 'Save Changes'}
          </button>
        </div>
      </form>

      {/* Info */}
      <div className="mt-6 bg-gray-50 rounded-xl border border-gray-200 p-4 text-sm text-gray-500">
        <p>Created: {new Date(site.created_at).toLocaleString()}</p>
        <p>Last updated: {new Date(site.updated_at).toLocaleString()}</p>
      </div>
    </div>
  );
}
