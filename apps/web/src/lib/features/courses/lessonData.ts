// What a lesson loads besides the course (#222): the dictionary entries of its words, for their glosses (the worker
// keeps GET /api/entries/{id}, so the roadmap fetches the next units' entries while online, Ruling 9), and the
// character entries of a script lesson. A word whose entry cannot be read has no gloss: it is introduced, not asked.
// A test (#224) also loads the gap exercises of its grammar lessons and the learner's known index. A test tells a load
// that failed (offline, a server error: LoadReport) apart from content that is gone, so it never passes on nothing it
// could not load.

import type { CourseWord } from '#lib/api/courses.ts';
import type { CourseCache } from '#lib/context/caches.ts';
import { LOOKUP_HIDDEN_KEY } from '#lib/workspace/dictionaryPrefs.ts';
import { HIDDEN_DICTIONARIES_KEY } from '#lib/workspace/dictionaryVisibility.ts';
import { ApiError } from '#lib/api/client.ts';
import { getEntry } from '#lib/api/entries.ts';
import { getLanguage } from '#lib/i18n/index.ts';
import { search } from '#lib/api/search.ts';
import type { Entry, SearchHit } from '#lib/api/types.ts';
import { buildExercises, clozeParts } from '#lib/features/grammar/exercises.ts';
import { loadDisplayLesson, type DisplayLesson } from '#lib/features/grammar/lessonData.ts';
import { splitPoint } from '#lib/studycore/grammarRuns.ts';
import type { KnownIndex } from '#lib/studycore/known.ts';
import { historyKnownIndex } from '#lib/studycore/knownHistory.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import type { CourseLesson, CourseUnit } from '#lib/api/courses.ts';
import { fitsReading } from '#lib/entry/senseDisplay.ts';
import { grammarIn, shortGloss, type WordInfo } from './flow';
import type { GapItem } from './tests';

const CONCURRENCY = 4;

async function each<T>(items: readonly T[], run: (item: T) => Promise<void>): Promise<void> {
	let next = 0;
	const worker = async () => {
		while (next < items.length) await run(items[next++]);
	};
	await Promise.all(Array.from({ length: Math.min(CONCURRENCY, items.length) }, worker));
}

/** LoadReport: set to failed when something could not be loaded (offline, a server error) rather than being gone. */
export interface LoadReport {
	failed: boolean;
}

const gone = (err: unknown) => err instanceof ApiError && err.status === 404;

/**
 * courseGlosses: the glosses a workspace's lessons read this session (CourseCache.glosses), for loadWordInfo's `held`.
 * Each workspace has its own; they are dropped when the dictionary order they are read in (`order`, the effective
 * one: the stored order, else the default that puts the interface language's dictionaries first, which changes when
 * the installed dictionaries arrive) or the workspace's hidden settings (hidden, lookup hidden) differ from those
 * they were read under, whichever device changed them.
 */
export function courseGlosses(
	cache: Pick<CourseCache, 'glosses'>,
	workspace: { id: number; settings?: Record<string, unknown> },
	order: readonly number[]
): Map<number, string | null> {
	const s = workspace.settings ?? {};
	const stamp = JSON.stringify([order, s[HIDDEN_DICTIONARIES_KEY] ?? null, s[LOOKUP_HIDDEN_KEY] ?? null]);
	let held = cache.glosses.get(workspace.id);
	if (held === undefined || held.stamp !== stamp) {
		held = { stamp, byEntry: new Map() };
		cache.glosses.set(workspace.id, held);
	}
	return held.byEntry;
}

/** loadWordInfo: the words by key, in order, each with the short gloss of its entry, or the meaning the course names
 * for it (in `language`, the interface language, else English), whose entry it then does not read. Never rejects; an entry that
 * could not be loaded (not one that is gone) sets report.failed. `held` (the session's CourseCache.glosses) keeps the
 * glosses read this session, so a lesson opened again asks the server only for entries it has not read yet; a failed
 * read is never kept. */
export async function loadWordInfo(
	words: readonly CourseWord[],
	fetchEntry: (id: number) => Promise<Entry> = getEntry,
	report?: LoadReport,
	held?: Map<number, string | null>,
	order: readonly number[] = [],
	language: string = getLanguage()
): Promise<Map<string, WordInfo>> {
	const unique = [...new Map(words.map((w) => [w.key, w])).values()];
	const glosses = new Map<number, string | null>();
	const pinned = new Map<string, string | null>();
	const missing: number[] = [];
	for (const id of new Set(unique.filter((w) => w.meaning === undefined && !w.pin).map((w) => w.entryId))) {
		if (held?.has(id)) glosses.set(id, held.get(id) ?? null);
		else missing.push(id);
	}
	await each(missing, async (id) => {
		try {
			const gloss = shortGloss((await fetchEntry(id)).senses ?? [], order);
			glosses.set(id, gloss);
			held?.set(id, gloss);
		} catch (err) {
			glosses.set(id, null);
			if (gone(err)) held?.set(id, null);
			else if (report) report.failed = true;
		}
	});
	// A word pinned to a reading (Gehalt: das Gehalt, die Gehälter) glosses with that reading's first meaning.
	await each(
		unique.filter((w) => w.meaning === undefined && w.pin),
		async (w) => {
			try {
				pinned.set(w.key, pinnedGloss(await fetchEntry(w.entryId), w.pin ?? '', order));
			} catch (err) {
				pinned.set(w.key, null);
				if (!gone(err) && report) report.failed = true;
			}
		}
	);
	return new Map(
		unique.map((w) => [
			w.key,
			{
				key: w.key,
				form: w.form,
				reading: w.reading,
				taiwan: w.taiwan,
				bopomofo: w.bopomofo,
				entryId: w.entryId,
				gloss:
					w.meaning !== undefined
						? (w.meaning[language] ?? w.meaning.en)
						: w.pin
							? (pinned.get(w.key) ?? null)
							: (glosses.get(w.entryId) ?? null)
			}
		])
	);
}

