'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { sitesApi, sectionsApi } from '@/lib/api/sites';
import { getApiError } from '@/lib/api/client';
import type { SectionType } from '@/types/api';

const SECTION_TYPES: { value: SectionType; label: string; icon: string; description: string }[] = [
  { value: 'hero', label: 'Hero', icon: '🦸', description: 'Full-screen hero with headline and CTA' },
  { value: 'features', label: 'Features', icon: '✨', description: 'Feature cards grid' },
  { value: 'about', label: 'About', icon: 'ℹ️', description: 'About section with image' },
  { value: 'testimonials', label: 'Testimonials', icon: '💬', description: 'Customer testimonials' },
  { value: 'pricing', label: 'Pricing', icon: '💰', description: 'Pricing plans' },
  { value: 'faq', label: 'FAQ', icon: '❓', description: 'Frequently asked questions' },
  { value: 'cta', label: 'CTA', icon: '📣', description: 'Call to action banner' },
  { value: 'stats', label: 'Stats', icon: '📊', description: 'Key metrics and numbers' },
  { value: 'contact', label: 'Contact', icon: '📧', description: 'Contact form or info' },
  { value: 'gallery', label: 'Gallery', icon: '🖼️', description: 'Image gallery' },
  { value: 'team', label: 'Team', icon: '👥', description: 'Team members' },
  { value: 'custom', label: 'Custom', icon: '🔧', description: 'Custom HTML section' },
];

