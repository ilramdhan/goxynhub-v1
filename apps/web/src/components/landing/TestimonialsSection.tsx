import type { Section } from '@/types/api';
import Image from 'next/image';

interface TestimonialsSectionProps {
  section: Section;
}

export function TestimonialsSection({ section }: TestimonialsSectionProps) {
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
            <div key={item.id} className="p-6 rounded-xl bg-white shadow-md">
              {/* Stars */}
              {item.rating > 0 && (
                <div className="flex mb-4">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <span
                      key={i}
                      className={`text-xl ${i < item.rating ? 'text-yellow-400' : 'text-gray-200'}`}
                    >
                      ★
                    </span>
                  ))}
                </div>
              )}

              {item.description && (
                <p className="text-gray-700 mb-6 italic">"{item.description}"</p>
              )}

              <div className="flex items-center gap-3">
                {item.author_image && (
                  <Image
                    src={item.author_image}
                    alt={item.author_name}
                    width={48}
                    height={48}
                    className="w-12 h-12 rounded-full object-cover"
                  />
                )}
                <div>
                  <p className="font-semibold">{item.author_name}</p>
                  {item.author_title && (
                    <p className="text-sm text-gray-500">{item.author_title}</p>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
