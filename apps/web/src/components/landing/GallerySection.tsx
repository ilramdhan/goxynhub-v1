import type { Section } from '@/types/api';
import Image from 'next/image';

interface GallerySectionProps {
  section: Section;
}

export function GallerySection({ section }: GallerySectionProps) {
  const settings = section.settings as {
    columns?: 2 | 3 | 4;
    gap?: 'sm' | 'md' | 'lg';
  };

  const columns = settings?.columns || 3;
  const gridClass = {
    2: 'grid-cols-1 sm:grid-cols-2',
    3: 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-3',
    4: 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4',
  }[columns];

  const gapClass = {
    sm: 'gap-2',
    md: 'gap-4',
    lg: 'gap-6',
  }[settings?.gap || 'md'];

  return (
    <section
      id="gallery"
      className="py-16 sm:py-24"
      style={{
        backgroundColor: section.background_color || undefined,
        color: section.text_color || undefined,
      }}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {(section.title || section.subtitle) && (
          <div className="text-center mb-12">
            {section.title && (
              <h2 className="text-3xl sm:text-4xl font-bold mb-4">{section.title}</h2>
            )}
            {section.subtitle && (
              <p className="text-lg opacity-80 max-w-2xl mx-auto">{section.subtitle}</p>
            )}
          </div>
        )}

        {section.items && section.items.length > 0 ? (
          <div className={`grid ${gridClass} ${gapClass}`}>
            {section.items
              .filter((item) => item.is_visible)
              .map((item) => (
                <div key={item.id} className="group relative overflow-hidden rounded-xl aspect-square bg-gray-100">
                  {item.image_url ? (
                    <Image
                      src={item.image_url}
                      alt={item.title || 'Gallery image'}
                      fill
                      className="object-cover group-hover:scale-105 transition-transform duration-300"
                    />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center text-gray-400">
                      🖼️
                    </div>
                  )}
                  {(item.title || item.description) && (
                    <div className="absolute inset-0 bg-black/60 opacity-0 group-hover:opacity-100 transition-opacity flex flex-col items-center justify-center p-4 text-white text-center">
                      {item.title && <p className="font-semibold">{item.title}</p>}
                      {item.description && <p className="text-sm mt-1 opacity-90">{item.description}</p>}
                    </div>
                  )}
                </div>
              ))}
          </div>
        ) : section.image_url ? (
          <div className="relative aspect-video rounded-xl overflow-hidden">
            <Image
              src={section.image_url}
              alt={section.title || 'Gallery'}
              fill
              className="object-cover"
            />
          </div>
        ) : null}
      </div>
    </section>
  );
}
