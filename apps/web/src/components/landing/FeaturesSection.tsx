import type { Section } from '@/types/api';
import Image from 'next/image';
import Link from 'next/link';

interface FeaturesSectionProps {
  section: Section;
}

export function FeaturesSection({ section }: FeaturesSectionProps) {
  const items = section.items || [];

  return (
    <section
      id={`section-${section.id}`}
      className="py-24"
      style={{
        backgroundColor: section.background_color || undefined,
        color: section.text_color || undefined,
      }}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-16">
          {section.title && (
            <h2 className="text-3xl sm:text-4xl font-bold mb-4">{section.title}</h2>
          )}
          {section.subtitle && (
            <p className="text-xl opacity-70 max-w-2xl mx-auto">{section.subtitle}</p>
          )}
        </div>

        {/* Feature grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
          {items.map((item) => (
            <div
              key={item.id}
              className="p-6 rounded-xl border border-gray-200 hover:shadow-lg transition-shadow"
            >
              {item.image_url && (
                <div className="mb-4">
                  <Image
                    src={item.image_url}
                    alt={item.title}
                    width={48}
                    height={48}
                    className="w-12 h-12 object-contain"
                  />
                </div>
              )}

              {item.icon_name && !item.image_url && (
                <div className="mb-4 w-12 h-12 rounded-lg bg-blue-100 flex items-center justify-center">
                  <span className="text-blue-600 text-xl">{item.icon_name}</span>
                </div>
              )}

              {item.badge_text && (
                <span className="inline-block px-2 py-1 text-xs font-semibold bg-blue-100 text-blue-700 rounded-full mb-3">
                  {item.badge_text}
                </span>
              )}

              <h3 className="text-xl font-semibold mb-2">{item.title}</h3>

              {item.subtitle && (
                <p className="text-sm font-medium opacity-60 mb-2">{item.subtitle}</p>
              )}

              {item.description && (
                <p className="opacity-70">{item.description}</p>
              )}

              {item.link_url && item.link_text && (
                <Link
                  href={item.link_url}
                  className="inline-flex items-center mt-4 text-blue-600 hover:text-blue-700 font-medium text-sm"
                >
                  {item.link_text} →
                </Link>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
