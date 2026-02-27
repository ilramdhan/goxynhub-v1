import type { Site, Menu } from '@/types/api';
import Link from 'next/link';
import Image from 'next/image';

interface SiteFooterProps {
  site: Site;
}

export function SiteFooter({ site }: SiteFooterProps) {
  const footerMenu = site.menus?.find(
    (m: Menu) => m.location === 'footer' && m.is_active
  );

  const settings = site.settings;
  const logoUrl = settings?.logo_url;

  return (
    <footer className="bg-gray-900 text-gray-300 py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex flex-col md:flex-row items-start justify-between gap-8">
          {/* Brand */}
          <div className="flex-shrink-0">
            {logoUrl ? (
              <Image
                src={logoUrl}
                alt={site.name}
                width={120}
                height={40}
                className="h-8 w-auto object-contain brightness-0 invert"
              />
            ) : (
              <p className="text-white font-bold text-xl">{site.name}</p>
            )}
            {site.description && (
              <p className="text-sm text-gray-400 mt-2 max-w-xs">{site.description}</p>
            )}
          </div>

          {/* Footer Navigation */}
          {footerMenu && footerMenu.items && footerMenu.items.length > 0 && (
            <nav className="flex flex-wrap gap-x-8 gap-y-2">
              {footerMenu.items
                .filter((item) => item.is_active)
                .map((item) => (
                  <Link
                    key={item.id}
                    href={item.url}
                    target={item.target === '_blank' ? '_blank' : undefined}
                    rel={item.target === '_blank' ? 'noopener noreferrer' : undefined}
                    className="text-sm text-gray-400 hover:text-white transition-colors"
                  >
                    {item.label}
                  </Link>
                ))}
            </nav>
          )}
        </div>

        <div className="mt-8 pt-8 border-t border-gray-800 text-sm text-gray-500 text-center">
          © {new Date().getFullYear()} {site.name}. All rights reserved.
        </div>
      </div>
    </footer>
  );
}
