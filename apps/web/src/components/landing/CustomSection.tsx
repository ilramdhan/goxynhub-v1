import type { Section } from '@/types/api';

interface CustomSectionProps {
  section: Section;
}

/**
 * CustomSection renders arbitrary HTML content.
 * The content is sanitized on the backend (bluemonday).
 * On the frontend, we trust the backend-sanitized content.
 */
export function CustomSection({ section }: CustomSectionProps) {
  return (
    <section
      id={`section-${section.id}`}
      className="py-16"
      style={{
        backgroundColor: section.background_color || undefined,
        color: section.text_color || undefined,
      }}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {section.title && (
          <h2 className="text-3xl font-bold mb-6">{section.title}</h2>
        )}
        {section.content && (
          <div
            className="prose prose-lg max-w-none"
            dangerouslySetInnerHTML={{ __html: section.content }}
          />
        )}
      </div>
    </section>
  );
}
