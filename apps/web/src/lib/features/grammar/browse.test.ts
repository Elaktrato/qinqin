import { describe, expect, it } from 'vitest';
import { browseView, orderPacks, pointGlyph, shortLevelName, topicsOf } from './browse';
import type { PackInfo, Progress } from './types';

const pack: PackInfo = {
	packId: 'p',
	name: 'Pack',
	version: '1',
	language: 'zh',
	license: 'CC0-1.0',
	attribution: 'me',
	notice: '',
	levels: [
		{ id: 'l1', name: 'Part 1', schemeLevels: [{ scheme: 'hsk-words', level: 'HSK 1' }] },
		{ id: 'l2', name: 'Part 2', schemeLevels: [] }
	],
	lessons: [
		{ id: 'a', level: 'l1', title: 'A', summary: '', examples: 4 },
		{ id: 'b', level: 'l2', title: 'B', summary: '', examples: 4 }
	]
};
const done: Progress = { completedAt: '2026-01-01T00:00:00Z', best: 3, total: 8, runs: 1 };
const rowsOf = (v: ReturnType<typeof browseView>) => v.levels.flatMap((l) => l.groups.flatMap((g) => g.lessons));

describe('browseView', () => {
	// Ruling (#198): every installed pack shows; the pack's old plugin state is not read.
	it('shows every installed pack', () => {
		const v = browseView([pack], [], new Map());
		expect(v.levels.flatMap((l) => l.groups.map((g) => g.packId))).toEqual(['p', 'p']);
		expect(v.credits.map((c) => c.packId)).toEqual(['p']);
	});
	it('shows nothing for no packs', () => {
		expect(browseView([], [], new Map())).toEqual({ levels: [], credits: [] });
	});
	it('attaches progress and drops orphan rows', () => {
		const progress = new Map([
			['p:a', done],
			['p:gone', done]
		]);
		const rows = rowsOf(browseView([pack], [], progress));
		expect(rows.map((r) => r.progress)).toEqual([done, null]);
		expect(rows).toHaveLength(2);
	});
	it('shows a badge only when the scheme pack and level exist', () => {
		expect(browseView([pack], [], new Map()).levels[0].badges).toEqual([]);
		const wrongLevel = browseView([pack], [{ packId: 'hsk-words', levels: [{ name: 'HSK 2' }] }], new Map());
		expect(wrongLevel.levels[0].badges).toEqual([]);
		const withScheme = browseView([pack], [{ packId: 'hsk-words', levels: [{ name: 'HSK 1' }] }], new Map());
		expect(withScheme.levels.map((l) => l.badges)).toEqual([['≈ HSK 1'], []]);
	});
	it('keeps credits and omits empty levels', () => {
		const v = browseView([{ ...pack, lessons: [pack.lessons![0]] }], [], new Map());
		expect(v.levels.map((l) => l.id)).toEqual(['l1']);
		expect(v.credits).toEqual([
			{ packId: 'p', packName: 'Pack', license: 'CC0-1.0', attribution: 'me', version: '1' }
		]);
	});
	it('groups a full seven-level pack of 350 lessons', () => {
		const names = ['HSK 1', 'HSK 2', 'HSK 3', 'HSK 4', 'HSK 5', 'HSK 6', 'HSK 7–9'];
		const full: PackInfo = {
			...pack,
			packId: 'zh-grammar',
			levels: names.map((name, i) => ({
				id: `hsk-${i + 1}`,
				name: `Level ${i + 1}`,
				schemeLevels: [{ scheme: 'hsk-words', level: name }]
			})),
			lessons: names.flatMap((_, i) =>
				Array.from({ length: 50 }, (_, j) => ({
					id: `l${i + 1}-${j}`,
					level: `hsk-${i + 1}`,
					title: `Lesson ${j}`,
					summary: '',
					examples: 5
				}))
			)
		};
		const v = browseView([full], [{ packId: 'hsk-words', levels: names.map((name) => ({ name })) }], new Map());
		expect(v.levels).toHaveLength(7);
		expect(rowsOf(v)).toHaveLength(350);
		expect(v.levels[0].badges).toEqual(['≈ HSK 1']);
		expect(v.levels[6].badges).toEqual(['≈ HSK 7–9']);
	});
	it('gives each learned lesson its review status at now (#181)', () => {
		const state = {
			point: 'p:a',
			learnedAt: '2026-01-01T00:00:00Z',
			reviews: 1,
			lastReviewed: '2026-01-02T00:00:00Z',
			firstReviewAt: 0,
			due: '2026-01-03T00:00:00Z',
			stability: 1,
			difficulty: 5,
			state: 2
		};
		const [a, b] = rowsOf(
			browseView([pack], [], new Map(), new Map([['p:a', state]]), Date.parse('2026-01-04T00:00:00Z'))
		);
		expect(a.review).toEqual({
			due: true,
			dueAt: '2026-01-03T00:00:00Z',
			lastReviewed: '2026-01-02T00:00:00Z',
			learnedAt: '2026-01-01T00:00:00Z'
		});
		expect(b.review).toBeNull();
	});
});

