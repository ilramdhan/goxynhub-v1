import type { Section } from '@/types/api';
import Image from 'next/image';
import Link from 'next/link';

interface TeamSectionProps {
  section: Section;
}

export function TeamSection({ section }: TeamSectionProps) {
  const visibleItems = section.items?.filter((item) => item.is_visible) || [];

  return (
    <section
      id="team"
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
            {section.content && (
              <p className="text-base opacity-70 max-w-3xl mx-auto mt-4">{section.content}</p>
            )}
          </div>
        )}

        {visibleItems.length > 0 && (
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-8">
            {visibleItems.map((member) => (
              <div key={member.id} className="text-center">
                {/* Avatar */}
                <div className="relative w-32 h-32 mx-auto mb-4 rounded-full overflow-hidden bg-gray-200">
                  {member.image_url ? (
                    <Image
                      src={member.image_url}
                      alt={member.title || 'Team member'}
                      fill
                      className="object-cover"
                    />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center text-4xl text-gray-400">
                      {member.icon_name || '👤'}
                    </div>
                  )}
                </div>

                {/* Info */}
                <h3 className="text-lg font-semibold">{member.title}</h3>
                {member.subtitle && (
                  <p className="text-sm opacity-70 mt-1">{member.subtitle}</p>
                )}
                {member.description && (
                  <p className="text-sm opacity-60 mt-2 leading-relaxed">{member.description}</p>
                )}

                {/* Link */}
                {member.link_url && (
                  <Link
                    href={member.link_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-block mt-3 text-sm text-blue-600 hover:text-blue-700 font-medium"
                  >
                    {member.link_text || 'View Profile →'}
                  </Link>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}
