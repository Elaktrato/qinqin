// The card browser's rows (#305): one per card, with everything the filters,
// the sort and the list read precomputed once per load (and per arriving
// chunk of entry bases), so filtering 20,000 rows is a plain scan. Pure.

import type { EntryBase } from '#lib/api/types.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { cardFacts, type CardFacts } from './facts';

const DAY_MS = 86_400_000;

/** What an entry base adds to a row (POST /api/entries/bases with glosses and levels). */
export interface RowBase {
	written?: string;
	readings: readonly { value: string; plain: string }[];
	glosses: readonly string[];
	/** `<scheme name>:<level name>`, lowest level per scheme. */
	levels: readonly string[];
}

export type RowSchedule = Pick<Schedule, 'due' | 'state' | 'stability' | 'difficulty'>;

export interface BrowseRow {
	card: StudyCard;
	written: string;
	/** The first reading, or null before the base arrived (or without one). */
	reading: string | null;
	readings: readonly { value: string; plain: string }[];
	glosses: readonly string[];
	levels: readonly string[];
	/** Whether the entry base has arrived. */
	based: boolean;
	schedule: RowSchedule | null;
	dueMs: number | null;
	lastMs: number | null;
	/** Due minus last review, in days. */
	intervalDays: number | null;
	lapses: number;
	reviews: number;
	buried: boolean;
	suspended: boolean;
	/** The tags joined, lower case (sorting); null without tags. */
	tagText: string | null;
	createdMs: number;
	/** The search text: written form, readings and glosses, NFKC and lower case. */
	text: string;
}

/** fold: how the search compares text (NFKC, lower case). */
export function fold(text: string): string {
	return text.normalize('NFKC').toLowerCase();
}

export interface RowInput {
	card: StudyCard;
	base: RowBase | null;
	schedule: RowSchedule | null;
	lastMs: number | null;
	lapses: number;
	reviews: number;
	buried: boolean;
}

/** makeRow: one row from its parts. */
export function makeRow({ card, base, schedule, lastMs, lapses, reviews, buried }: RowInput): BrowseRow {
	const written = card.written ?? base?.written ?? '';
	const readings = base?.readings ?? [];
	const glosses = base?.glosses ?? [];
	const dueMs = schedule === null ? null : Date.parse(schedule.due);
	const parts = [written];
	for (const r of readings) parts.push(r.value, r.plain);
	parts.push(...glosses);
	return {
		card,
		written,
		reading: readings[0]?.value ?? null,
		readings,
		glosses,
		levels: base?.levels ?? [],
		based: base !== null,
		schedule,
		dueMs: dueMs === null || Number.isNaN(dueMs) ? null : dueMs,
		lastMs,
		intervalDays: dueMs === null || lastMs === null || Number.isNaN(dueMs) ? null : Math.max(0, dueMs - lastMs) / DAY_MS,
		lapses,
		reviews,
		buried,
		suspended: isSuspended(card),
		tagText: card.tags !== undefined && card.tags.length > 0 ? card.tags.map((t) => t.toLowerCase()).join(' ') : null,
		createdMs: Date.parse(card.createdAt) || 0,
		text: fold(parts.join('\n'))
	};
}

/** rowBaseOf: what a row reads from an entry base (glosses and levels when the server sent them). */
export function rowBaseOf(base: EntryBase & { glosses?: string[]; levels?: { scheme: string; level: string }[] }): RowBase {
	return {
		written: base.written,
		readings: base.readings.map((r) => ({ value: r.value, plain: r.plain })),
		glosses: base.glosses ?? [],
		levels: (base.levels ?? []).map((l) => `${l.scheme}:${l.level}`)
	};
}

export interface RowsInput {
	cards: readonly StudyCard[];
	/** The decks data's facts per card (built once per load: cardFacts). */
	facts: ReadonlyMap<string, CardFacts>;
	/** The decks data's schedule index (reviewed cards only). */
	index: ReadonlyMap<string, RowSchedule | null>;
	bases: ReadonlyMap<number, RowBase>;
	buried: ReadonlySet<string>;
}

/** buildRows: every card's row, in the cards' order. */
export function buildRows({ cards, facts, index, bases, buried }: RowsInput): BrowseRow[] {
	return cards.map((card) => {
		const f = facts.get(card.id);
		return makeRow({
			card,
			base: bases.get(card.entryId) ?? null,
			schedule: index.get(card.id) ?? null,
			lastMs: f?.lastMs ?? null,
			lapses: f?.lapses ?? 0,
			reviews: f?.reviews ?? 0,
			buried: buried.has(card.id)
		});
	});
}

export { cardFacts };
