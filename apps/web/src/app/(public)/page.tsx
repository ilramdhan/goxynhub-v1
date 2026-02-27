import { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { SectionRenderer } from '@/components/landing/SectionRenderer';
import { SiteHeader } from '@/components/landing/SiteHeader';
import { SiteFooter } from '@/components/landing/SiteFooter';
import type { Site } from '@/types/api';

const SITE_SLUG = process.env.NEXT_PUBLIC_SITE_SLUG || 'demo';
const API_URL = process.env.API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

async function getSiteData(): Promise<Site | null> {
  try {
    const res = await fetch(`${API_URL}/api/v1/sites/${SITE_SLUG}`, {
      next: { revalidate: 60 }, // ISR: revalidate every 60 seconds
    });

    if (!res.ok) return null;

    const data = await res.json();
    return data.data as Site;
  } catch {
    return null;
  }
}

export async function generateMetadata(): Promise<Metadata> {
  const site = await getSiteData();

  if (!site?.settings) {
    return { title: 'Landing Page' };
  }

  const s = site.settings;

  return {
    title: s.meta_title || site.name,
    description: s.meta_description,
    keywords: s.meta_keywords,
    openGraph: {
      title: s.og_title || s.meta_title || site.name,
      description: s.og_description || s.meta_description,
      images: s.og_image ? [{ url: s.og_image }] : [],
      type: (s.og_type as 'website') || 'website',
      siteName: s.og_site_name,
      locale: s.og_locale || 'en_US',
    },
    twitter: {
      card: (s.twitter_card as 'summary_large_image') || 'summary_large_image',
      site: s.twitter_site,
      creator: s.twitter_creator,
      title: s.twitter_title || s.og_title || s.meta_title,
      description: s.twitter_description || s.og_description || s.meta_description,
      images: s.twitter_image ? [s.twitter_image] : [],
    },
    icons: {
      icon: s.favicon_url || '/favicon.ico',
      apple: s.apple_touch_icon,
    },
    alternates: {
      canonical: s.canonical_url,
    },
  };
}

export default async function HomePage() {
  const site = await getSiteData();

  if (!site) {
    notFound();
  }

  return (
    <>
      {/* Custom head HTML injection */}
      {site.settings?.custom_head_html && (
        <div
          dangerouslySetInnerHTML={{ __html: site.settings.custom_head_html }}
          className="hidden"
        />
      )}

      {/* Site Header with Navigation */}
      <SiteHeader site={site} />

      <main>
        {/* Custom body HTML injection */}
        {site.settings?.custom_body_html && (
          <div
            dangerouslySetInnerHTML={{ __html: site.settings.custom_body_html }}
          />
        )}

        {/* Render sections */}
        {site.sections?.map((section) => (
          <SectionRenderer key={section.id} section={section} />
        ))}
      </main>

      {/* Site Footer */}
      <SiteFooter site={site} />
    </>
  );
}
