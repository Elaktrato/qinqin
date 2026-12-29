import { ApiError, api } from '#lib/api/client.ts';
import type { LessonView, PackInfo } from './types';

/**
 * listGrammar queries GET /api/grammar: installed grammar packs, optionally of one language. `credits: true` asks for
 * the packs without their lesson summaries (`lessons=0`), for a page that lists only who made them.
 */
export async function listGrammar(language?: string, opts: { credits?: boolean } = {}): Promise<PackInfo[]> {
	const params = new URLSearchParams();
	if (language) params.set('language', language);
	if (opts.credits) params.set('lessons', '0');
	const query = params.size > 0 ? `?${params}` : '';
	// The list is JSON encoded ahead of time (cached, compressed, ETag): the generated types can't name it.
	const packs = await api<PackInfo[]>(`/api/grammar${query}`, { auth: false });
	return Array.isArray(packs) ? packs : [];
}

/** loadLesson queries one lesson; a lesson that does not exist (any more) is null. */
export async function loadLesson(pack: string, lesson: string): Promise<LessonView | null> {
	try {
		return await api<LessonView, 'GET /api/grammar/{pack}/{lesson}'>(
			`/api/grammar/${encodeURIComponent(pack)}/${encodeURIComponent(lesson)}`
		);
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) return null;
		throw err;
	}
}
