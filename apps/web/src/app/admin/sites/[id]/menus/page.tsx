'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { sitesApi } from '@/lib/api/sites';
import { menusApi } from '@/lib/api/menus';
import { getApiError } from '@/lib/api/client';
import type { Menu, MenuItem } from '@/types/api';

const LOCATIONS = [
  { value: 'header', label: 'Header Navigation' },
  { value: 'footer', label: 'Footer Navigation' },
  { value: 'sidebar', label: 'Sidebar Navigation' },
] as const;

export default function MenusPage() {
  const { id: siteId } = useParams<{ id: string }>();
  const queryClient = useQueryClient();

  const { data: siteData } = useQuery({
    queryKey: ['admin', 'sites', siteId],
    queryFn: () => sitesApi.get(siteId),
  });

  const { data: menusData, isLoading } = useQuery({
    queryKey: ['admin', 'menus', siteId],
    queryFn: () => menusApi.list(siteId),
  });

  const site = siteData?.data;
  const menus = menusData?.data || [];

  const [showMenuModal, setShowMenuModal] = useState(false);
  const [showItemModal, setShowItemModal] = useState(false);
  const [selectedMenu, setSelectedMenu] = useState<Menu | null>(null);
  const [editingItem, setEditingItem] = useState<MenuItem | null>(null);
  const [menuForm, setMenuForm] = useState({ name: '', location: 'header' as const });
  const [itemForm, setItemForm] = useState({
    label: '',
    url: '',
    target: '_self' as '_self' | '_blank',
    icon_name: '',
    is_active: true,
  });
  const [error, setError] = useState('');

  const createMenuMutation = useMutation({
    mutationFn: () => menusApi.create(siteId, menuForm),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
      setShowMenuModal(false);
      setMenuForm({ name: '', location: 'header' });
    },
    onError: (err) => setError(getApiError(err)),
  });

  const deleteMenuMutation = useMutation({
    mutationFn: (id: string) => menusApi.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
    },
    onError: (err) => alert(getApiError(err)),
  });

  const toggleMenuActiveMutation = useMutation({
    mutationFn: ({ menu, isActive }: { menu: Menu; isActive: boolean }) =>
      menusApi.update(menu.id, { name: menu.name, location: menu.location as 'header' | 'footer' | 'sidebar', is_active: isActive }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
    },
  });

  const addItemMutation = useMutation({
    mutationFn: () => menusApi.addItem(selectedMenu!.id, itemForm),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
      setShowItemModal(false);
      setItemForm({ label: '', url: '', target: '_self', icon_name: '', is_active: true });
      setEditingItem(null);
    },
    onError: (err) => alert(getApiError(err)),
  });

  const updateItemMutation = useMutation({
    mutationFn: () => menusApi.updateItem(editingItem!.id, itemForm),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
      setShowItemModal(false);
      setItemForm({ label: '', url: '', target: '_self', icon_name: '', is_active: true });
      setEditingItem(null);
    },
    onError: (err) => alert(getApiError(err)),
  });

  const deleteItemMutation = useMutation({
    mutationFn: (id: string) => menusApi.deleteItem(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin', 'menus', siteId] });
    },
    onError: (err) => alert(getApiError(err)),
  });

  const openAddItem = (menu: Menu) => {
    setSelectedMenu(menu);
    setEditingItem(null);
    setItemForm({ label: '', url: '', target: '_self', icon_name: '', is_active: true });
    setShowItemModal(true);
  };

  const openEditItem = (menu: Menu, item: MenuItem) => {
    setSelectedMenu(menu);
    setEditingItem(item);
    setItemForm({
      label: item.label,
      url: item.url,
      target: item.target as '_self' | '_blank',
      icon_name: item.icon_name,
      is_active: item.is_active,
    });
    setShowItemModal(true);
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
            <h1 className="text-3xl font-bold text-gray-900">Navigation Menus</h1>
            <p className="text-gray-500 mt-1">Manage header, footer, and sidebar navigation</p>
          </div>
          <button
            onClick={() => { setShowMenuModal(true); setError(''); }}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
          >
            + New Menu
          </button>
        </div>
      </div>

      {/* Quick Nav */}
      <div className="flex gap-2 mb-8 flex-wrap">
        <Link href={`/admin/sites/${siteId}`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">General</Link>
        <Link href={`/admin/sites/${siteId}/sections`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">Sections</Link>
        <Link href={`/admin/sites/${siteId}/menus`} className="px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium">Menus</Link>
        <Link href={`/admin/sites/${siteId}/settings`} className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 text-sm font-medium">SEO & Settings</Link>
      </div>

      {/* Menus */}
      {isLoading ? (
        <div className="text-center py-16 text-gray-500">Loading...</div>
      ) : menus.length === 0 ? (
        <div className="bg-white rounded-xl border border-gray-200 p-12 text-center">
          <div className="text-5xl mb-4">🧭</div>
          <p className="text-gray-500 mb-4">No menus yet. Create your first navigation menu.</p>
          <button
            onClick={() => setShowMenuModal(true)}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium"
          >
            + New Menu
          </button>
        </div>
      ) : (
        <div className="space-y-6">
          {menus.map((menu) => (
            <div key={menu.id} className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
              {/* Menu Header */}
              <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
                <div className="flex items-center gap-3">
                  <div>
                    <h3 className="font-semibold text-gray-900">{menu.name}</h3>
                    <p className="text-sm text-gray-500 capitalize">{menu.location} navigation</p>
                  </div>
                  <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${
                    menu.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'
                  }`}>
                    {menu.is_active ? 'Active' : 'Inactive'}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  <button
                    onClick={() => toggleMenuActiveMutation.mutate({ menu, isActive: !menu.is_active })}
                    className="text-sm text-gray-600 hover:text-gray-700 font-medium"
                  >
                    {menu.is_active ? 'Deactivate' : 'Activate'}
                  </button>
                  <button
                    onClick={() => openAddItem(menu)}
                    className="text-sm text-blue-600 hover:text-blue-700 font-medium"
                  >
                    + Add Item
                  </button>
                  <button
                    onClick={() => {
                      if (confirm(`Delete menu "${menu.name}"?`)) deleteMenuMutation.mutate(menu.id);
                    }}
                    className="text-sm text-red-600 hover:text-red-700 font-medium"
                  >
                    Delete
                  </button>
                </div>
              </div>

              {/* Menu Items */}
              {!menu.items || menu.items.length === 0 ? (
                <div className="px-6 py-4 text-sm text-gray-400">
                  No items yet.{' '}
                  <button onClick={() => openAddItem(menu)} className="text-blue-600 hover:underline">
                    Add the first item
                  </button>
                </div>
              ) : (
                <div className="divide-y divide-gray-50">
                  {menu.items.map((item) => (
                    <div key={item.id} className="flex items-center gap-4 px-6 py-3 hover:bg-gray-50">
                      {item.icon_name && (
                        <span className="text-lg">{item.icon_name}</span>
                      )}
                      <div className="flex-1 min-w-0">
                        <p className="font-medium text-gray-900 text-sm">{item.label}</p>
                        <p className="text-xs text-gray-400 truncate">{item.url}</p>
                      </div>
                      <div className="flex items-center gap-2">
                        {item.target === '_blank' && (
                          <span className="text-xs text-gray-400">↗ new tab</span>
                        )}
                        <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${
                          item.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-500'
                        }`}>
                          {item.is_active ? 'Active' : 'Hidden'}
                        </span>
                        <button
                          onClick={() => openEditItem(menu, item)}
                          className="text-xs text-blue-600 hover:text-blue-700 font-medium"
                        >
                          Edit
                        </button>
                        <button
                          onClick={() => {
                            if (confirm('Delete this menu item?')) deleteItemMutation.mutate(item.id);
                          }}
                          className="text-xs text-red-600 hover:text-red-700 font-medium"
                        >
                          Delete
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          ))}
        </div>
      )}

      {/* Create Menu Modal */}
      {showMenuModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-md">
            <div className="p-6 border-b border-gray-200">
              <h2 className="text-xl font-bold text-gray-900">Create New Menu</h2>
            </div>
            <div className="p-6 space-y-4">
              {error && (
                <div className="p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">{error}</div>
              )}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Menu Name</label>
                <input
                  type="text"
                  value={menuForm.name}
                  onChange={(e) => setMenuForm((f) => ({ ...f, name: e.target.value }))}
                  placeholder="Main Navigation"
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Location</label>
                <select
                  value={menuForm.location}
                  onChange={(e) => setMenuForm((f) => ({ ...f, location: e.target.value as 'header' | 'footer' | 'sidebar' }))}
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  {LOCATIONS.map((l) => (
                    <option key={l.value} value={l.value}>{l.label}</option>
                  ))}
                </select>
              </div>
            </div>
            <div className="p-6 border-t border-gray-200 flex items-center justify-end gap-3">
              <button
                onClick={() => setShowMenuModal(false)}
                className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 font-medium"
              >
                Cancel
              </button>
              <button
                onClick={() => createMenuMutation.mutate()}
                disabled={createMenuMutation.isPending || !menuForm.name}
                className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium disabled:opacity-50"
              >
                {createMenuMutation.isPending ? 'Creating...' : 'Create Menu'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Add/Edit Item Modal */}
      {showItemModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-xl shadow-xl w-full max-w-md">
            <div className="p-6 border-b border-gray-200">
              <h2 className="text-xl font-bold text-gray-900">
                {editingItem ? 'Edit Menu Item' : `Add Item to "${selectedMenu?.name}"`}
              </h2>
            </div>
            <div className="p-6 space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">Label</label>
                <input
                  type="text"
                  value={itemForm.label}
                  onChange={(e) => setItemForm((f) => ({ ...f, label: e.target.value }))}
                  placeholder="Home"
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">URL</label>
                <input
                  type="text"
                  value={itemForm.url}
                  onChange={(e) => setItemForm((f) => ({ ...f, url: e.target.value }))}
                  placeholder="/ or https://..."
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Open In</label>
                  <select
                    value={itemForm.target}
                    onChange={(e) => setItemForm((f) => ({ ...f, target: e.target.value as '_self' | '_blank' }))}
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="_self">Same Tab</option>
                    <option value="_blank">New Tab</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Icon (emoji)</label>
                  <input
                    type="text"
                    value={itemForm.icon_name}
                    onChange={(e) => setItemForm((f) => ({ ...f, icon_name: e.target.value }))}
                    placeholder="🏠"
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>
              <label className="flex items-center gap-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={itemForm.is_active}
                  onChange={(e) => setItemForm((f) => ({ ...f, is_active: e.target.checked }))}
                  className="w-4 h-4 text-blue-600 rounded"
                />
                <span className="text-sm font-medium text-gray-700">Active (visible in menu)</span>
              </label>
            </div>
            <div className="p-6 border-t border-gray-200 flex items-center justify-end gap-3">
              <button
                onClick={() => { setShowItemModal(false); setEditingItem(null); }}
                className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 font-medium"
              >
                Cancel
              </button>
              <button
                onClick={() => editingItem ? updateItemMutation.mutate() : addItemMutation.mutate()}
                disabled={addItemMutation.isPending || updateItemMutation.isPending || !itemForm.label || !itemForm.url}
                className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium disabled:opacity-50"
              >
                {addItemMutation.isPending || updateItemMutation.isPending
                  ? 'Saving...'
                  : editingItem ? 'Save Changes' : 'Add Item'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
