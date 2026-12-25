// New words in hands-free listening: a few words the learner has not met yet, introduced in the session and left as
// new cards once heard. They come from the workspace's course, the next words of its path the learner has neither met,
// marked known nor carded, else from the language's Starter set, in its order. The card goes to the deck the course
// or the Starter set would put it in, so the course and Starter mode find it there (planAddToDeck: a word that has a
// card by then joins the deck, nothing is added twice).

import type { Course } from '#lib/api/courses.ts';
import { starterSet, starterSets, type StarterSetEntry } from '#lib/api/starter.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { pushStudy, replanned } from '#lib/studycore/commands/write.ts';
import { loadRawStudyData, loadStudyHistory } from '#lib/studycore/data.ts';
import { courseDeckId } from '#lib/features/courses/cards.ts';
import { workspaceCourse } from '#lib/features/courses/courseData.ts';
import { courseState } from '#lib/features/courses/progress.ts';
import { titleText } from '#lib/features/courses/roadmap.ts';
import type { DeckSettings } from '#lib/studycore/deckSettings.ts';
import type { Deck, StudyCard } from '#lib/studycore/types.ts';
import { addPlanRows, planAddToDeck, type AddPlan } from '../decks/addToDeck';
import { starterSetTarget } from '../decks/starterSet';
import type { NewWord } from './playlist';

/** What rules a word out: the entries that have a vocab card and the ones marked known. */
interface Taken {
	carded: ReadonlySet<number>;
	known: ReadonlySet<number>;
}

function takenOf(cards: readonly Pick<StudyCard, 'kind' | 'entryId'>[], known: readonly number[] | undefined): Taken {
	return {
		carded: new Set(cards.filter((c) => c.kind === 'vocab').map((c) => c.entryId)),
		known: new Set(known ?? [])
	};
}

/**
 * courseNewWords: the course's next words in path order (section, unit, word), each once: not met in a lesson, not
 * marked known (nor among a skipped unit's words), and without a vocab card. At most max.
 */
export function courseNewWords(
	course: Course,
	state: { met: readonly string[]; known: readonly string[] },
	taken: Taken,
	max: number
): NewWord[] {
	const deck = { id: courseDeckId(course.id), name: titleText(course.title, 'en'), source: 'course' as const };
	const metKeys = new Set([...state.met, ...state.known]);
	const words = course.sections.flatMap((section) => section.units.flatMap((unit) => unit.words));
	// An entry met under one key (or two words of one entry) is never new under another.
	const seen = new Set(words.filter((word) => metKeys.has(word.key)).map((word) => word.entryId));
	const out: NewWord[] = [];
	for (const word of words) {
		if (out.length >= max) break;
		if (seen.has(word.entryId)) continue;
		seen.add(word.entryId);
		if (taken.carded.has(word.entryId) || taken.known.has(word.entryId)) continue;
		out.push({ entryId: word.entryId, written: word.form, ...(word.pin ? { pin: word.pin } : {}), deck });
	}
	return out;
}

/** starterNewWords: the Starter set's words in its order, without a vocab card and not marked known. At most max. */
export function starterNewWords(
	set: { language: string; name: string; entries: readonly StarterSetEntry[] },
	taken: Taken,
	max: number
): NewWord[] {
	const deck = { ...starterSetTarget(set), source: 'starter' as const };
	const out: NewWord[] = [];
	const seen = new Set<number>();
	for (const entry of set.entries) {
		if (out.length >= max) break;
		if (seen.has(entry.id) || taken.carded.has(entry.id) || taken.known.has(entry.id)) continue;
		seen.add(entry.id);
		const pin = entry.reading?.trim();
		out.push({
			entryId: entry.id,
			written: entry.written,
			...(pin ? { pin } : {}),
			// A character entry gets no sentence or tone companions, as when the whole set is added.
			...(entry.kind === 'character' ? { entryKind: 'character' as const } : {}),
			deck
		});
	}
	return out;
}

/**
 * loadNewWords: up to max new words for the workspace, from its course, else from its language's Starter set; none
 * when neither has a word left or neither can be read: listening then plays the reviewed words alone. Read apart from
 * the reviewed words, so a slow course or set never holds the page.
 */
export async function loadNewWords(
	session: Session,
	workspace: { id: number; language: string },
	max: number
): Promise<NewWord[]> {
	if (max <= 0) return [];
	const history = await loadStudyHistory(session.study, workspace.id, {});
	const taken = takenOf(history.cards, history.known);
	const course = await workspaceCourse(session, workspace);
	if (course !== null) {
		const words = courseNewWords(course, courseState(course, history), taken, max);
		if (words.length > 0) return words;
	}
	try {
		const sets = await starterSets();
		const info = sets.find((s) => s.language === workspace.language);
		if (info === undefined) return [];
		const set = await starterSet(info.id);
		return starterNewWords({ ...set, entries: Array.isArray(set.entries) ? set.entries : [] }, taken, max);
	} catch {
		return [];
	}
}

/**
 * planNewWordCard: the rows that leave a heard new word as a new card in its deck (the deck made when missing),
 * pinned to its reading. A word that has a card by now joins the deck; one marked known meanwhile is left out. A
 * Starter deck made here studies its new cards in the set's order, as when the whole set is added; a course deck
 * keeps the default, as when a lesson makes it.
 */
export function planNewWordCard(
	raw: {
		decks: readonly Deck[];
		cards: readonly StudyCard[];
		unreadable?: ReadonlySet<string>;
		deckSettings?: Record<string, DeckSettings>;
	},
	known: readonly number[] | undefined,
	word: NewWord,
	now: Date
): AddPlan {
	const existingDeck = raw.decks.find((d) => d.id === word.deck.id) ?? null;
	return planAddToDeck({
		items: [
			{
				entryId: word.entryId,
				written: word.written,
				...(word.pin ? { reading: word.pin } : {}),
				...(word.entryKind ? { entryKind: word.entryKind } : {})
			}
		],
		target: { id: word.deck.id, name: existingDeck?.name ?? word.deck.name },
		existingDeck,
		rawCards: raw.cards,
		...(raw.unreadable ? { unreadable: raw.unreadable } : {}),
		now,
		exclude: new Set(known ?? []),
		...(word.deck.source === 'starter'
			? {
					settings: {
						newOrder: { by: 'added' as const },
						exists: raw.deckSettings?.[word.deck.id] !== undefined
					}
				}
			: {})
	});
}

/** addNewWordCard writes planNewWordCard's rows; offline they wait in the outbox, like a word added from its page. */
export async function addNewWordCard(session: Session, workspaceId: number, word: NewWord): Promise<void> {
	await replanned(session.study, workspaceId, async ({ data }) => {
		const raw = await loadRawStudyData(session.study, workspaceId);
		const plan = planNewWordCard(raw, data.known, word, new Date());
		const rows = addPlanRows(plan, raw);
		if (rows.length > 0) await pushStudy(session.study, workspaceId, rows, { offline: 'add' });
	});
}
