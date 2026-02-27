import type { Site, Menu } from '@/types/api';
import Link from 'next/link';
import Image from 'next/image';

interface SiteHeaderProps {
  site: Site;
}

export function SiteHeader({ site }: SiteHeaderProps) {
  const headerMenu = site.menus?.find(
    (m: Menu) => m.location === 'header' && m.is_active
  );

  const settings = site.settings;
  const logoUrl = settings?.logo_url;
  const primaryColor = settings?.primary_color || '#3b82f6';

  if (!headerMenu && !logoUrl && !site.name) return null;

  return (
    <header className="sticky top-0 z-50 bg-white/95 backdrop-blur-sm border-b border-gray-100 shadow-sm">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          {/* Logo / Site Name */}
          <Link href="/" className="flex items-center gap-2 font-bold text-xl text-gray-900">
            {logoUrl ? (
              <Image
                src={logoUrl}
                alt={site.name}
                width={120}
                height={40}
                className="h-8 w-auto object-contain"
              />
            ) : (
              <span style={{ color: primaryColor }}>{site.name}</span>
            )}
          </Link>

          {/* Navigation */}
          {headerMenu && headerMenu.items && headerMenu.items.length > 0 && (
            <nav className="hidden md:flex items-center gap-1">
              {headerMenu.items
                .filter((item) => item.is_active)
                .map((item) => (
                  <Link
                    key={item.id}
                    href={item.url}
                    target={item.target === '_blank' ? '_blank' : undefined}
                    rel={item.target === '_blank' ? 'noopener noreferrer' : undefined}
                    className="flex items-center gap-1.5 px-4 py-2 text-sm font-medium text-gray-600 hover:text-gray-900 rounded-lg hover:bg-gray-100 transition-colors"
                  >
                    {item.icon_name && <span>{item.icon_name}</span>}
                    {item.label}
                  </Link>
                ))}
            </nav>
          )}

          {/* Mobile menu button (simplified) */}
          {headerMenu && headerMenu.items && headerMenu.items.length > 0 && (
            <div className="md:hidden">
              <details className="relative">
                <summary className="list-none cursor-pointer p-2 rounded-lg hover:bg-gray-100">
                  <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
                  </svg>
                </summary>
                <div className="absolute right-0 top-full mt-1 w-48 bg-white rounded-xl shadow-lg border border-gray-100 py-1 z-50">
                  {headerMenu.items
                    .filter((item) => item.is_active)
                    .map((item) => (
                      <Link
                        key={item.id}
                        href={item.url}
                        target={item.target === '_blank' ? '_blank' : undefined}
                        className="flex items-center gap-2 px-4 py-2 text-sm text-gray-700 hover:bg-gray-50"
                      >
                        {item.icon_name && <span>{item.icon_name}</span>}
                        {item.label}
                      </Link>
                    ))}
                </div>
              </details>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
