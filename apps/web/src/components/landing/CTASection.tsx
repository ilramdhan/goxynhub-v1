import type { Section } from '@/types/api';
import Link from 'next/link';

interface CTASectionProps {
  section: Section;
}

export function CTASection({ section }: CTASectionProps) {
  const settings = section.settings as {
    cta_primary_text?: string;
    cta_primary_url?: string;
    cta_secondary_text?: string;
    cta_secondary_url?: string;
  };

  return (
    <section
      id={`section-${section.id}`}
      className="py-24"
      style={{
        backgroundColor: section.background_color || '#3B82F6',
        color: section.text_color || '#ffffff',
      }}
    >
      <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        {section.title && (
          <h2 className="text-3xl sm:text-4xl font-bold mb-4">{section.title}</h2>
        )}
        {section.subtitle && (
          <p className="text-xl opacity-90 mb-8">{section.subtitle}</p>
        )}
        {section.content && (
          <p className="text-lg opacity-80 mb-10">{section.content}</p>
        )}

        <div className="flex flex-wrap justify-center gap-4">
          {settings?.cta_primary_text && settings?.cta_primary_url && (
            <Link
              href={settings.cta_primary_url}
              className="inline-flex items-center px-8 py-3 rounded-lg bg-white text-blue-600 font-semibold hover:bg-gray-100 transition-colors"
            >
              {settings.cta_primary_text}
            </Link>
          )}
          {settings?.cta_secondary_text && settings?.cta_secondary_url && (
            <Link
              href={settings.cta_secondary_url}
              className="inline-flex items-center px-8 py-3 rounded-lg border-2 border-white font-semibold hover:bg-white/10 transition-colors"
            >
              {settings.cta_secondary_text}
            </Link>
          )}
        </div>
      </div>
    </section>
  );
}
