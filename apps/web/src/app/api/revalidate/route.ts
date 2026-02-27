import { NextRequest, NextResponse } from 'next/server';
import { revalidatePath, revalidateTag } from 'next/cache';

/**
 * On-demand ISR revalidation endpoint.
 * Called by the backend after content changes to invalidate the Next.js cache.
 *
 * Usage:
 *   POST /api/revalidate
 *   Headers: { Authorization: Bearer <REVALIDATE_SECRET> }
 *   Body: { path?: string, tag?: string }
 *
 * Example:
 *   POST /api/revalidate
 *   { "path": "/" }  → revalidates the home page
 *   { "tag": "site-demo" }  → revalidates all pages tagged with "site-demo"
 */
export async function POST(request: NextRequest) {
  const secret = process.env.REVALIDATE_SECRET;

  // Validate secret
  if (secret) {
    const authHeader = request.headers.get('Authorization');
    const token = authHeader?.replace('Bearer ', '');
    if (token !== secret) {
      return NextResponse.json({ error: 'Unauthorized' }, { status: 401 });
    }
  }

  try {
    const body = await request.json();
    const { path, tag } = body as { path?: string; tag?: string };

    if (path) {
      revalidatePath(path);
      return NextResponse.json({ revalidated: true, path });
    }

    if (tag) {
      revalidateTag(tag);
      return NextResponse.json({ revalidated: true, tag });
    }

    // Revalidate everything if no specific path/tag
    revalidatePath('/');
    return NextResponse.json({ revalidated: true, path: '/' });
  } catch {
    return NextResponse.json({ error: 'Invalid request body' }, { status: 400 });
  }
}

// Also support GET for simple health check
export async function GET() {
  return NextResponse.json({ status: 'ok', endpoint: 'revalidate' });
}
