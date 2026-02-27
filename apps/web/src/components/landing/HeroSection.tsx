import type { Section } from '@/types/api';
import Link from 'next/link';
import Image from 'next/image';

interface HeroSectionProps {
  section: Section;
}

export function HeroSection({ section }: HeroSectionProps) {
  const settings = section.settings as {
    cta_primary_text?: string;
    cta_primary_url?: string;
    cta_secondary_text?: string;
    cta_secondary_url?: string;
    align?: 'left' | 'center' | 'right';
  };

  const align = settings?.align || 'center';
  const alignClass = {
    left: 'text-left items-start',
    center: 'text-center items-center',
    right: 'text-right items-end',
  }[align];

  return (
    <section
      id="hero"
      className="relative min-h-screen flex items-center justify-center overflow-hidden"
      style={{
        backgroundColor: section.background_color || undefined,
        color: section.text_color || undefined,
      }}
    >
      {/* Background image */}
      {section.background_image && (
        <div className="absolute inset-0 z-0">
          <Image
            src={section.background_image}
            alt="Hero background"
            fill
            className="object-cover"
            priority
          />
          <div className="absolute inset-0 bg-black/50" />
        </div>
      )}

      <div className={`relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24 flex flex-col ${alignClass}`}>
        {section.title && (
          <h1 className="text-4xl sm:text-5xl lg:text-6xl font-bold tracking-tight mb-6 max-w-4xl">
            {section.title}
          </h1>
        )}

        {section.subtitle && (
          <p className="text-xl sm:text-2xl mb-8 max-w-2xl opacity-90">
            {section.subtitle}
          </p>
        )}

        {section.content && (
          <p className="text-lg mb-10 max-w-2xl opacity-80">
            {section.content}
          </p>
        )}

        {/* CTA Buttons */}
        <div className="flex flex-wrap gap-4">
          {settings?.cta_primary_text && settings?.cta_primary_url && (
            <Link
              href={settings.cta_primary_url}
              className="inline-flex items-center px-8 py-3 rounded-lg bg-blue-600 text-white font-semibold hover:bg-blue-700 transition-colors"
            >
              {settings.cta_primary_text}
            </Link>
          )}

          {settings?.cta_secondary_text && settings?.cta_secondary_url && (
            <Link
              href={settings.cta_secondary_url}
              className="inline-flex items-center px-8 py-3 rounded-lg border-2 border-current font-semibold hover:bg-white/10 transition-colors"
            >
              {settings.cta_secondary_text}
            </Link>
          )}
        </div>

        {/* Hero image */}
        {section.image_url && (
          <div className="mt-16 w-full max-w-4xl">
            <Image
              src={section.image_url}
              alt={section.title || 'Hero image'}
              width={1200}
              height={600}
              className="rounded-xl shadow-2xl w-full h-auto"
            />
          </div>
        )}
      </div>
    </section>
  );
}
