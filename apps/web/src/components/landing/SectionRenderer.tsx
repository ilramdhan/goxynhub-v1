import type { Section } from '@/types/api';
import { HeroSection } from './HeroSection';
import { FeaturesSection } from './FeaturesSection';
import { AboutSection } from './AboutSection';
import { TestimonialsSection } from './TestimonialsSection';
import { PricingSection } from './PricingSection';
import { FAQSection } from './FAQSection';
import { CTASection } from './CTASection';
import { StatsSection } from './StatsSection';
import { ContactSection } from './ContactSection';
import { GallerySection } from './GallerySection';
import { TeamSection } from './TeamSection';
import { CustomSection } from './CustomSection';

interface SectionRendererProps {
  section: Section;
}

/**
 * SectionRenderer maps section types to their React components.
 * To add a new section type:
 * 1. Add the type to the SectionType enum in the backend
 * 2. Create a new component in this directory
 * 3. Add the mapping here
 */
export function SectionRenderer({ section }: SectionRendererProps) {
  if (!section.is_visible) return null;

  switch (section.type) {
    case 'hero':
      return <HeroSection section={section} />;
    case 'features':
      return <FeaturesSection section={section} />;
    case 'about':
      return <AboutSection section={section} />;
    case 'testimonials':
      return <TestimonialsSection section={section} />;
    case 'pricing':
      return <PricingSection section={section} />;
    case 'faq':
      return <FAQSection section={section} />;
    case 'cta':
      return <CTASection section={section} />;
    case 'stats':
      return <StatsSection section={section} />;
    case 'contact':
      return <ContactSection section={section} />;
    case 'gallery':
      return <GallerySection section={section} />;
    case 'team':
      return <TeamSection section={section} />;
    case 'custom':
      return <CustomSection section={section} />;
    default:
      return null;
  }
}