// OpenJLPT plan, Task B: two packs of a language as one list per level.
describe('browseView with a second pack that names the first (sameAs)', () => {
	const own: PackInfo = {
		...pack,
		packId: 'ja-grammar',
		name: 'Own lessons',
		language: 'ja',
		levels: [
			{ id: 'n5', name: 'Level N5 · First sentences', schemeLevels: [] },
			{ id: 'n4', name: 'Level N4 · Everyday', schemeLevels: [] }
		],
		lessons: [
			{ id: 'n5-mashou', level: 'n5', title: 'ましょう', summary: '', examples: 6 },
			{ id: 'n5-wa-ga', level: 'n5', title: 'は and が', summary: '', examples: 6 },
			{ id: 'n4-deshou', level: 'n4', title: 'でしょう', summary: '', examples: 6 }
		]
	};
	// Its id sorts first, as a pack id may: the pack order still puts it second.
	const other: PackInfo = {
		...pack,
		packId: 'aa-points',
		name: 'More points',
		language: 'ja',
		license: 'CC-BY-SA-4.0',
		levels: [
			{ id: 'n5', name: 'N5', schemeLevels: [] },
			{ id: 'n4', name: 'N4', schemeLevels: [] },
			{ id: 'n3', name: 'N3', schemeLevels: [] }
		],
		lessons: [
			{
				id: 'mashou',
				level: 'n5',
				title: '〜ましょう',
				summary: '',
				examples: 3,
				sameAs: ['ja-grammar:n5-mashou']
			},
			{
				id: 'masen-ka',
				level: 'n5',
				title: '〜ませんか',
				summary: '',
				examples: 3,
				sameAs: ['ja-grammar:n5-mashou']
			},
			{
				id: 'deshou',
				level: 'n5',
				title: '〜でしょう',
				summary: '',
				examples: 3,
				sameAs: ['ja-grammar:n4-deshou']
			},
			{ id: 'ya', level: 'n5', title: '〜や', summary: '', examples: 3 },
			{ id: 'gone', level: 'n4', title: '〜x', summary: '', examples: 3, sameAs: ['ja-grammar:nope'] },
			{ id: 'n3-only', level: 'n3', title: '〜わけ', summary: '', examples: 3 }
		]
	};

	it('puts the pack that is named first', () => {
		expect(orderPacks([other, own]).map((p) => p.packId)).toEqual(['ja-grammar', 'aa-points']);
		expect(orderPacks([own, pack]).map((p) => p.packId)).toEqual(['ja-grammar', 'p']);
	});

	it('merges levels by id, the first pack naming them', () => {
		const v = browseView([other, own], [], new Map());
		expect(v.levels.map((l) => [l.id, l.name])).toEqual([
			['n5', 'Level N5 · First sentences'],
			['n4', 'Level N4 · Everyday'],
			['n3', 'N3']
		]);
		expect(v.levels[0].groups.map((g) => g.packId)).toEqual(['ja-grammar', 'aa-points']);
		expect(v.levels[2].groups.map((g) => g.packId)).toEqual(['aa-points']);
		expect(v.credits.map((c) => c.packId)).toEqual(['ja-grammar', 'aa-points']);
	});

	it('shows a same-level point inside its row, with its own progress', () => {
		const v = browseView([other, own], [], new Map([['aa-points:masen-ka', done]]));
		const [ownN5, otherN5] = v.levels[0].groups;
		const mashou = ownN5.lessons.find((r) => r.id === 'n5-mashou')!;
		expect(mashou.also.map((a) => [a.id, a.packId, a.packName])).toEqual([
			['mashou', 'aa-points', 'More points'],
			['masen-ka', 'aa-points', 'More points']
		]);
		expect(mashou.also[1].progress).toEqual(done);
		expect(otherN5.lessons.map((r) => r.id)).toEqual(['deshou', 'ya']);
	});

	it('keeps a point of another level as a row that names the lesson', () => {
		const v = browseView([other, own], [], new Map());
		const deshou = v.levels[0].groups[1].lessons.find((r) => r.id === 'deshou')!;
		expect(deshou.samePoint).toEqual({ title: 'でしょう', level: 'Level N4 · Everyday' });
		const ya = v.levels[0].groups[1].lessons.find((r) => r.id === 'ya')!;
		expect(ya.samePoint).toBeNull();
		// A target that is not installed: a plain row.
		const gone = v.levels[1].groups[1].lessons.find((r) => r.id === 'gone')!;
		expect(gone.samePoint).toBeNull();
	});

	it('shows every point as a row when the named pack is not installed', () => {
		const v = browseView([other], [], new Map());
		expect(rowsOf(v).map((r) => r.id)).toEqual(['mashou', 'masen-ka', 'deshou', 'ya', 'gone', 'n3-only']);
		expect(rowsOf(v).every((r) => r.also.length === 0 && r.samePoint === null)).toBe(true);
	});
});

