// Study data written through the push API in the shapes of
// docs/contracts/study/rows.json and events/payloads.json.

import { epubChapters, type EpubOptions } from './epub';
import { ulid } from './api';
import type { Learner } from './fixtures';

export interface CardSpec {
	kind: 'vocab' | 'reverse' | 'listening' | 'dictation' | 'speaking' | 'tone';
	written: string;
	/** Days ago of one earlier review graded Easy (not due today; buries nothing today). */
	reviewedDaysAgo?: number;
	/** Days ago of later reviews (after `reviewedDaysAgo`), each graded Good: repeat reviews that count for recall. */
	repeatDaysAgo?: number[];
	/** Answer time of each of those reviews (meta.durationMs), for the time a day and this week. */
	answerMs?: number;
}

const DAY = 86_400_000;

function meta(c: CardSpec): { meta?: { durationMs: number } } {
	return c.answerMs === undefined ? {} : { meta: { durationMs: c.answerMs } };
}

/**
 * Puts cards in the General deck of a workspace, in the given order (oldest
 * first), with `cardTypes` switched on for General, plus the earlier reviews
 * the specs ask for.
 */
export async function addCards(
	learner: Learner,
	language: string,
	cards: CardSpec[],
	cardTypes: string[] = []
): Promise<void> {
	const ws = learner.workspaces[language];
	const now = Date.now();
	const stamp = new Date(now).toISOString();
	const rows = [];
	const events = [];
	for (const [i, c] of cards.entries()) {
		const entryId = await learner.entryId(language, c.written);
		const id = `c-${c.kind}-${entryId}`;
		rows.push({
			workspaceId: ws,
			id,
			kind: c.kind,
			entryId,
			written: c.written,
			entryKind: null,
			sentenceId: null,
			skipKinds: [],
			deckIds: ['general'],
			createdAt: new Date(now - 10 * DAY + i * 1000).toISOString(),
			extra: {},
			updatedAt: stamp,
			deletedAt: null
		});
		if (c.reviewedDaysAgo !== undefined) {
			const ts = now - c.reviewedDaysAgo * DAY + i * 1000;
			events.push({
				id: ulid(ts),
				workspaceId: ws,
				device: 'e2e',
				ts: new Date(ts).toISOString(),
				type: 'review',
				payload: { cardId: id, mode: c.kind, grade: 4, ...meta(c) }
			});
			for (const daysAgo of c.repeatDaysAgo ?? []) {
				const at = now - daysAgo * DAY + i * 1000;
				events.push({
					id: ulid(at),
					workspaceId: ws,
					device: 'e2e',
					ts: new Date(at).toISOString(),
					type: 'review',
					payload: { cardId: id, mode: c.kind, grade: 3, ...meta(c) }
				});
			}
		}
	}
	const deckSettings =
		cardTypes.length > 0
			? [
					{
						workspaceId: ws,
						deckId: 'general',
						cardTypes,
						newOrder: null,
						extra: {},
						updatedAt: stamp,
						deletedAt: null
					}
				]
			: [];
	await learner.api.post('/api/sync/push', { cards: rows, deckSettings, events });
	await settled(
		learner,
		ws,
		rows.map((r) => r.id),
		deckSettings.length > 0
	);
}

/**
 * A pull round ships rows stamped before its `until`, a whole second
 * (docs/contracts/sync): rows written in the second the page loads arrive
 * only with the next round. Waits until a round ships every pushed card, so
 * the page's first pull sees them; with `deckSettings`, the general deck's
 * settings too (pushed with the cards, they may land a second later).
 */
export async function settled(learner: Learner, ws: number, cardIds: string[], deckSettings: boolean): Promise<void> {
	const deadline = Date.now() + 5000;
	for (;;) {
		const page = await learner.api.get<{
			collections: { cards: { id: string }[]; deckSettings?: { deckId: string }[] };
			more: boolean;
		}>(`/api/sync/pull?v=2&collections=cards,deckSettings&limit=2000&workspace=${ws}`);
		const shipped = new Set(page.collections.cards.map((c) => c.id));
		const settingsShipped =
			!deckSettings || (page.collections.deckSettings ?? []).some((d) => d.deckId === 'general');
		if (cardIds.every((id) => shipped.has(id)) && settingsShipped) return;
		if (Date.now() > deadline) throw new Error('pushed cards or deck settings never appeared in a pull round');
		await new Promise((r) => setTimeout(r, 100));
	}
}

/**
 * Writes a workspace's keyed row and waits until a pull round from scratch ships it as written, so the page's
 * first round has it: a round ships rows stamped before its `until`, a whole second (docs/contracts/sync), and a
 * row written in the second the page loads would arrive only with the next round.
 */
export async function putRow(learner: Learner, ws: number, key: string, data: unknown): Promise<void> {
	await learner.api.call('PUT', `/api/rows/${key}?workspace=${ws}`, data);
	// Key order is not the server's promise: compare with sorted keys.
	const canon = (v: unknown): string =>
		JSON.stringify(v, (_k, x: unknown) =>
			x !== null && typeof x === 'object' && !Array.isArray(x)
				? Object.fromEntries(
						Object.entries(x as Record<string, unknown>).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
					)
				: x
		);
	const want = canon(data);
	const deadline = Date.now() + 5000;
	for (;;) {
		const page = await learner.api.get<{ collections: { rows?: { key: string; data: unknown }[] } }>(
			`/api/sync/pull?v=2&collections=rows&limit=2000&workspace=${ws}`
		);
		if ((page.collections.rows ?? []).some((r) => r.key === key && canon(r.data) === want)) return;
		if (Date.now() > deadline) throw new Error(`the row ${key} never appeared in a pull round`);
		await new Promise((r) => setTimeout(r, 100));
	}
}

/** Uploads a one-chapter epub to a workspace's library; returns the book id. */
export async function addBook(
	learner: Learner,
	language: string,
	title: string,
	paragraphs: string[]
): Promise<number> {
	return addBookChapters(learner, language, title, [paragraphs]);
}

/** addBookChapters uploads a book of several chapters (one list of paragraphs each). */
export async function addBookChapters(
	learner: Learner,
	language: string,
	title: string,
	chapters: string[][],
	options: EpubOptions = {}
): Promise<number> {
	const form = new FormData();
	form.set('workspace', String(learner.workspaces[language]));
	form.set('file', new Blob([new Uint8Array(epubChapters(title, language, chapters, options))]), 'book.epub');
	const book = await learner.api.post<{ id: number }>('/api/library/upload', form);
	return book.id;
}
