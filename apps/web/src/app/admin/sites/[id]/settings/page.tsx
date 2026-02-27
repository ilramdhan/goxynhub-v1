'use client';

import { useState, useEffect } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { sitesApi } from '@/lib/api/sites';
import { getApiError } from '@/lib/api/client';

type Tab = 'seo' | 'og' | 'twitter' | 'analytics' | 'branding' | 'custom';

export default function SiteSettingsPage() {
  const { id: siteId } = useParams<{ id: string }>();
  const queryClient = useQueryClient();

  const { data: siteData } = useQuery({
    queryKey: ['admin', 'sites', siteId],
    queryFn: () => sitesApi.get(siteId),
  });

  const { data: settingsData, isLoading } = useQuery({
    queryKey: ['admin', 'sites', siteId, 'settings'],
    queryFn: () => sitesApi.getSettings(siteId),
  });

  const site = siteData?.data;
  const settings = settingsData?.data;

  const [activeTab, setActiveTab] = useState<Tab>('seo');
  const [form, setForm] = useState({
    // SEO
    meta_title: '',
    meta_description: '',
    meta_keywords: '',
    canonical_url: '',
    // OG
    og_title: '',
    og_description: '',
    og_image: '',
    og_type: 'website',
    og_site_name: '',
    og_locale: 'en_US',
    // Twitter
    twitter_card: 'summary_large_image',
    twitter_site: '',
    twitter_creator: '',
    twitter_title: '',
    twitter_description: '',
    twitter_image: '',
    // Icons
    favicon_url: '',
    apple_touch_icon: '',
    // Analytics
    google_analytics_id: '',
    google_tag_manager_id: '',
    facebook_pixel_id: '',
    // Branding
    logo_url: '',
    logo_dark_url: '',
    primary_color: '#3b82f6',
    secondary_color: '#1e40af',
    font_family: '',
    // Custom
    custom_head_html: '',
    custom_body_html: '',
  });

  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  useEffect(() => {
    if (settings) {
      setForm({
        meta_title: settings.meta_title || '',
        meta_description: settings.meta_description || '',
        meta_keywords: settings.meta_keywords || '',
        canonical_url: settings.canonical_url || '',
        og_title: settings.og_title || '',
        og_description: settings.og_description || '',
        og_image: settings.og_image || '',
        og_type: settings.og_type || 'website',
        og_site_name: settings.og_site_name || '',
        og_locale: settings.og_locale || 'en_US',
        twitter_card: settings.twitter_card || 'summary_large_image',
        twitter_site: settings.twitter_site || '',
        twitter_creator: settings.twitter_creator || '',
        twitter_title: settings.twitter_title || '',
        twitter_description: settings.twitter_description || '',
        twitter_image: settings.twitter_image || '',
        favicon_url: settings.favicon_url || '',
        apple_touch_icon: settings.apple_touch_icon || '',
        google_analytics_id: settings.google_analytics_id || '',
        google_tag_manager_id: settings.google_tag_manager_id || '',
        facebook_pixel_id: settings.facebook_pixel_id || '',
        logo_url: settings.logo_url || '',
        logo_dark_url: settings.logo_dark_url || '',
        primary_color: settings.primary_color || '#3b82f6',
        secondary_color: settings.secondary_color || '#1e40af',
        font_family: settings.font_family || '',
        custom_head_html: settings.custom_head_html || '',
        custom_body_html: settings.custom_body_html || '',
      });
    }
  }, [settings]);

  const updateMutation = useMutation({
    mutationFn: () => sitesApi.updateSettings(siteId, form),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sites', siteId, 'settings'] });
      setSuccess('Settings saved!');
      setTimeout(() => setSuccess(''), 3000);
    },
    onError: (err) => setError(getApiError(err)),
  });

  const tabs: { id: Tab; label: string; icon: string }[] = [
    { id: 'seo', label: 'SEO', icon: '🔍' },
    { id: 'og', label: 'Open Graph', icon: '📱' },
    { id: 'twitter', label: 'Twitter', icon: '🐦' },
    { id: 'analytics', label: 'Analytics', icon: '📊' },
    { id: 'branding', label: 'Branding', icon: '🎨' },
    { id: 'custom', label: 'Custom HTML', icon: '💻' },
  ];

  const inputClass = 'w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500';
  const textareaClass = `${inputClass} resize-none font-mono text-sm`;
  const labelClass = 'block text-sm font-medium text-gray-700 mb-1';

  if (isLoading) {
    return <div className="flex items-center justify-center h-64 text-gray-500">Loading...</div>;
  }

  return (
    <div className="max-w-4xl">
      {/* Header */}
      <div className="mb-8">
        <Link href={`/admin/sites/${siteId}`} className="text-sm text-gray-500 hover:text-gray-700 mb-2 inline-block">
          ← Back to {site?.name || 'Site'}
        </Link>
        <h1 className="text-3xl font-bold text-gray-900">SEO & Settings</h1>
        <p className="text-gray-500 mt-1">Configure SEO, analytics, and branding for this site</p>
      </div>

      {/* Quick Nav */}
      <div className="flex gap-2 mb-8">
        <Link
          href={`/admin/sites/${siteId}`}
          className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium"
        >
          General
        </Link>
        <Link
          href={`/admin/sites/${siteId}/sections`}
          className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium"
        >
          Sections
        </Link>
        <Link
          href={`/admin/sites/${siteId}/settings`}
          className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium"
        >
          SEO & Settings
        </Link>
      </div>

      <form onSubmit={(e) => { e.preventDefault(); setError(''); updateMutation.mutate(); }}>
        {error && (
          <div className="mb-4 p-4 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">{error}</div>
        )}
        {success && (
          <div className="mb-4 p-4 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">{success}</div>
        )}

        {/* Tabs */}
        <div className="flex gap-1 mb-6 bg-gray-100 p-1 rounded-xl overflow-x-auto">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setActiveTab(tab.id)}
              className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium whitespace-nowrap transition-colors ${
                activeTab === tab.id
                  ? 'bg-white text-gray-900 shadow-sm'
                  : 'text-gray-600 hover:text-gray-900'
              }`}
            >
              <span>{tab.icon}</span>
              {tab.label}
            </button>
          ))}
        </div>

        {/* SEO Tab */}
        {activeTab === 'seo' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Search Engine Optimization</h2>
            <div>
              <label className={labelClass}>Meta Title</label>
              <input
                type="text"
                value={form.meta_title}
                onChange={(e) => setForm((f) => ({ ...f, meta_title: e.target.value }))}
                placeholder="Page title for search engines"
                maxLength={60}
                className={inputClass}
              />
              <p className="text-xs text-gray-400 mt-1">{form.meta_title.length}/60 characters</p>
            </div>
            <div>
              <label className={labelClass}>Meta Description</label>
              <textarea
                value={form.meta_description}
                onChange={(e) => setForm((f) => ({ ...f, meta_description: e.target.value }))}
                placeholder="Brief description for search results"
                maxLength={160}
                rows={3}
                className={textareaClass}
              />
              <p className="text-xs text-gray-400 mt-1">{form.meta_description.length}/160 characters</p>
            </div>
            <div>
              <label className={labelClass}>Meta Keywords</label>
              <input
                type="text"
                value={form.meta_keywords}
                onChange={(e) => setForm((f) => ({ ...f, meta_keywords: e.target.value }))}
                placeholder="keyword1, keyword2, keyword3"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Canonical URL</label>
              <input
                type="url"
                value={form.canonical_url}
                onChange={(e) => setForm((f) => ({ ...f, canonical_url: e.target.value }))}
                placeholder="https://yourdomain.com/page"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Favicon URL</label>
              <input
                type="url"
                value={form.favicon_url}
                onChange={(e) => setForm((f) => ({ ...f, favicon_url: e.target.value }))}
                placeholder="https://..."
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Apple Touch Icon URL</label>
              <input
                type="url"
                value={form.apple_touch_icon}
                onChange={(e) => setForm((f) => ({ ...f, apple_touch_icon: e.target.value }))}
                placeholder="https://..."
                className={inputClass}
              />
            </div>
          </div>
        )}

        {/* Open Graph Tab */}
        {activeTab === 'og' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Open Graph (Facebook, LinkedIn)</h2>
            <div>
              <label className={labelClass}>OG Title</label>
              <input
                type="text"
                value={form.og_title}
                onChange={(e) => setForm((f) => ({ ...f, og_title: e.target.value }))}
                placeholder="Defaults to meta title"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>OG Description</label>
              <textarea
                value={form.og_description}
                onChange={(e) => setForm((f) => ({ ...f, og_description: e.target.value }))}
                placeholder="Defaults to meta description"
                rows={3}
                className={textareaClass}
              />
            </div>
            <div>
              <label className={labelClass}>OG Image URL</label>
              <input
                type="url"
                value={form.og_image}
                onChange={(e) => setForm((f) => ({ ...f, og_image: e.target.value }))}
                placeholder="https://... (1200x630px recommended)"
                className={inputClass}
              />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>OG Type</label>
                <select
                  value={form.og_type}
                  onChange={(e) => setForm((f) => ({ ...f, og_type: e.target.value }))}
                  className={inputClass}
                >
                  <option value="website">website</option>
                  <option value="article">article</option>
                  <option value="product">product</option>
                </select>
              </div>
              <div>
                <label className={labelClass}>OG Locale</label>
                <input
                  type="text"
                  value={form.og_locale}
                  onChange={(e) => setForm((f) => ({ ...f, og_locale: e.target.value }))}
                  placeholder="en_US"
                  className={inputClass}
                />
              </div>
            </div>
            <div>
              <label className={labelClass}>OG Site Name</label>
              <input
                type="text"
                value={form.og_site_name}
                onChange={(e) => setForm((f) => ({ ...f, og_site_name: e.target.value }))}
                className={inputClass}
              />
            </div>
          </div>
        )}

        {/* Twitter Tab */}
        {activeTab === 'twitter' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Twitter Card</h2>
            <div>
              <label className={labelClass}>Card Type</label>
              <select
                value={form.twitter_card}
                onChange={(e) => setForm((f) => ({ ...f, twitter_card: e.target.value }))}
                className={inputClass}
              >
                <option value="summary">Summary</option>
                <option value="summary_large_image">Summary Large Image</option>
                <option value="app">App</option>
                <option value="player">Player</option>
              </select>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Twitter Site (@handle)</label>
                <input
                  type="text"
                  value={form.twitter_site}
                  onChange={(e) => setForm((f) => ({ ...f, twitter_site: e.target.value }))}
                  placeholder="@yoursite"
                  className={inputClass}
                />
              </div>
              <div>
                <label className={labelClass}>Twitter Creator (@handle)</label>
                <input
                  type="text"
                  value={form.twitter_creator}
                  onChange={(e) => setForm((f) => ({ ...f, twitter_creator: e.target.value }))}
                  placeholder="@author"
                  className={inputClass}
                />
              </div>
            </div>
            <div>
              <label className={labelClass}>Twitter Title</label>
              <input
                type="text"
                value={form.twitter_title}
                onChange={(e) => setForm((f) => ({ ...f, twitter_title: e.target.value }))}
                placeholder="Defaults to OG title"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Twitter Description</label>
              <textarea
                value={form.twitter_description}
                onChange={(e) => setForm((f) => ({ ...f, twitter_description: e.target.value }))}
                placeholder="Defaults to OG description"
                rows={3}
                className={textareaClass}
              />
            </div>
            <div>
              <label className={labelClass}>Twitter Image URL</label>
              <input
                type="url"
                value={form.twitter_image}
                onChange={(e) => setForm((f) => ({ ...f, twitter_image: e.target.value }))}
                placeholder="https://..."
                className={inputClass}
              />
            </div>
          </div>
        )}

        {/* Analytics Tab */}
        {activeTab === 'analytics' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Analytics & Tracking</h2>
            <div>
              <label className={labelClass}>Google Analytics ID</label>
              <input
                type="text"
                value={form.google_analytics_id}
                onChange={(e) => setForm((f) => ({ ...f, google_analytics_id: e.target.value }))}
                placeholder="G-XXXXXXXXXX or UA-XXXXXXXX-X"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Google Tag Manager ID</label>
              <input
                type="text"
                value={form.google_tag_manager_id}
                onChange={(e) => setForm((f) => ({ ...f, google_tag_manager_id: e.target.value }))}
                placeholder="GTM-XXXXXXX"
                className={inputClass}
              />
            </div>
            <div>
              <label className={labelClass}>Facebook Pixel ID</label>
              <input
                type="text"
                value={form.facebook_pixel_id}
                onChange={(e) => setForm((f) => ({ ...f, facebook_pixel_id: e.target.value }))}
                placeholder="XXXXXXXXXXXXXXXX"
                className={inputClass}
              />
            </div>
          </div>
        )}

        {/* Branding Tab */}
        {activeTab === 'branding' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Branding</h2>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Logo URL (Light)</label>
                <input
                  type="url"
                  value={form.logo_url}
                  onChange={(e) => setForm((f) => ({ ...f, logo_url: e.target.value }))}
                  placeholder="https://..."
                  className={inputClass}
                />
              </div>
              <div>
                <label className={labelClass}>Logo URL (Dark)</label>
                <input
                  type="url"
                  value={form.logo_dark_url}
                  onChange={(e) => setForm((f) => ({ ...f, logo_dark_url: e.target.value }))}
                  placeholder="https://..."
                  className={inputClass}
                />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className={labelClass}>Primary Color</label>
                <div className="flex gap-2">
                  <input
                    type="color"
                    value={form.primary_color || '#3b82f6'}
                    onChange={(e) => setForm((f) => ({ ...f, primary_color: e.target.value }))}
                    className="h-10 w-12 rounded border border-gray-300 cursor-pointer"
                  />
                  <input
                    type="text"
                    value={form.primary_color}
                    onChange={(e) => setForm((f) => ({ ...f, primary_color: e.target.value }))}
                    placeholder="#3b82f6"
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>
              <div>
                <label className={labelClass}>Secondary Color</label>
                <div className="flex gap-2">
                  <input
                    type="color"
                    value={form.secondary_color || '#1e40af'}
                    onChange={(e) => setForm((f) => ({ ...f, secondary_color: e.target.value }))}
                    className="h-10 w-12 rounded border border-gray-300 cursor-pointer"
                  />
                  <input
                    type="text"
                    value={form.secondary_color}
                    onChange={(e) => setForm((f) => ({ ...f, secondary_color: e.target.value }))}
                    placeholder="#1e40af"
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>
            </div>
            <div>
              <label className={labelClass}>Font Family</label>
              <input
                type="text"
                value={form.font_family}
                onChange={(e) => setForm((f) => ({ ...f, font_family: e.target.value }))}
                placeholder="Inter, sans-serif"
                className={inputClass}
              />
              <p className="text-xs text-gray-400 mt-1">CSS font-family value</p>
            </div>
          </div>
        )}

        {/* Custom HTML Tab */}
        {activeTab === 'custom' && (
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5">
            <h2 className="text-lg font-semibold text-gray-900">Custom HTML Injection</h2>
            <div className="p-3 bg-yellow-50 border border-yellow-200 rounded-lg text-yellow-800 text-sm">
              ⚠️ Custom HTML is injected directly into the page. Use with caution.
            </div>
            <div>
              <label className={labelClass}>
                Custom &lt;head&gt; HTML
                <span className="text-xs text-gray-400 ml-2">Injected in &lt;head&gt; tag</span>
              </label>
              <textarea
                value={form.custom_head_html}
                onChange={(e) => setForm((f) => ({ ...f, custom_head_html: e.target.value }))}
                rows={8}
                placeholder="<!-- Custom scripts, styles, meta tags -->"
                className={textareaClass}
              />
            </div>
            <div>
              <label className={labelClass}>
                Custom &lt;body&gt; HTML
                <span className="text-xs text-gray-400 ml-2">Injected at start of &lt;body&gt;</span>
              </label>
              <textarea
                value={form.custom_body_html}
                onChange={(e) => setForm((f) => ({ ...f, custom_body_html: e.target.value }))}
                rows={8}
                placeholder="<!-- Custom HTML, chat widgets, etc. -->"
                className={textareaClass}
              />
            </div>
          </div>
        )}

        <div className="mt-6 flex justify-end">
          <button
            type="submit"
            disabled={updateMutation.isPending}
            className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium disabled:opacity-50"
          >
            {updateMutation.isPending ? 'Saving...' : 'Save Settings'}
          </button>
        </div>
      </form>
    </div>
  );
}