describe('the topic filter (#373)', () => {
	// The server serves a point's tags with those of the points it shares (sameAs), so qinqin's own lesson carries
	// the tags of the OpenJLPT points nested in it.
	const own: PackInfo = {
		...pack,
		packId: 'ja-grammar',
		name: 'Own lessons',
		language: 'ja',
		levels: [{ id: 'n5', name: 'Level N5', schemeLevels: [] }],
		lessons: [
			{
				id: 'n5-mashou',
				level: 'n5',
				title: 'ましょう',
				summary: '',
				examples: 6,
				tags: ['suggestion', 'invitation']
			},
			{ id: 'n5-wa-ga', level: 'n5', title: 'は and が', summary: '', examples: 6 }
		]
	};
	const other: PackInfo = {
		...pack,
		packId: 'ja-grammar-openjlpt',
		name: 'OpenJLPT',
		language: 'ja',
		levels: [
			{ id: 'n5', name: 'N5', schemeLevels: [] },
			{ id: 'n3', name: 'N3', schemeLevels: [] }
		],
		lessons: [
			{
				id: 'mashou',
				level: 'n5',
				title: '〜ましょう',
				summary: '',
				examples: 3,
				sameAs: ['ja-grammar:n5-mashou'],
				tags: ['suggestion', 'invitation']
			},
			{ id: 'ya', level: 'n5', title: '〜や', summary: '', examples: 3, tags: ['example', 'particle'] },
			{ id: 'wake', level: 'n3', title: '〜わけ', summary: '', examples: 3, tags: ['reason'] }
		]
	};

	it('lists the topics the installed lessons carry, each once', () => {
		expect(topicsOf([other, own])).toEqual(['example', 'invitation', 'particle', 'reason', 'suggestion']);
		expect(topicsOf([pack])).toEqual([]);
	});

	it('keeps only the rows of the topic, nested points with their row, and drops empty levels', () => {
		const v = browseView([other, own], [], new Map(), new Map(), 0, 'invitation');
		expect(v.levels.map((l) => l.id)).toEqual(['n5']);
		expect(rowsOf(v).map((r) => r.id)).toEqual(['n5-mashou']);
		expect(rowsOf(v)[0].also.map((a) => a.id)).toEqual(['mashou']);
		const reason = browseView([other, own], [], new Map(), new Map(), 0, 'reason');
		expect(reason.levels.map((l) => [l.id, l.groups.map((g) => g.packId)])).toEqual([
			['n3', ['ja-grammar-openjlpt']]
		]);
		// No topic: every row; the credits never change.
		expect(rowsOf(browseView([other, own], [], new Map(), new Map(), 0, '')).map((r) => r.id)).toEqual([
			'n5-mashou',
			'n5-wa-ga',
			'ya',
			'wake'
		]);
		expect(reason.credits.map((c) => c.packId)).toEqual(['ja-grammar', 'ja-grammar-openjlpt']);
	});
});