export default function SectionsManagerPage() {
  const { id: siteId } = useParams<{ id: string }>();
  const queryClient = useQueryClient();
  const [showAddModal, setShowAddModal] = useState(false);
  const [selectedType, setSelectedType] = useState<SectionType>('hero');
  const [newSectionTitle, setNewSectionTitle] = useState('');
  const [error, setError] = useState('');
  const [dragIndex, setDragIndex] = useState<number | null>(null);
  const [dragOverIndex, setDragOverIndex] = useState<number | null>(null);

  const { data: siteData } = useQuery({
    queryKey: ['admin', 'sites', siteId],
    queryFn: () => sitesApi.get(siteId),
  });

  const { data: sectionsData, isLoading } = useQuery({
    queryKey: ['admin', 'sections', siteId],
    queryFn: () => sectionsApi.list(siteId),
  });

  const site = siteData?.data;
  const sections = sectionsData?.data || [];

  const createMutation = useMutation({
    mutationFn: () =>
      sectionsApi.create(siteId, {
        type: selectedType,
        title: newSectionTitle || SECTION_TYPES.find((t) => t.value === selectedType)?.label || '',
        is_visible: true,
        sort_order: sections.length,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', siteId] });
      setShowAddModal(false);
      setNewSectionTitle('');
      setSelectedType('hero');
    },
    onError: (err) => setError(getApiError(err)),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => sectionsApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', siteId] });
    },
    onError: (err) => alert(getApiError(err)),
  });

  const toggleVisibilityMutation = useMutation({
    mutationFn: ({ id, isVisible }: { id: string; isVisible: boolean }) =>
      sectionsApi.update(id, { is_visible: isVisible }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', siteId] });
    },
  });

  const reorderMutation = useMutation({
    mutationFn: (ids: string[]) => sectionsApi.reorder(siteId, ids),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'sections', siteId] });
    },
  });

  // Drag and drop handlers
  const handleDragStart = (index: number) => setDragIndex(index);
  const handleDragOver = (e: React.DragEvent, index: number) => {
    e.preventDefault();
    setDragOverIndex(index);
  };
  const handleDrop = (e: React.DragEvent, dropIndex: number) => {
    e.preventDefault();
    if (dragIndex === null || dragIndex === dropIndex) {
      setDragIndex(null);
      setDragOverIndex(null);
      return;
    }
    const newOrder = [...sections];
    const [moved] = newOrder.splice(dragIndex, 1);
    newOrder.splice(dropIndex, 0, moved);
    reorderMutation.mutate(newOrder.map((s) => s.id));
    setDragIndex(null);
    setDragOverIndex(null);
  };

  return (
    <div className="max-w-4xl">
      {/* Header */}
      <div className="mb-8">
        <Link href={`/admin/sites/${siteId}`} className="text-sm text-gray-500 hover:text-gray-700 mb-2 inline-block">
          ← Back to {site?.name || 'Site'}
        </Link>
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Sections</h1>
            <p className="text-gray-500 mt-1">Manage and reorder your landing page sections</p>
          </div>
          <button
            onClick={() => setShowAddModal(true)}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
          >
            + Add Section
          </button>
        </div>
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
          className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium"
        >
          Sections
        </Link>
        <Link
          href={`/admin/sites/${siteId}/settings`}
          className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium"
        >
          SEO & Settings
        </Link>
      </div>

      {/* Sections List */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        {isLoading ? (
          <div className="p-8 text-center text-gray-500">Loading sections...</div>
        ) : sections.length === 0 ? (
          <div className="p-12 text-center">
            <p className="text-gray-500 mb-4">No sections yet. Add your first section to get started.</p>
            <button
              onClick={() => setShowAddModal(true)}
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
            >
              + Add Section
            </button>
          </div>
        ) : (
          <div>
            <div className="px-6 py-3 bg-gray-50 border-b border-gray-200 text-xs font-medium text-gray-500 uppercase tracking-wider">
              Drag to reorder • {sections.length} section{sections.length !== 1 ? 's' : ''}
            </div>
            {sections.map((section, index) => {
              const typeInfo = SECTION_TYPES.find((t) => t.value === section.type);
              return (
                <div
                  key={section.id}
                  draggable
                  onDragStart={() => handleDragStart(index)}
                  onDragOver={(e) => handleDragOver(e, index)}
                  onDrop={(e) => handleDrop(e, index)}
                  onDragEnd={() => { setDragIndex(null); setDragOverIndex(null); }}
                  className={`flex items-center gap-4 px-6 py-4 border-b border-gray-100 last:border-0 cursor-grab active:cursor-grabbing transition-colors ${
                    dragOverIndex === index ? 'bg-blue-50' : 'hover:bg-gray-50'
                  } ${dragIndex === index ? 'opacity-50' : ''}`}
                >
                  {/* Drag handle */}
                  <div className="text-gray-300 hover:text-gray-500 select-none">⠿</div>

                  {/* Icon */}
                  <div className="text-2xl">{typeInfo?.icon || '📄'}</div>

                  {/* Info */}
                  <div className="flex-1 min-w-0">
                    <p className="font-medium text-gray-900 truncate">
                      {section.title || typeInfo?.label || section.type}
                    </p>
                    <p className="text-sm text-gray-500 capitalize">{section.type}</p>
                  </div>

                  {/* Visibility toggle */}
                  <button
                    onClick={() =>
                      toggleVisibilityMutation.mutate({ id: section.id, isVisible: !section.is_visible })
                    }
                    className={`px-3 py-1 rounded-full text-xs font-medium transition-colors ${
                      section.is_visible
                        ? 'bg-green-100 text-green-700 hover:bg-green-200'
                        : 'bg-gray-100 text-gray-500 hover:bg-gray-200'
                    }`}
                  >
                    {section.is_visible ? 'Visible' : 'Hidden'}
                  </button>

                  {/* Actions */}
                  <div className="flex items-center gap-2">
                    <Link
                      href={`/admin/sites/${siteId}/sections/${section.id}`}
                      className="px-3 py-1 text-sm text-blue-600 hover:text-blue-700 font-medium"
                    >
                      Edit
                    </Link>
                    <button
                      onClick={() => {
                        if (confirm(`Delete "${section.title || section.type}" section?`)) {
                          deleteMutation.mutate(section.id);
                        }
                      }}
                      className="px-3 py-1 text-sm text-red-600 hover:text-red-700 font-medium"
                    >
                      Delete
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Add Section Modal */}
      {showAddModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-2xl max-h-[80vh] overflow-hidden flex flex-col">
            <div className="p-6 border-b border-gray-200">
              <h2 className="text-xl font-bold text-gray-900">Add New Section</h2>
              <p className="text-gray-500 text-sm mt-1">Choose a section type to add to your page</p>
            </div>

            <div className="flex-1 overflow-y-auto p-6">
              {error && (
                <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
                  {error}
                </div>
              )}

              <div className="grid grid-cols-2 gap-3 mb-6">
                {SECTION_TYPES.map((type) => (
                  <button
                    key={type.value}
                    onClick={() => setSelectedType(type.value)}
                    className={`p-4 rounded-lg border-2 text-left transition-colors ${
                      selectedType === type.value
                        ? 'border-blue-500 bg-blue-50'
                        : 'border-gray-200 hover:border-gray-300'
                    }`}
                  >
                    <div className="text-2xl mb-1">{type.icon}</div>
                    <div className="font-medium text-gray-900">{type.label}</div>
                    <div className="text-xs text-gray-500 mt-0.5">{type.description}</div>
                  </button>
                ))}
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Section Title (optional)
                </label>
                <input
                  type="text"
                  value={newSectionTitle}
                  onChange={(e) => setNewSectionTitle(e.target.value)}
                  placeholder={`e.g. ${SECTION_TYPES.find((t) => t.value === selectedType)?.label}`}
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
            </div>

            <div className="p-6 border-t border-gray-200 flex items-center justify-end gap-3">
              <button
                onClick={() => { setShowAddModal(false); setError(''); }}
                className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 font-medium"
              >
                Cancel
              </button>
              <button
                onClick={() => createMutation.mutate()}
                disabled={createMutation.isPending}
                className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium disabled:opacity-50"
              >
                {createMutation.isPending ? 'Adding...' : 'Add Section'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
