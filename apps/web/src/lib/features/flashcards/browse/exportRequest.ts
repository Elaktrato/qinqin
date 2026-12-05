// The card export (#141, docs/contracts/export/): what the card browser sends
// to POST /api/export/cards. The server builds the CSV or the Anki package;
// the only thing the browser adds is each reviewed card's schedule (the
// server has no FSRS). Pure.

import { CARD_KINDS, type StudyCardKind } from '#lib/studycore/types.ts';
import type { BrowseRow } from './browseRows';

/** The card kinds an Anki package holds; every other kind is CSV only. */
export const APKG_KINDS: readonly StudyCardKind[] = ['vocab', 'reverse', 'cloze'];

/** The most cards one export takes. */
export const MAX_EXPORT_CARDS = 50_000;

export type ExportFormat = 'csv' | 'apkg';

export interface ExportSchedule {
	state: number;
	due: string;
	stability: number;
	difficulty: number;
	lastReview: string | null;
	reviews: number;
	lapses: number;
}

export interface ExportCard {
	id: string;
	schedule: ExportSchedule | null;
}

export interface ExportRequest {
	workspaceId: number;
	format: ExportFormat;
	scheduling: boolean;
	generalDeck: string;
	cards: ExportCard[];
}

type ExportRow = Pick<BrowseRow, 'card' | 'schedule' | 'lastMs' | 'reviews' | 'lapses'>;

/** exportItem: one card of the request; the schedule only with scheduling and only for a reviewed card. */
export function exportItem(row: ExportRow, scheduling: boolean): ExportCard {
	if (!scheduling || row.schedule === null) return { id: row.card.id, schedule: null };
	const s = row.schedule;
	return {
		id: row.card.id,
		schedule: {
			state: s.state,
			due: s.due,
			stability: s.stability,
			difficulty: s.difficulty,
			lastReview: row.lastMs === null ? null : new Date(row.lastMs).toISOString(),
			reviews: row.reviews,
			lapses: row.lapses
		}
	};
}

/** exportBody: the request for these rows, in their order. */
export function exportBody(
	rows: readonly ExportRow[],
	opts: { workspaceId: number; format: ExportFormat; scheduling: boolean; generalDeck: string }
): ExportRequest {
	return { ...opts, cards: rows.map((row) => exportItem(row, opts.scheduling)) };
}

/** csvOnlyKinds: how many of the rows an Anki package leaves out, and their kinds in kind order. */
export function csvOnlyKinds(rows: readonly Pick<BrowseRow, 'card'>[]): { count: number; kinds: StudyCardKind[] } {
	const seen = new Set<StudyCardKind>();
	let count = 0;
	for (const row of rows) {
		if (APKG_KINDS.includes(row.card.kind)) continue;
		count++;
		seen.add(row.card.kind);
	}
	return { count, kinds: CARD_KINDS.filter((k) => seen.has(k)) };
}