describe('shortLevelName', () => {
	it('drops the subtitle', () => {
		expect(shortLevelName('Level N5 · First sentences')).toBe('Level N5');
		expect(shortLevelName('Part 1')).toBe('Part 1');
	});
});

describe('pointGlyph (#360)', () => {
	it('takes the form before the colon when it is written in the language', () => {
		expect(pointGlyph('是: A is B')).toEqual({ glyph: '是', label: 'A is B' });
		expect(pointGlyph('です and だ: A is B')).toEqual({ glyph: null, label: 'です and だ: A is B' });
		expect(pointGlyph('在…呢: doing right now')).toEqual({ glyph: '在…呢', label: 'doing right now' });
	});
	it('a title written wholly in the language is the glyph; the summary is the label', () => {
		expect(pointGlyph('〜は', 'Topic marker')).toEqual({ glyph: '〜は', label: 'Topic marker' });
		expect(pointGlyph('〜が（subject）', 'Subject marker')).toEqual({
			glyph: '〜が（subject）',
			label: 'Subject marker'
		});
	});
	it('a title in the interface language has no glyph', () => {
		expect(pointGlyph('Modal verbs: 会 能 想 要 可以')).toEqual({
			glyph: null,
			label: 'Modal verbs: 会 能 想 要 可以'
		});
		expect(pointGlyph('Prefixes 小- and 第-')).toEqual({ glyph: null, label: 'Prefixes 小- and 第-' });
		expect(pointGlyph('')).toEqual({ glyph: null, label: '' });
	});
	it('a long form before the colon is not a glyph', () => {
		expect(pointGlyph('虽然……但是……还是……: although')).toEqual({
			glyph: null,
			label: '虽然……但是……还是……: although'
		});
	});
});

describe('browseView stages and counts (#360)', () => {
	const learned = {
		point: 'p:a',
		due: '2026-01-10T00:00:00Z',
		stability: 30,
		difficulty: 5,
		state: 2,
		learnedAt: '',
		reviews: 2,
		lastReviewed: null,
		firstReviewAt: null
	};
	it('gives each row its stage from the shared module and each level its learned count', () => {
		const progress = new Map([
			['p:a', done],
			['p:b', done]
		]);
		const v = browseView([pack], [], progress, new Map([['p:a', learned]]), Date.parse('2026-01-01T00:00:00Z'));
		expect(rowsOf(v).map((r) => r.stage)).toEqual(['mature', 'new']);
		expect(v.levels.map((l) => [l.learned, l.total])).toEqual([
			[1, 1],
			[0, 1]
		]);
		expect(rowsOf(browseView([pack], [], new Map())).map((r) => r.stage)).toEqual(['none', 'none']);
	});
	it('searches the titles and summaries', () => {
		const p = {
			...pack,
			lessons: [{ ...pack.lessons![0], title: '了: done', summary: 'Completed action' }, pack.lessons![1]]
		};
		expect(rowsOf(browseView([p], [], new Map(), new Map(), 0, '', '了')).map((r) => r.id)).toEqual(['a']);
		expect(rowsOf(browseView([p], [], new Map(), new Map(), 0, '', 'COMPLETED')).map((r) => r.id)).toEqual(['a']);
		expect(browseView([p], [], new Map(), new Map(), 0, '', 'zzz').levels).toEqual([]);
	});
});
