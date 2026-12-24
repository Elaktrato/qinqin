import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import type { Entry, SearchHit } from '#lib/api/types.ts';
import type { DisplayLesson } from '#lib/features/grammar/lessonData.ts';
import { CourseCache } from '#lib/context/caches.ts';
import {
	courseGlosses,
	courseKnownIndex,
	loadCharacterInfo,
	loadGrammarItems,
	fileUnderNamed,
	testGrammarPoints,
	loadWordInfo
} from './lessonData';
import { history } from '#lib/testing/study.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { word } from './testing/course';

const entry = (id: number, gloss: string): Entry => ({ id, senses: gloss ? [{ gloss }] : [] }) as unknown as Entry;

describe('lesson data (#222)', () => {
	it('loadWordInfo: each word with the short gloss of its entry; a failed or empty entry has none', async () => {
		const fetchEntry = vi.fn(async (id: number) => {
			if (id === 2) throw new TypeError('offline');
			return entry(id, id === 3 ? '' : 'hello; hi');
		});
		const info = await loadWordInfo([word('a', 1, 'ā'), word('b', 2), word('c', 3), word('a', 1, 'ā')], fetchEntry);
		expect([...info.values()]).toEqual([
			{ key: 'a', form: 'a', reading: 'ā', taiwan: '', bopomofo: '', entryId: 1, gloss: 'hello' },
			{ key: 'b', form: 'b', reading: '', taiwan: '', bopomofo: '', entryId: 2, gloss: null },
			{ key: 'c', form: 'c', reading: '', taiwan: '', bopomofo: '', entryId: 3, gloss: null }
		]);
		expect(fetchEntry).toHaveBeenCalledTimes(3);
	});

	it('loadWordInfo: a word the course names a meaning for shows it, in the interface language or English, and its entry is not read', async () => {
		const fetchEntry = vi.fn(async (id: number) => entry(id, 'anger; fury'));
		const yak = { ...word('yak', 8), meaning: { en: 'medicine', de: 'Medizin' } };
		const de = await loadWordInfo([yak, word('b', 2)], fetchEntry, undefined, undefined, [], 'de');
		expect(de.get('yak')?.gloss).toBe('Medizin');
		expect(de.get('b')?.gloss).toBe('anger');
		expect(fetchEntry).toHaveBeenCalledTimes(1);
		const ja = await loadWordInfo([yak], fetchEntry, undefined, undefined, [], 'ja');
		expect(ja.get('yak')?.gloss).toBe('medicine');
	});

	it("loadWordInfo: a word pinned to a reading glosses with that reading's first meaning (Gehalt: salary)", async () => {
		const gehalt = {
			id: 9,
			senses: [{ gloss: 'content' }, { gloss: 'salary' }],
			senseGroups: [
				{ dictionaryId: 1, glosses: ['content'], tags: ['reading:der Gehalt, die Gehalte'] },
				{ dictionaryId: 1, glosses: ['salary'], tags: ['reading:das Gehalt, die Gehälter'] }
			]
		} as unknown as Entry;
		const pinned = { ...word('Gehalt', 9), pin: 'das Gehalt, die Gehälter' };
		const info = await loadWordInfo([pinned], async () => gehalt);
		expect(info.get('Gehalt')?.gloss).toBe('salary');
		const plain = await loadWordInfo([word('Gehalt', 9)], async () => gehalt);
		expect(plain.get('Gehalt')?.gloss).toBe('content');
	});

	it('loadWordInfo reports a failed load (offline, server error), but not an entry that is gone (404)', async () => {
		const offline = { failed: false };
		await loadWordInfo(
			[word('a', 1), word('b', 2)],
			async (id) => {
				if (id === 2) throw new TypeError('offline');
				return entry(id, 'hi');
			},
			offline
		);
		expect(offline.failed).toBe(true);
		const gone = { failed: false };
		const info = await loadWordInfo(
			[word('a', 1)],
			async () => {
				throw new ApiError(404, '{"error":"not_found","message":"no entry"}');
			},
			gone
		);
		expect(gone.failed).toBe(false);
		expect(info.get('a')?.gloss).toBeNull();
	});

	it('loadWordInfo keeps what it read in `held`: read again, only new entries are asked for; a failure is not kept', async () => {
		const held = new Map<number, string | null>();
		const fetchEntry = vi.fn(async (id: number) => {
			if (id === 2) throw new TypeError('offline');
			if (id === 4) throw new ApiError(404, '{"error":"not_found","message":"no entry"}');
			return entry(id, 'hello; hi');
		});
		await loadWordInfo([word('a', 1), word('b', 2), word('d', 4)], fetchEntry, undefined, held);
		expect(fetchEntry).toHaveBeenCalledTimes(3);
		expect([...held.entries()]).toEqual([
			[1, 'hello'],
			[4, null]
		]);
		fetchEntry.mockClear();
		const report = { failed: false };
		const info = await loadWordInfo(
			[word('a', 1), word('b', 2), word('c', 3), word('d', 4)],
			fetchEntry,
			report,
			held
		);
		expect(fetchEntry.mock.calls.map(([id]) => id)).toEqual([2, 3]);
		expect(report.failed).toBe(true);
		expect([...info.values()].map((w) => w.gloss)).toEqual(['hello', null, 'hello', null]);
	});

	it('courseGlosses: each workspace has its own; changed dictionary settings or an edited entry drop them', async () => {
		const cache = new CourseCache();
		// The effective order of a workspace here: its stored one.
		const glossesOf = (c: CourseCache, w: { id: number; settings: Record<string, unknown> }) =>
			courseGlosses(c, w, (w.settings.dictionaryOrder as number[] | undefined) ?? []);
		const a = { id: 1, settings: { dictionaryOrder: [3, 2] } };
		const b = { id: 2, settings: { dictionaryOrder: [2, 3] } };
		await loadWordInfo([word('a', 1)], async (id) => entry(id, 'from A'), undefined, glossesOf(cache, a));
		// Workspace B (same language, another dictionary order) does not see A's gloss: it asks the server.
		const fetchB = vi.fn(async (id: number) => entry(id, 'from B'));
		expect((await loadWordInfo([word('a', 1)], fetchB, undefined, glossesOf(cache, b))).get('a')?.gloss).toBe(
			'from B'
		);
		expect(fetchB).toHaveBeenCalledTimes(1);
		expect(glossesOf(cache, a).get(1)).toBe('from A');
		// A's settings as they were keep its glosses; a new order, a hidden dictionary or a lookup-hidden one drops them.
		expect(glossesOf(cache, { id: 1, settings: { dictionaryOrder: [3, 2], theme: 'night' } }).get(1)).toBe(
			'from A'
		);
		expect(glossesOf(cache, { id: 1, settings: { dictionaryOrder: [2, 3] } }).size).toBe(0);
		glossesOf(cache, b).set(5, 'kept');
		expect(glossesOf(cache, { id: 2, settings: { ...b.settings, hiddenDictionaries: [3] } }).size).toBe(0);
		const c = { id: 3, settings: {} };
		glossesOf(cache, c).set(5, 'kept');
		expect(glossesOf(cache, { id: 3, settings: { lookupHiddenDictionaries: [2] } }).size).toBe(0);
		// An edited entry is dropped in every workspace; forgetting all empties the cache.
		glossesOf(cache, a).set(1, 'x');
		glossesOf(cache, a).set(2, 'y');
		glossesOf(cache, b).set(1, 'z');
		cache.forgetGlosses([1]);
		expect([...glossesOf(cache, a).keys()]).toEqual([2]);
		expect(glossesOf(cache, b).has(1)).toBe(false);
		// The same settings in another effective order (the installed dictionaries arrived: the interface language's
		// first) drop them too, so a deep link never keeps the glosses it read before the list was in.
		courseGlosses(cache, c, []).set(6, 'english');
		expect(courseGlosses(cache, c, []).get(6)).toBe('english');
		expect(courseGlosses(cache, c, [2, 1]).size).toBe(0);
		cache.forgetGlosses();
		expect(cache.glosses.size).toBe(0);
	});

	it('loadCharacterInfo: the character entry a search finds, with its first reading and gloss; none when absent', async () => {
		const hit = {
			id: 9,
			kind: 'character',
			written: '好',
			readings: [{ type: 'pinyin', value: 'hǎo', plain: 'hao', ord: 0 }],
			glosses: [{ dictionaryId: 1, gloss: 'good; well' }]
		} as unknown as SearchHit;
		const searchFn = vi.fn(async (_lang: string, q: string) =>
			q === '好' ? [{ ...hit, written: '好好', kind: 'word' } as SearchHit, hit] : []
		);
		const info = await loadCharacterInfo('zh', ['好', '谢'], searchFn);
		expect([...info.entries()]).toEqual([
			['好', { key: '好', form: '好', reading: 'hǎo', entryId: 9, gloss: 'good' }]
		]);
		expect(searchFn).toHaveBeenCalledWith('zh', '好', { kind: 'character' });
	});

	it('loadGrammarItems: the gap exercises of each available point; a missing or failing lesson gives none', async () => {
		const lesson = {
			id: 'shi',
			examples: [
				{
					id: 'e1',
					text: '我是学生。',
					reading: '',
					translation: 'I am a student.',
					focus: '是',
					distractors: ['有', '在']
				},
				{ id: 'e2', text: '他很好。', reading: '', translation: 'He is well.', focus: '', distractors: [] }
			]
		};
		const load = vi.fn(async (pack: string, id: string) => {
			if (id === 'gone') return null;
			if (id === 'boom') throw new TypeError('offline');
			return { lesson, view: { pack: { language: 'zh' } }, textLang: 'zh-Hans' } as unknown as DisplayLesson;
		});
		const items = await loadGrammarItems(['g:shi', 'g:gone', 'g:boom', 'bad'], load);
		expect([...items.keys()]).toEqual(['g:shi']);
		const [item] = items.get('g:shi')!;
		expect(item).toMatchObject({
			id: 'e1',
			before: '我',
			after: '学生。',
			answer: '是',
			translation: 'I am a student.'
		});
		expect([...item.choices].sort()).toEqual(['在', '是', '有']);
		expect(load).toHaveBeenCalledTimes(3);
		const report = { failed: false };
		await loadGrammarItems(['g:shi', 'g:gone'], load, report);
		expect(report.failed).toBe(false);
		await loadGrammarItems(['g:boom'], load, report);
		expect(report.failed).toBe(true);
	});

	it('testGrammarPoints + fileUnderNamed: items of the lesson in the explanation language, filed under the named point (#766)', async () => {
		const lesson = (translation: string) => ({
			id: 'a1-sein',
			examples: [
				{
					id: 'e1',
					text: 'Ich bin müde.',
					reading: '',
					translation,
					focus: 'bin',
					distractors: ['bist', 'ist']
				}
			]
		});
		const load = vi.fn(
			async (pack: string) =>
				({
					lesson: lesson(pack === 'de-grammar-en' ? "I'm tired." : 'Umorna sam.'),
					view: { pack: { language: 'de' } },
					textLang: 'de'
				}) as unknown as DisplayLesson
		);
		const units = [
			{
				lessons: [
					{
						id: 'grammar-a1-sein',
						kind: 'grammar' as const,
						point: 'de-grammar-hr:a1-sein',
						available: true,
						explained: 'hr',
						in: { en: { point: 'de-grammar-en:a1-sein', available: true } }
					}
				]
			}
		];
		const pick = async (languages: string[]) => {
			const shownOf = testGrammarPoints(units, languages);
			return fileUnderNamed(shownOf, await loadGrammarItems([...shownOf.values()], load));
		};
		const en = await pick(['en']);
		expect(en.get('de-grammar-hr:a1-sein')?.[0]).toMatchObject({
			translation: "I'm tired.",
			from: 'de-grammar-en:a1-sein'
		});
		const hr = await pick(['hr', 'en']);
		expect(hr.get('de-grammar-hr:a1-sein')?.[0]).toMatchObject({ translation: 'Umorna sam.' });
		expect(hr.get('de-grammar-hr:a1-sein')?.[0]?.from).toBeUndefined();
	});

	it('courseKnownIndex: the shared predicate index over the history (marks, carded words)', () => {
		const index = courseKnownIndex(
			history({
				known: [5],
				cards: [{ id: 'c1', kind: 'vocab', entryId: 6, deckIds: [], createdAt: '' }] as never
			}),
			IDENTITY_CLOCK
		);
		expect(index.marks.has(5)).toBe(true);
		expect(index.carded.has(6)).toBe(true);
	});
});
