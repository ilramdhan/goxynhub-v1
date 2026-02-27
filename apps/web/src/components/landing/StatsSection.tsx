import type { Section } from '@/types/api';

interface StatsSectionProps {
  section: Section;
}

export function StatsSection({ section }: StatsSectionProps) {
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
        {(section.title || section.subtitle) && (
          <div className="text-center mb-16">
            {section.title && (
              <h2 className="text-3xl sm:text-4xl font-bold mb-4">{section.title}</h2>
            )}
            {section.subtitle && (
              <p className="text-xl opacity-70">{section.subtitle}</p>
            )}
          </div>
        )}

        <div className="grid grid-cols-2 md:grid-cols-4 gap-8">
          {items.map((item) => (
            <div key={item.id} className="text-center">
              <div className="text-4xl sm:text-5xl font-bold text-blue-600 mb-2">
                {item.title}
              </div>
              <div className="text-lg font-medium">{item.subtitle}</div>
              {item.description && (
                <div className="text-sm opacity-60 mt-1">{item.description}</div>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
