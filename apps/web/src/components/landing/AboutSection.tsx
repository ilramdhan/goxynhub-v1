import type { Section } from '@/types/api';
import Image from 'next/image';

interface AboutSectionProps {
  section: Section;
}

export function AboutSection({ section }: AboutSectionProps) {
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
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 items-center">
          <div>
            {section.title && (
              <h2 className="text-3xl sm:text-4xl font-bold mb-6">{section.title}</h2>
            )}
            {section.subtitle && (
              <p className="text-xl font-medium opacity-70 mb-4">{section.subtitle}</p>
            )}
            {section.content && (
              <p className="text-lg opacity-80 leading-relaxed">{section.content}</p>
            )}
          </div>

          {section.image_url && (
            <div className="relative">
              <Image
                src={section.image_url}
                alt={section.title || 'About'}
                width={600}
                height={400}
                className="rounded-xl shadow-lg w-full h-auto"
              />
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
