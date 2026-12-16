// The character map's numbers outside the map page: the same mastery
// pass the map runs (every glyph and variant scored once, a cell taking
// the best of its forms), reduced to the totals a summary tile shows.
// The map page itself keeps its own loading (it paints progressively);
// both go through mapSet, so the overview's donut counts the map's set.

import type { Session } from '#lib/context/session.svelte.ts';
import { fetchCharacters, type CharacterList } from '#lib/api/characters.ts';
import { fetchSchemeCharacters, getSchemes } from '#lib/api/schemes.ts';
import type { CharRow, Scheme } from '#lib/api/types.ts';
import { cellStates, masteryGlyphs, sectionStats, type SectionStats } from '#lib/studycore/charGroups.ts';
import { fillMissingWritten } from '#lib/studycore/entriesCache.ts';
import { masteryForChars } from '#lib/studycore/mastery.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import type { MasteryMapSettings } from '#lib/stats/mapGrading.ts';
import { mapSet, type MapSet } from '#lib/stats/mapSet.ts';

/** characterSummary counts the characters per mastery stage and those learned. */
export function characterSummary(
	chars: readonly CharRow[],
	cards: readonly StudyCard[],
	reviews: readonly ReviewEvent[],
	now: Date,
	w: readonly number[],
	clock: StudyClock
): SectionStats {
	const mastery = masteryForChars(masteryGlyphs(chars), cards, reviews, now, w, clock);
	return sectionStats(cellStates(chars, mastery));
}

export interface CharacterMapData {
	list: CharacterList;
	cards: StudyCard[];
	reviews: ReviewEvent[];
	/** The workspace's active FSRS weights. */
	w: readonly number[];
	/** The workspace's study clock (vacation days removed). */
	clock: StudyClock;
}

/**
 * loadCharacterMapData reads what the summary needs: the language's
 * character universe (fetchCharacters keeps it in memory for the
 * session, so a second home visit does not download ~13k rows again)
 * and the workspace's merged study data (the widgets' shared cache;
 * `force` reads it again).
 */
export async function loadCharacterMapData(
	session: Session,
	workspaceId: number,
	language: string,
	opts?: { force?: boolean }
): Promise<CharacterMapData> {
	const [list, data] = await Promise.all([
		fetchCharacters(session.caches.characters, language),
		loadStudyHistory(session.study, workspaceId, opts)
	]);
	return {
		list,
		cards: data.cards,
		reviews: data.reviews,
		w: activeWeights(data),
		clock: contextForData(session.zone, data, workspaceId).clock
	};
}

/**
 * withLegacyWritten fills the written snapshot of cards added before
 * cards carried one (entry lookups, cached per entry for the session),
 * as the map does. Cards that stay unresolved are counted.
 */
export async function withLegacyWritten(
	session: Session,
	cards: readonly StudyCard[]
): Promise<{ cards: StudyCard[]; unresolved: number }> {
	const filled = await fillMissingWritten(session.caches.written, cards);
	return { cards: filled, unresolved: filled.filter((card) => card.written === undefined).length };
}

export interface MapSetData extends CharacterMapData {
	schemes: Scheme[];
	set: MapSet;
}

/**
 * loadMapSet reads the map's set once (the overview's donut): the universe and the study data (loadCharacterMapData),
 * the installed level schemes (none when they cannot be read: the built-in groupings still work) and, for a pack
 * grading, its level members (held for the session).
 */
export async function loadMapSet(
	session: Session,
	workspaceId: number,
	language: string,
	settings: MasteryMapSettings,
	opts?: { force?: boolean }
): Promise<MapSetData> {
	const [base, schemes] = await Promise.all([
		loadCharacterMapData(session, workspaceId, language, opts),
		getSchemes(session.caches.schemeList).catch((): Scheme[] => [])
	]);
	let set = mapSet({ language, chars: base.list.chars, schemes, settings, members: null });
	if (set.scheme !== null) {
		const members = await fetchSchemeCharacters(session.caches.schemes, set.scheme.id);
		set = mapSet({ language, chars: base.list.chars, schemes, settings, members });
	}
	return { ...base, schemes, set };
}
