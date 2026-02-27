'use client';

import { useState, useEffect } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { sectionsApi, sectionItemsApi } from '@/lib/api/sites';
import { getApiError } from '@/lib/api/client';
import type { SectionItem, CreateSectionItemRequest } from '@/types/api';

const EMPTY_ITEM: CreateSectionItemRequest = {
  title: '',
  subtitle: '',
  description: '',
  image_url: '',
  icon_name: '',
  link_url: '',
  link_text: '',
  badge_text: '',
  author_name: '',
  author_title: '',
  author_image: '',
  rating: 0,
  price: '',
  price_period: '',
  is_highlighted: false,
  is_visible: true,
  sort_order: 0,
};

export default function SectionEditorPage() {
  const { id: siteId, sectionId } = useParams<{ id: string; sectionId: string }>();
  const queryClient = useQueryClient();

  const { data: sectionData, isLoading } = useQuery({
    queryKey: ['admin', 'sections', sectionId],
    queryFn: () => sectionsApi.get(sectionId),
  });

  const { data: itemsData } = useQuery({
    queryKey: ['admin', 'section-items', sectionId],
    queryFn: () => sectionItemsApi.list(sectionId),
  });

  const section = sectionData?.data;
  const items = itemsData?.data || [];

  const [form, setForm] = useState({
    title: '',
    subtitle: '',
    content: '',
    image_url: '',
    video_url: '',
    background_color: '',
    background_image: '',
    text_color: '',
    is_visible: true,
    settings: {} as Record<string, unknown>,
  });

  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');
  const [showItemModal, setShowItemModal] = useState(false);
  const [editingItem, setEditingItem] = useState<SectionItem | null>(null);
  const [itemForm, setItemForm] = useState<CreateSectionItemRequest>(EMPTY_ITEM);
  const [settingsJson, setSettingsJson] = useState('{}');
  const [settingsError, setSettingsError] = useState('');

  useEffect(() => {
    if (section) {
      setForm({
        title: section.title || '',
        subtitle: section.subtitle || '',
        content: section.content || '',
        image_url: section.image_url || '',
        video_url: section.video_url || '',
        background_color: section.background_color || '',
        background_image: section.background_image || '',
        text_color: section.text_color || '',
        is_visible: section.is_visible,
        settings: section.settings || {},
      });
      setSettingsJson(JSON.stringify(section.settings || {}, null, 2));
    }
  }, [section]);

  const updateMutation = useMutation({
    mutationFn: () => {
      let parsedSettings = form.settings;
      try {
        parsedSettings = JSON.parse(settingsJson);
        setSettingsError('');
      } catch {
        setSettingsError('Invalid JSON in settings');
        throw new Error('Invalid JSON');
      }
      return sectionsApi.update(sectionId, { ...form, settings: parsedSettings });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', sectionId] });
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', siteId] });
      setSuccess('Section saved!');
      setTimeout(() => setSuccess(''), 3000);
    },
    onError: (err) => {
      if (err.message !== 'Invalid JSON') setError(getApiError(err));
    },
  });

  const createItemMutation = useMutation({
    mutationFn: () => sectionItemsApi.create(sectionId, { ...itemForm, sort_order: items.length }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'section-items', sectionId] });
      setShowItemModal(false);
      setItemForm(EMPTY_ITEM);
      setEditingItem(null);
    },
    onError: (err) => alert(getApiError(err)),
  });

  const updateItemMutation = useMutation({
    mutationFn: () => sectionItemsApi.update(editingItem!.id, itemForm),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'section-items', sectionId] });
      setShowItemModal(false);
      setItemForm(EMPTY_ITEM);
      setEditingItem(null);
    },
    onError: (err) => alert(getApiError(err)),
  });

  const deleteItemMutation = useMutation({
    mutationFn: (id: string) => sectionItemsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'section-items', sectionId] });
    },
    onError: (err) => alert(getApiError(err)),
  });

  const openEditItem = (item: SectionItem) => {
    setEditingItem(item);
    setItemForm({
      title: item.title,
      subtitle: item.subtitle,
      description: item.description,
      image_url: item.image_url,
      icon_name: item.icon_name,
      link_url: item.link_url,
      link_text: item.link_text,
      badge_text: item.badge_text,
      author_name: item.author_name,
      author_title: item.author_title,
      author_image: item.author_image,
      rating: item.rating,
      price: item.price,
      price_period: item.price_period,
      is_highlighted: item.is_highlighted,
      is_visible: item.is_visible,
      sort_order: item.sort_order,
    });
    setShowItemModal(true);
  };

  // Determine which item fields are relevant for this section type
  const sectionType = section?.type || '';
  const showAuthorFields = ['testimonials'].includes(sectionType);
  const showPriceFields = ['pricing'].includes(sectionType);
  const showRatingField = ['testimonials'].includes(sectionType);
  const showIconField = ['features', 'stats', 'team'].includes(sectionType);

  if (isLoading) {
    return <div className="flex items-center justify-center h-64 text-gray-500">Loading...</div>;
  }

  if (!section) {
    return (
      <div className="text-center py-16">
        <p className="text-gray-500">Section not found.</p>
        <Link href={`/admin/sites/${siteId}/sections`} className="text-blue-600 hover:underline mt-2 inline-block">
          Back to Sections
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-4xl">
      {/* Header */}
      <div className="mb-8">
        <Link
          href={`/admin/sites/${siteId}/sections`}
          className="text-sm text-gray-500 hover:text-gray-700 mb-2 inline-block"
        >
          ← Back to Sections
        </Link>
        <div className="flex items-center gap-3">
          <h1 className="text-3xl font-bold text-gray-900">
            Edit Section: {section.title || section.type}
          </h1>
          <span className="px-2 py-1 bg-gray-100 text-gray-600 rounded text-sm capitalize">
            {section.type}
          </span>
        </div>
      </div>

      {/* Section Form */}
      <form
        onSubmit={(e) => { e.preventDefault(); setError(''); updateMutation.mutate(); }}
        className="bg-white rounded-xl shadow-sm border border-gray-200 p-6 space-y-5 mb-8"
      >
        <h2 className="text-lg font-semibold text-gray-900 border-b border-gray-100 pb-3">Section Content</h2>

        {error && (
          <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">{error}</div>
        )}
        {success && (
          <div className="p-4 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">{success}</div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Title</label>
            <input
              type="text"
              value={form.title}
              onChange={(e) => setForm((f) => ({ ...f, title: e.target.value }))}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Subtitle</label>
            <input
              type="text"
              value={form.subtitle}
              onChange={(e) => setForm((f) => ({ ...f, subtitle: e.target.value }))}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Content / Body Text</label>
          <textarea
            value={form.content}
            onChange={(e) => setForm((f) => ({ ...f, content: e.target.value }))}
            rows={4}
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
          />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Image URL</label>
            <input
              type="url"
              value={form.image_url}
              onChange={(e) => setForm((f) => ({ ...f, image_url: e.target.value }))}
              placeholder="https://..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Video URL</label>
            <input
              type="url"
              value={form.video_url}
              onChange={(e) => setForm((f) => ({ ...f, video_url: e.target.value }))}
              placeholder="https://..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-5">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Background Color</label>
            <div className="flex gap-2">
              <input
                type="color"
                value={form.background_color || '#ffffff'}
                onChange={(e) => setForm((f) => ({ ...f, background_color: e.target.value }))}
                className="h-10 w-12 rounded border border-gray-300 cursor-pointer"
              />
              <input
                type="text"
                value={form.background_color}
                onChange={(e) => setForm((f) => ({ ...f, background_color: e.target.value }))}
                placeholder="#ffffff"
                className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 text-sm"
              />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Text Color</label>
            <div className="flex gap-2">
              <input
                type="color"
                value={form.text_color || '#000000'}
                onChange={(e) => setForm((f) => ({ ...f, text_color: e.target.value }))}
                className="h-10 w-12 rounded border border-gray-300 cursor-pointer"
              />
              <input
                type="text"
                value={form.text_color}
                onChange={(e) => setForm((f) => ({ ...f, text_color: e.target.value }))}
                placeholder="#000000"
                className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 text-sm"
              />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Background Image URL</label>
            <input
              type="url"
              value={form.background_image}
              onChange={(e) => setForm((f) => ({ ...f, background_image: e.target.value }))}
              placeholder="https://..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
        </div>

        {/* Type-specific settings (JSON) */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Advanced Settings (JSON)
            <span className="text-xs text-gray-400 ml-2">Type-specific configuration</span>
          </label>
          <textarea
            value={settingsJson}
            onChange={(e) => setSettingsJson(e.target.value)}
            rows={6}
            className={`w-full px-4 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none font-mono text-sm ${
              settingsError ? 'border-red-300' : 'border-gray-300'
            }`}
          />
          {settingsError && <p className="text-red-500 text-xs mt-1">{settingsError}</p>}
          {sectionType === 'hero' && (
            <p className="text-xs text-gray-400 mt-1">
              Hero supports: cta_primary_text, cta_primary_url, cta_secondary_text, cta_secondary_url, align (left/center/right)
            </p>
          )}
        </div>

        <div className="flex items-center gap-3">
          <label className="relative inline-flex items-center cursor-pointer">
            <input
              type="checkbox"
              checked={form.is_visible}
              onChange={(e) => setForm((f) => ({ ...f, is_visible: e.target.checked }))}
              className="sr-only peer"
            />
            <div className="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
          </label>
          <span className="text-sm font-medium text-gray-700">
            {form.is_visible ? 'Visible on page' : 'Hidden from page'}
          </span>
        </div>

        <div className="flex justify-end pt-2 border-t border-gray-100">
          <button
            type="submit"
            disabled={updateMutation.isPending}
            className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium disabled:opacity-50"
          >
            {updateMutation.isPending ? 'Saving...' : 'Save Section'}
          </button>
        </div>
      </form>

      {/* Section Items */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <div className="p-6 border-b border-gray-200 flex items-center justify-between">
          <div>
            <h2 className="text-lg font-semibold text-gray-900">Section Items</h2>
            <p className="text-sm text-gray-500 mt-0.5">
              {sectionType === 'features' && 'Feature cards'}
              {sectionType === 'testimonials' && 'Customer testimonials'}
              {sectionType === 'pricing' && 'Pricing plans'}
              {sectionType === 'faq' && 'FAQ items'}
              {sectionType === 'stats' && 'Stat numbers'}
              {sectionType === 'team' && 'Team members'}
              {!['features', 'testimonials', 'pricing', 'faq', 'stats', 'team'].includes(sectionType) &&
                'Items for this section'}
            </p>
          </div>
          <button
            onClick={() => { setEditingItem(null); setItemForm(EMPTY_ITEM); setShowItemModal(true); }}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors text-sm font-medium"
          >
            + Add Item
          </button>
        </div>

        {items.length === 0 ? (
          <div className="p-8 text-center text-gray-500">
            No items yet. Add items to populate this section.
          </div>
        ) : (
          <div className="divide-y divide-gray-100">
            {items.map((item) => (
              <div key={item.id} className="flex items-center gap-4 px-6 py-4 hover:bg-gray-50">
                {item.image_url && (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={item.image_url} alt={item.title} className="w-12 h-12 rounded-lg object-cover" />
                )}
                {!item.image_url && item.icon_name && (
                  <div className="w-12 h-12 rounded-lg bg-blue-100 flex items-center justify-center text-xl">
                    {item.icon_name}
                  </div>
                )}
                {!item.image_url && !item.icon_name && (
                  <div className="w-12 h-12 rounded-lg bg-gray-100 flex items-center justify-center text-gray-400">
                    📄
                  </div>
                )}
                <div className="flex-1 min-w-0">
                  <p className="font-medium text-gray-900 truncate">{item.title || '(Untitled)'}</p>
                  {item.subtitle && <p className="text-sm text-gray-500 truncate">{item.subtitle}</p>}
                  {item.description && (
                    <p className="text-xs text-gray-400 truncate">{item.description}</p>
                  )}
                </div>
                <div className="flex items-center gap-2">
                  <span
                    className={`px-2 py-0.5 rounded-full text-xs font-medium ${
                      item.is_visible ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'
                    }`}
                  >
                    {item.is_visible ? 'Visible' : 'Hidden'}
                  </span>
                  {item.is_highlighted && (
                    <span className="px-2 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-700">
                      Featured
                    </span>
                  )}
                  <button
                    onClick={() => openEditItem(item)}
                    className="text-sm text-blue-600 hover:text-blue-700 font-medium"
                  >
                    Edit
                  </button>
                  <button
                    onClick={() => {
                      if (confirm('Delete this item?')) deleteItemMutation.mutate(item.id);
                    }}
                    className="text-sm text-red-600 hover:text-red-700 font-medium"
                  >
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Item Modal */}
      {showItemModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-2xl max-h-[90vh] overflow-hidden flex flex-col">
            <div className="p-6 border-b border-gray-200">
              <h2 className="text-xl font-bold text-gray-900">
                {editingItem ? 'Edit Item' : 'Add Item'}
              </h2>
            </div>

            <div className="flex-1 overflow-y-auto p-6 space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Title</label>
                  <input
                    type="text"
                    value={itemForm.title || ''}
                    onChange={(e) => setItemForm((f) => ({ ...f, title: e.target.value }))}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Subtitle</label>
                  <input
                    type="text"
                    value={itemForm.subtitle || ''}
                    onChange={(e) => setItemForm((f) => ({ ...f, subtitle: e.target.value }))}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Description</label>
                <textarea
                  value={itemForm.description || ''}
                  onChange={(e) => setItemForm((f) => ({ ...f, description: e.target.value }))}
                  rows={3}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none"
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Image URL</label>
                  <input
                    type="url"
                    value={itemForm.image_url || ''}
                    onChange={(e) => setItemForm((f) => ({ ...f, image_url: e.target.value }))}
                    placeholder="https://..."
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                {showIconField && (
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">Icon (emoji or name)</label>
                    <input
                      type="text"
                      value={itemForm.icon_name || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, icon_name: e.target.value }))}
                      placeholder="🚀 or icon-name"
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                )}
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Link URL</label>
                  <input
                    type="url"
                    value={itemForm.link_url || ''}
                    onChange={(e) => setItemForm((f) => ({ ...f, link_url: e.target.value }))}
                    placeholder="https://..."
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Link Text</label>
                  <input
                    type="text"
                    value={itemForm.link_text || ''}
                    onChange={(e) => setItemForm((f) => ({ ...f, link_text: e.target.value }))}
                    placeholder="Learn more"
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Badge Text</label>
                <input
                  type="text"
                  value={itemForm.badge_text || ''}
                  onChange={(e) => setItemForm((f) => ({ ...f, badge_text: e.target.value }))}
                  placeholder="Popular, New, etc."
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>

              {showAuthorFields && (
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">Author Name</label>
                    <input
                      type="text"
                      value={itemForm.author_name || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, author_name: e.target.value }))}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">Author Title</label>
                    <input
                      type="text"
                      value={itemForm.author_title || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, author_title: e.target.value }))}
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                  <div className="col-span-2">
                    <label className="block text-sm font-medium text-gray-700 mb-1">Author Image URL</label>
                    <input
                      type="url"
                      value={itemForm.author_image || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, author_image: e.target.value }))}
                      placeholder="https://..."
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                </div>
              )}

              {showRatingField && (
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Rating (0-5)</label>
                  <input
                    type="number"
                    min={0}
                    max={5}
                    value={itemForm.rating || 0}
                    onChange={(e) => setItemForm((f) => ({ ...f, rating: parseInt(e.target.value) }))}
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              )}

              {showPriceFields && (
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">Price</label>
                    <input
                      type="text"
                      value={itemForm.price || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, price: e.target.value }))}
                      placeholder="$99"
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700 mb-1">Price Period</label>
                    <input
                      type="text"
                      value={itemForm.price_period || ''}
                      onChange={(e) => setItemForm((f) => ({ ...f, price_period: e.target.value }))}
                      placeholder="/month"
                      className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                    />
                  </div>
                </div>
              )}

              <div className="flex items-center gap-6">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={itemForm.is_visible ?? true}
                    onChange={(e) => setItemForm((f) => ({ ...f, is_visible: e.target.checked }))}
                    className="w-4 h-4 text-blue-600 rounded"
                  />
                  <span className="text-sm font-medium text-gray-700">Visible</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={itemForm.is_highlighted ?? false}
                    onChange={(e) => setItemForm((f) => ({ ...f, is_highlighted: e.target.checked }))}
                    className="w-4 h-4 text-blue-600 rounded"
                  />
                  <span className="text-sm font-medium text-gray-700">Featured / Highlighted</span>
                </label>
              </div>
            </div>

            <div className="p-6 border-t border-gray-200 flex items-center justify-end gap-3">
              <button
                onClick={() => { setShowItemModal(false); setEditingItem(null); setItemForm(EMPTY_ITEM); }}
                className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 font-medium"
              >
                Cancel
              </button>
              <button
                onClick={() => editingItem ? updateItemMutation.mutate() : createItemMutation.mutate()}
                disabled={createItemMutation.isPending || updateItemMutation.isPending}
                className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium disabled:opacity-50"
              >
                {createItemMutation.isPending || updateItemMutation.isPending
                  ? 'Saving...'
                  : editingItem
                  ? 'Save Changes'
                  : 'Add Item'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
