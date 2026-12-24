// The handwriting lookup's candidates (#70): GET /api/stroke-shapes, the compact shapes of every character with
// stroke data in a language (contract 69, docs/contracts/handwriting/README.md). Decoded and normalised once per
// language and kept for the session; concurrent callers share one request; errors are not kept. The browser
// revalidates by ETag.
import { primaryLanguage } from '#lib/languages/primary.ts';
import { api } from './client';
import type { StrokeShapesCache } from '../context/caches';
import { buildCandidates, type Candidates } from '#lib/handwriting/recognise.ts';

export interface StrokeShapesBody {
	language: string;
	format: number;
	points: number;
	count: number;
	chars: Record<string, string>;
}

export interface StrokeShapes {
	language: string;
	candidates: Candidates;
}

/** The shape format this client reads; another format is no candidates (the server is newer). */
const FORMAT = 1;

/** decodeStrokeShapes: a body (or anything) as candidates; a malformed body or another format has none. */
export function decodeStrokeShapes(body: Partial<StrokeShapesBody> | null): StrokeShapes {
	const chars =
		body?.format === FORMAT && body.chars && typeof body.chars === 'object' && !Array.isArray(body.chars)
			? body.chars
			: {};
	return { language: typeof body?.language === 'string' ? body.language : '', candidates: buildCandidates(chars) };
}

/** fetchStrokeShapes loads the candidates of a language's primary subtag (`zh-TW` asks for `zh`); it needs a session. */
export function fetchStrokeShapes(cache: StrokeShapesCache, code: string): Promise<StrokeShapes> {
	const language = primaryLanguage(code);
	const params = new URLSearchParams({ language });
	return cache.load(language, () =>
		api<Partial<StrokeShapesBody> | null>(`/api/stroke-shapes?${params}`).then((body) => {
			const started = performance.now();
			const shapes = decodeStrokeShapes(body);
			try {
				performance.measure('handwriting:build', { start: started });
			} catch {
				// No User Timing (an old WebView): nothing to record.
			}
			return shapes;
		})
	);
}
