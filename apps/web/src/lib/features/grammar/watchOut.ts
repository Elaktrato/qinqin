// The watch-out line of a grammar point (#375, docs/contracts/journal/watch-out.json):
// the learner's own journal corrections that match the point, read from
// GET /api/journal/watch-out/{pack}/{lesson}?workspace=. The server decides the match;
// a client only reads the answer, leniently.

import { api } from '#lib/api/client.ts';

export interface WatchOutItem {
	entryId: string;
	date: string;
	title: string;
	annotationId: string;
	quote: string;
	correction: string;
}

export interface WatchOut {
	point: string;
	items: WatchOutItem[];
	more: number;
}

function str(v: unknown): string {
	return typeof v === 'string' ? v : '';
}

/** Reads an answer: missing members are empty, an item without a string entryId, quote or correction is dropped. */
export function parseWatchOut(raw: unknown): WatchOut {
	const o = raw !== null && typeof raw === 'object' ? (raw as Record<string, unknown>) : {};
	const items: WatchOutItem[] = [];
	for (const v of Array.isArray(o.items) ? o.items : []) {
		if (v === null || typeof v !== 'object') continue;
		const i = v as Record<string, unknown>;
		if (typeof i.entryId !== 'string' || typeof i.quote !== 'string' || typeof i.correction !== 'string') continue;
		items.push({
			entryId: i.entryId,
			date: str(i.date),
			title: str(i.title),
			annotationId: str(i.annotationId),
			quote: i.quote,
			correction: i.correction
		});
	}
	const more = typeof o.more === 'number' && Number.isInteger(o.more) && o.more > 0 ? o.more : 0;
	return { point: str(o.point), items, more };
}

/** The route of a grammar point's watch-out line in a workspace. */
export function watchOutPath(workspaceId: number, pack: string, lesson: string): string {
	return `/api/journal/watch-out/${encodeURIComponent(pack)}/${encodeURIComponent(lesson)}?workspace=${workspaceId}`;
}

/** loadWatchOut asks for the point's watch-out line in the workspace. */
export async function loadWatchOut(workspaceId: number, pack: string, lesson: string): Promise<WatchOut> {
	return parseWatchOut(await api<unknown>(watchOutPath(workspaceId, pack, lesson)));
}
