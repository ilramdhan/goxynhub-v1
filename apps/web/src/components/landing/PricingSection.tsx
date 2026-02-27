import type { Section } from '@/types/api';
import Link from 'next/link';

interface PricingSectionProps {
  section: Section;
}

export function PricingSection({ section }: PricingSectionProps) {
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
        <div className="text-center mb-16">
          {section.title && (
            <h2 className="text-3xl sm:text-4xl font-bold mb-4">{section.title}</h2>
          )}
          {section.subtitle && (
            <p className="text-xl opacity-70 max-w-2xl mx-auto">{section.subtitle}</p>
          )}
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
          {items.map((item) => (
            <div
              key={item.id}
              className={`p-8 rounded-2xl border-2 ${
                item.is_highlighted
                  ? 'border-blue-600 bg-blue-600 text-white shadow-xl scale-105'
                  : 'border-gray-200 bg-white'
              }`}
            >
              {item.badge_text && (
                <span className={`inline-block px-3 py-1 text-xs font-bold rounded-full mb-4 ${
                  item.is_highlighted ? 'bg-white text-blue-600' : 'bg-blue-100 text-blue-700'
                }`}>
                  {item.badge_text}
                </span>
              )}

              <h3 className="text-2xl font-bold mb-2">{item.title}</h3>

              {item.subtitle && (
                <p className={`mb-4 ${item.is_highlighted ? 'opacity-80' : 'text-gray-500'}`}>
                  {item.subtitle}
                </p>
              )}

              <div className="mb-6">
                <span className="text-4xl font-bold">{item.price}</span>
                {item.price_period && (
                  <span className={`ml-1 ${item.is_highlighted ? 'opacity-70' : 'text-gray-500'}`}>
                    /{item.price_period}
                  </span>
                )}
              </div>

              {item.description && (
                <ul className="space-y-2 mb-8">
                  {item.description.split('\n').map((feature, i) => (
                    <li key={i} className="flex items-center gap-2">
                      <span className={item.is_highlighted ? 'text-white' : 'text-green-500'}>✓</span>
                      {feature}
                    </li>
                  ))}
                </ul>
              )}

              {item.link_url && item.link_text && (
                <Link
                  href={item.link_url}
                  className={`block w-full text-center py-3 px-6 rounded-lg font-semibold transition-colors ${
                    item.is_highlighted
                      ? 'bg-white text-blue-600 hover:bg-gray-100'
                      : 'bg-blue-600 text-white hover:bg-blue-700'
                  }`}
                >
                  {item.link_text}
                </Link>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