/** pinnedGloss: the short gloss of an entry's senses of the pinned reading (all of them when none is of it). */
export function pinnedGloss(
	entry: Pick<Entry, 'senseGroups' | 'senses'>,
	pin: string,
	order: readonly number[] = []
): string | null {
	const groups = entry.senseGroups ?? [];
	const fit = groups.filter((g) => g.glosses.length > 0 && fitsReading(g, pin));
	if (fit.length === 0) return shortGloss(entry.senses ?? [], order);
	return shortGloss(
		fit.map((g) => ({ gloss: g.glosses[0], dictionaryId: g.dictionaryId })),
		order
	);
}

/** loadCharacterInfo: the character entries of a script lesson, found by search; a character without one is left out. */
export async function loadCharacterInfo(
	language: string,
	chars: readonly string[],
	searchFn: (lang: string, q: string, opts: { kind: string }) => Promise<SearchHit[]> = search,
	order: readonly number[] = []
): Promise<Map<string, WordInfo>> {
	const out = new Map<string, WordInfo>();
	await each(chars, async (char) => {
		try {
			const hit = (await searchFn(language, char, { kind: 'character' })).find(
				(h) => h.kind === 'character' && h.written === char
			);
			if (hit === undefined) return;
			out.set(char, {
				key: char,
				form: char,
				reading: hit.readings[0]?.value ?? '',
				entryId: hit.id,
				gloss: shortGloss(hit.glosses ?? [], order)
			});
		} catch {
			// Offline or not found: the character is shown without help.
		}
	});
	return new Map(chars.filter((c) => out.has(c)).map((c) => [c, out.get(c)!]));
}

/** loadGrammarItems: the fill-the-gap exercises of each grammar point's lesson, by point; a point whose lesson is
 * missing or cannot load gives none. Never rejects; a lesson that could not be loaded (not one that is gone) sets
 * report.failed. */
export async function loadGrammarItems(
	points: readonly string[],
	load: (pack: string, id: string) => Promise<DisplayLesson | null> = loadDisplayLesson,
	report?: LoadReport
): Promise<Map<string, GapItem[]>> {
	const out = new Map<string, GapItem[]>();
	await each([...new Set(points)], async (point) => {
		const ids = splitPoint(point);
		if (ids === null) return;
		try {
			const data = await load(ids.packId, ids.lessonId);
			if (data === null) return;
			const items: GapItem[] = [];
			for (const ex of buildExercises(data.lesson, data.lesson.id)) {
				if (ex.kind !== 'cloze') continue;
				const parts = clozeParts(ex.example.text, ex.example.focus);
				if (parts === null) continue;
				items.push({
					id: ex.example.id,
					before: parts.before,
					after: parts.after,
					answer: ex.example.focus,
					choices: ex.choices,
					translation: ex.example.translation || null,
					title: data.lesson.title
				});
			}
			if (items.length > 0) out.set(point, items);
		} catch (err) {
			// Offline or gone: the test has no questions on this point.
			if (report && !gone(err)) report.failed = true;
		}
	});
	return new Map(points.filter((p) => out.has(p)).map((p) => [p, out.get(p)!]));
}

/**
 * courseKnownIndex: the shared known predicate's index (lib/studycore/known.ts) over a workspace's history: its live
 * vocab cards scored by their replayed schedules and its known marks — the level check's index, built from the study
 * core alone (the courses feature never imports the flashcards feature).
 */
export function courseKnownIndex(
	history: Pick<StudyHistory, 'cards' | 'reviews' | 'known' | 'fsrs'>,
	clock: StudyClock
): KnownIndex {
	return historyKnownIndex(history, clock);
}

/**
 * testGrammarPoints: for each grammar point a test's units name, the point of the lesson the grammar step shows
 * (grammarIn: the workspace's explanation `languages`, #766); points whose lesson is not installed are left out.
 */
export function testGrammarPoints(units: readonly Pick<CourseUnit, 'lessons'>[], languages: readonly string[]) {
	const shownOf = new Map<string, string>();
	for (const u of units)
		for (const l of u.lessons) {
			if (l.kind !== 'grammar') continue;
			const shown = grammarIn(l, languages, l.explained);
			if (shown.available) shownOf.set(l.point, shown.point);
		}
	return shownOf;
}

/** shownPoint: the pack and lesson a grammar lesson's step shows (grammarIn), null when none is installed or the lesson
 * is not a grammar lesson. */
export function shownPoint(lesson: CourseLesson, languages: readonly string[]) {
	if (lesson.kind !== 'grammar') return null;
	const shown = grammarIn(lesson, languages, lesson.explained);
	return shown.available ? splitPoint(shown.point) : null;
}

/** fileUnderNamed: the items loaded by shown point, filed under the named points; an item of another pack says so. */
export function fileUnderNamed(
	shownOf: ReadonlyMap<string, string>,
	byShown: ReadonlyMap<string, GapItem[]>
): Map<string, GapItem[]> {
	const out = new Map<string, GapItem[]>();
	for (const [named, shown] of shownOf) {
		const items = byShown.get(shown);
		if (items) out.set(named, named === shown ? items : items.map((i) => ({ ...i, from: shown })));
	}
	return out;
}
