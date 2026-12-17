// Test helper: decodes one case of docs/contracts/milestones/reached.json into
// the inputs of reachedFromLog / reachedFromReplay. Not used by the app.

import type { CharRow } from '#lib/api/types.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { usesHan } from '#lib/languages/index.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import type { Run } from '#lib/studycore/vacation.ts';
import { studyDay, type StudyDay, type ZoneChange } from '#lib/time/studyDay.ts';
import { givenTimelines, type Timelines } from '#lib/weekly/replay.ts';
import { FAMILIES, enabledFamilies, type MilestoneFamily } from '../catalogue';
import type { Reached } from '../reached';
import type { LevelInput } from '../replayReached';

export interface ReachedCase {
	name: string;
	note: string;
	history: ZoneChange[];
	now: string;
	language: string;
	vacation: Run[];
	enabled: { flashcards: boolean; reader: boolean; journal: boolean; grammar?: boolean; practice?: boolean };
	reviews: { id: string; ts: string; payload: unknown }[];
	events: { id: string; ts: string; type: string; payload: unknown }[];
	cards: StudyCard[];
	decks: string[];
	timelines: Record<string, { ts: string; state: number; stability: number }[]>;
	chars: CharRow[] | null;
	levels: (LevelInput & { deckId: string })[];
	expect: { id: string; reachedAt: string; reachedDay: string }[];
}

export interface DecodedCase {
	day: StudyDay;
	now: number;
	families: Set<MilestoneFamily>;
	reviews: ReviewEvent[];
	events: StudyEvent[];
	cards: StudyCard[];
	deckIds: Set<string>;
	vacation: Run[];
	timelines: Timelines;
	chars: CharRow[] | null;
	levels: LevelInput[];
}

/**
 * The families before the full list's (contract 194): reached.json and the older unit tests cover these; the
 * full list's log families have their own fixture (achievements.json).
 */
export const CLASSIC_FAMILIES: ReadonlySet<MilestoneFamily> = new Set(
	FAMILIES.slice(
		0,
		FAMILIES.findIndex((f) => f.family === 'grammar-lessons')
	).map((f) => f.family)
);

/** classic: the families of a set that reached.json covers. */
export function classic(families: ReadonlySet<MilestoneFamily>): Set<MilestoneFamily> {
	return new Set([...families].filter((f) => CLASSIC_FAMILIES.has(f)));
}

/** decodeCase: the inputs of a case; `scope` the families its fixture file covers (the enabled ones are cut to it). */
export function decodeCase(c: ReachedCase, scope: ReadonlySet<string> = CLASSIC_FAMILIES): DecodedCase {
	const families = new Set(
		[...enabledFamilies({ ...c.enabled, han: usesHan(c.language) })].filter((f) => scope.has(f))
	);
	return {
		day: studyDay(c.history),
		now: Date.parse(c.now),
		families,
		reviews: c.reviews.map((r) => ({ ...r, workspaceId: 1, device: 'web', type: 'review' }) as ReviewEvent),
		events: c.events.map((e) => ({ ...e, workspaceId: 1, device: 'web' })),
		cards: c.cards,
		deckIds: new Set([GENERAL_DECK_ID, ...c.decks]),
		vacation: c.vacation,
		timelines: givenTimelines(c.timelines),
		chars: c.chars,
		levels: c.levels.map(({ packId, level, unit, entryIds, cells }) => ({
			packId,
			level,
			unit,
			entryIds: entryIds ?? [],
			...(cells === undefined ? {} : { cells })
		}))
	};
}

const SOURCE = new Map(FAMILIES.map((f) => [f.family, f.source]));

/** The expected ids of one source ('log' or 'replay'). */
export function expectedOf(c: ReachedCase, source: 'log' | 'replay'): ReachedCase['expect'] {
	return c.expect.filter((e) => SOURCE.get(e.id.slice(0, e.id.indexOf(':')) as MilestoneFamily) === source);
}

/** The fixture form of a result: RFC 3339 without milliseconds. */
export function asFixture(list: readonly Reached[]): ReachedCase['expect'] {
	return list.map((r) => ({
		id: r.id,
		reachedAt: new Date(r.at).toISOString().replace('.000Z', 'Z'),
		reachedDay: r.day
	}));
}
