import { describe, expect, it } from 'vitest';
import { clusterKeys, typeJamo } from '#lib/languages/hangulInput.ts';
import { isCorrect } from './run';
import { allSystems, systemById } from './packs';
import { DAY, MINUTE, type ItemState } from './progress';
import {
	buildRound,
	distractors,
	formId,
	formQuestion,
	itemQuestion,
	pairQuestion,
	pickIds,
	pronQuestion,
	readIds,
	seeded,
	shows,
	shuffle,
	syllableQuestion,
	wordId,
	wordQuestion
} from './queue';

const T0 = Date.parse('2026-11-26T10:00:00Z');
const hira = systemById('hiragana')!;
const hangul = systemById('hangul')!;
const cyr = systemById('cyrillic')!;
const st = (box: number, dueAt: number, lastAt = T0): ItemState => ({ box, correct: box, wrong: 0, lastAt, dueAt });

describe('shuffle and seeded', () => {
	it('is deterministic for a seed and keeps every element', () => {
		const a = shuffle([1, 2, 3, 4, 5, 6], seeded(7));
		expect(a).toEqual(shuffle([1, 2, 3, 4, 5, 6], seeded(7)));
		expect([...a].sort()).toEqual([1, 2, 3, 4, 5, 6]);
	});
});

describe('pickIds', () => {
	const ids = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];
	it('takes the due ones first, then new ones up to the limit', () => {
		const map = new Map([
			['a', st(2, T0 - DAY)],
			['b', st(2, T0 - 2 * DAY)],
			['c', st(2, T0 + DAY)]
		]);
		const got = pickIds(ids, map, T0, 4, 2, seeded(1));
		expect(new Set(got)).toEqual(new Set(['a', 'b', 'd', 'e']));
	});

	it('keeps room for new items when many are due', () => {
		const map = new Map(ids.slice(0, 6).map((id, n) => [id, st(1, T0 - (n + 1) * MINUTE)] as const));
		const got = pickIds(ids, map, T0, 4, 2, seeded(1));
		expect(got).toHaveLength(4);
		expect(got.filter((id) => !map.has(id))).toHaveLength(2);
	});

	it('fills with the weakest seen items, then with more new ones', () => {
		const map = new Map([
			['a', st(4, T0 + DAY, T0)],
			['b', st(1, T0 + DAY, T0)]
		]);
		expect(new Set(pickIds(['a', 'b'], map, T0, 2, 5, seeded(1)))).toEqual(new Set(['a', 'b']));
		expect(
			pickIds(['a', 'b', 'c', 'd'], map, T0, 3, 0, seeded(1)).filter(
				(x) => x === 'a' || x === 'b' || x === 'c' || x === 'd'
			)
		).toHaveLength(3);
		const weakFirst = pickIds(['a', 'b'], map, T0, 1, 0, seeded(1));
		expect(weakFirst).toEqual(['b']);
	});

	it('never repeats and never exceeds the count', () => {
		const got = pickIds(ids, new Map(), T0, 20, 3, seeded(2));
		expect(new Set(got).size).toBe(got.length);
		expect(got.length).toBe(ids.length);
	});
});

describe('distractors', () => {
	it('never share a sound with the answer or with each other, whatever the seed', () => {
		const ji = hira.items.find((i) => i.glyph === 'じ')!;
		for (let seed = 1; seed < 40; seed++) {
			const d = distractors(ji, hira.items, 3, seeded(seed));
			expect(d).toHaveLength(3);
			const sounds = d.flatMap((i) => i.sounds);
			expect(new Set(sounds).size).toBe(sounds.length);
			for (const i of d) expect(i.sounds.some((s) => ji.sounds.includes(s))).toBe(false);
		}
	});

	it('prefer the same chart group', () => {
		const ka = hira.items.find((i) => i.glyph === 'か')!;
		const d = distractors(ka, hira.items, 3, seeded(3));
		expect(d.every((i) => i.group === 'basic')).toBe(true);
	});
});

describe('bopomofo tone marks (#569)', () => {
	const bopo = systemById('bopomofo')!;
	const tone = (glyph: string) => bopo.items.find((i) => i.glyph === glyph)!;

	it('are asked only among themselves, and never stand in for a letter', () => {
		const yi = bopo.items.find((i) => i.glyph === 'ㄧ')!;
		for (let seed = 1; seed < 40; seed++) {
			expect(distractors(tone('ˊ'), bopo.items, 3, seeded(seed)).every((i) => i.group === 'tone')).toBe(true);
			expect(distractors(yi, bopo.items, 3, seeded(seed)).some((i) => i.group === 'tone')).toBe(false);
		}
	});

	it('type: the mark or its key counts', () => {
		const q = itemQuestion(bopo, 'type', tone('ˇ'), seeded(1));
		expect(q).toMatchObject({ prompt: 'mǎ', answer: 'ˇ', key: '3' });
		expect(q.accepts).toEqual(['ˇ', '3']);
		const letter = itemQuestion(bopo, 'type', bopo.items[0], seeded(1));
		expect(letter.accepts).toEqual(['ㄅ']);
	});
});

describe('itemQuestion', () => {
	const a = hira.items.find((i) => i.glyph === 'あ')!;

	it('recognise: the glyph, four sounds, one right', () => {
		const q = itemQuestion(hira, 'recognise', a, seeded(1));
		expect(q).toMatchObject({ mode: 'recognise', prompt: 'あ', answer: 'a', itemId: 'hiragana:あ', speak: 'あ' });
		expect(q.options).toHaveLength(4);
		expect(q.options.filter((o) => o === 'a')).toHaveLength(1);
		expect(new Set(q.options).size).toBe(4);
	});

	it('recall: the sound, four glyphs', () => {
		const q = itemQuestion(hira, 'recall', a, seeded(1));
		expect(q).toMatchObject({ prompt: 'a', answer: 'あ' });
		expect(q.options).toContain('あ');
		expect(new Set(q.options).size).toBe(4);
	});

	it('type: no options, the glyph is accepted; a cased letter in both cases', () => {
		const q = itemQuestion(hira, 'type', a, seeded(1));
		expect(q).toMatchObject({ prompt: 'a', options: [], accepts: ['あ'] });
		const d = cyr.items.find((i) => i.glyph === 'Д')!;
		const qd = itemQuestion(cyr, 'type', d, seeded(1));
		expect(qd.accepts).toEqual(['Д', 'д']);
		expect(qd.key).toBe('L');
		expect(shows(d)).toBe('Д д');
	});

	it('type: every glyph that shares the asked romanisation counts (じ/ぢ "ji", ず/づ "zu", the katakana rows too)', () => {
		const ask = (system: typeof hira, glyph: string) =>
			itemQuestion(
				system,
				'type',
				system.items.find((i) => i.glyph === glyph)!,
				seeded(1)
			);
		expect(ask(hira, 'じ').accepts).toEqual(expect.arrayContaining(['じ', 'ぢ']));
		expect(ask(hira, 'ぢ').accepts).toEqual(expect.arrayContaining(['じ', 'ぢ']));
		expect(ask(hira, 'ず').accepts).toEqual(expect.arrayContaining(['ず', 'づ']));
		const kata = systemById('katakana')!;
		expect(ask(kata, 'ジ').accepts).toEqual(expect.arrayContaining(['ジ', 'ヂ']));
		expect(ask(kata, 'ヅ').accepts).toEqual(expect.arrayContaining(['ズ', 'ヅ']));
		// the asked glyph stays the first answer shown on a miss, and a different romanisation is not accepted
		expect(ask(hira, 'ぢ').answer).toBe('ぢ');
		expect(ask(hira, 'じ').accepts).not.toContain('し');
	});

	it('every item of every system: an accepted glyph always has the asked romanisation, and no choice round offers two correct options', () => {
		for (const system of allSystems()) {
			for (const item of system.items) {
				const typed = itemQuestion(system, 'type', item, seeded(3));
				const same = system.items.filter((i) => i.roman === item.roman);
				for (const s of same) expect(typed.accepts).toContain(s.glyph);
				for (let seed = 1; seed <= 3; seed++) {
					const recall = itemQuestion(system, 'recall', item, seeded(seed));
					const correct = recall.options.filter((o) => same.some((s) => shows(s) === o));
					expect(correct).toEqual([shows(item)]);
					const recognise = itemQuestion(system, 'recognise', item, seeded(seed));
					expect(recognise.options.filter((o) => o === item.roman)).toHaveLength(1);
				}
			}
		}
	});

	it('a Hangul jamo is spoken as a syllable', () => {
		const g = hangul.items.find((i) => i.glyph === 'ㄱ')!;
		expect(itemQuestion(hangul, 'recognise', g, seeded(1)).speak).toBe('가');
	});
});

describe('read questions', () => {
	it('a word question has its own romanisation among four, once', () => {
		const w = hira.words[0];
		const q = wordQuestion(hira, w, seeded(4));
		expect(q.options).toHaveLength(4);
		expect(q.options.filter((o) => o === w.roman)).toHaveLength(1);
		expect(q).toMatchObject({ mode: 'read', itemId: `hiragana:word:${w.text}`, gloss: w.gloss });
	});

	it('a syllable question builds a block from the jamo the learner has seen', () => {
		const seen = new Set(['ㄱ', 'ㄴ', 'ㅁ', 'ㅏ', 'ㅣ', 'ㅗ'].map((j) => `hangul:${j}`));
		for (let seed = 1; seed < 30; seed++) {
			const q = syllableQuestion(hangul, seen, seeded(seed));
			expect(q.options).toContain(q.answer);
			expect(new Set(q.options).size).toBe(q.options.length);
			expect([...q.prompt]).toHaveLength(1);
		}
	});
});

describe('buildRound', () => {
	it('a first round of kana recognise has ten new, distinct questions', () => {
		const round = buildRound(hira, 'recognise', new Map(), T0, seeded(5));
		expect(round).toHaveLength(10);
		expect(new Set(round.map((q) => q.itemId)).size).toBe(10);
		// new items are asked in chart order: the first five of the chart are in the round
		const first5 = hira.items.slice(0, 5).map((i) => i.id);
		expect(first5.every((id) => round.some((q) => q.itemId === id))).toBe(true);
	});

	it('a Hangul read round mixes words and blocks', () => {
		const round = buildRound(hangul, 'read', new Map(), T0, seeded(5));
		expect(round).toHaveLength(10);
		expect(round.filter((q) => q.itemId.includes(':syllable:'))).toHaveLength(5);
		expect(round.filter((q) => q.itemId.includes(':word:'))).toHaveLength(5);
	});

	it('a kana read round asks words only', () => {
		const round = buildRound(hira, 'read', new Map(), T0, seeded(5));
		expect(round.every((q) => q.itemId.includes(':word:'))).toBe(true);
	});

	it('is the same for the same seed', () => {
		expect(buildRound(cyr, 'recall', new Map(), T0, seeded(9))).toEqual(
			buildRound(cyr, 'recall', new Map(), T0, seeded(9))
		);
	});
});

describe('Cyrillic italic forms, stress and hard and soft syllables (#711)', () => {
	const letter = (g: string) => cyr.items.find((i) => i.lower === g)!;

	it('asks an italic letter for its upright form, the letters it is mistaken for among the options', () => {
		for (let seed = 1; seed < 30; seed++) {
			const q = formQuestion(cyr, letter('т'), seeded(seed));
			expect(q).toMatchObject({
				mode: 'forms',
				itemId: 'cyrillic:italic:т',
				prompt: 'т',
				answer: 'т'
			});
			expect(q.options).toHaveLength(4);
			expect(new Set(q.options).size).toBe(4);
			expect(q.options).toEqual(expect.arrayContaining(['т', 'м']));
			expect(q.note?.en).toMatch(/m/);
		}
	});

	it('draws the letter in italics or in handwriting (#713), never with a stress mark', () => {
		const faces = new Set<string>();
		for (let seed = 1; seed < 40; seed++) {
			const q = formQuestion(cyr, letter('д'), seeded(seed));
			faces.add(q.face!);
			expect(q.prompt).not.toContain('\u0301');
		}
		expect([...faces].sort()).toEqual(['hand', 'italic']);
	});

	it('a forms round asks only the letters whose italic differs, under their own keys', () => {
		const round = buildRound(cyr, 'forms', new Map(), T0, seeded(3));
		const italic = cyr.items.filter((i) => i.italic).map((i) => formId(cyr, i));
		expect(round.length).toBe(Math.min(10, italic.length));
		for (const q of round) expect(italic).toContain(q.itemId);
		expect(buildRound(hira, 'forms', new Map(), T0, seeded(3))).toEqual([]);
	});

	it('shows a word with its stress mark and keeps its key unstressed', () => {
		const w = cyr.words.find((x) => x.text === 'молоко')!;
		const q = wordQuestion(cyr, w, seeded(2));
		expect(q.prompt).toBe('молоко\u0301');
		expect(q.itemId).toBe('cyrillic:word:молоко');
		expect(q.gloss).toMatchObject({ en: 'milk', de: 'Milch' });
		expect(q.note?.en).toBeTruthy();
		expect(q.speak).toBe('молоко');
	});

	it('asks a syllable with its hard or soft partner among the options', () => {
		for (const y of cyr.syllables) {
			const q = pairQuestion(cyr, y, seeded(y.text.length + 7));
			const partner = cyr.syllables.find((p) => p.text === y.pair)!;
			expect(q.options).toHaveLength(4);
			expect(new Set(q.options).size).toBe(4);
			expect(q.options).toEqual(expect.arrayContaining([y.roman, partner.roman]));
			expect(q.itemId).toBe(`cyrillic:syllable:${y.text}`);
		}
	});

	it('a Cyrillic read round asks six words and four syllables', () => {
		const round = buildRound(cyr, 'read', new Map(), T0, seeded(5));
		expect(round).toHaveLength(10);
		expect(round.filter((q) => q.itemId.includes(':syllable:'))).toHaveLength(4);
		expect(round.filter((q) => q.itemId.includes(':word:'))).toHaveLength(6);
	});

	it('a type question names the phonetic key, or null where phonetic layouts disagree', () => {
		expect(itemQuestion(cyr, 'type', letter('ч'), seeded(1)).phonetic).toBe('H');
		expect(itemQuestion(cyr, 'type', letter('ё'), seeded(1)).phonetic).toBeNull();
		expect(itemQuestion(hangul, 'type', hangul.items[0], seeded(1))).not.toHaveProperty('phonetic');
	});

	it('a lone final cluster can be typed with the hinted keys on the on-screen 2-set keyboard (ㄱ ㅅ for ㄳ)', () => {
		for (const item of hangul.items.filter((i) => i.group === 'cluster')) {
			const q = itemQuestion(hangul, 'type', item, seeded(1));
			const parts = [...clusterKeys(item.glyph)!];
			expect(isCorrect(q, typeJamo(parts)), item.glyph).toBe(true);
			expect(isCorrect(q, item.glyph), item.glyph).toBe(true);
		}
	});
});

describe('sound-change reading (Korean plan K10)', () => {
	const ruleWords = hangul.words.filter((w) => w.rule !== undefined);

	it('has the five rules, each with words that say how they are pronounced', () => {
		expect(hangul.rules.map((r) => r.id)).toEqual(['final', 'liaison', 'nasal', 'tense', 'h']);
		for (const r of hangul.rules) expect(ruleWords.filter((w) => w.rule === r.id).length).toBeGreaterThanOrEqual(5);
		for (const w of ruleWords) {
			expect(w.pron).toBeTruthy();
			expect(w.pron).not.toBe(w.text);
			expect(w.misread?.length).toBeGreaterThan(0);
		}
	});

	it('asks how 음악 is said among bracketed Hangul readings', () => {
		const w = hangul.words.find((x) => x.text === '음악')!;
		const q = pronQuestion(hangul, w, seeded(1));
		expect(q.answer).toBe('[으막]');
		expect(q.accepts).toEqual(['[으막]']);
		expect(q.options).toContain('[으막]');
		expect(q.options).toContain('[음악]');
		expect(q.options.every((o) => o.startsWith('[') && o.endsWith(']'))).toBe(true);
		expect(q.scriptChoices).toBe(true);
		expect(q.gloss?.en).toBe('music');
	});

	it('shows the rule once: with the first word of a rule met, not with a later one', () => {
		// Every plain word is known and not due, so the round asks the rule words.
		const map = new Map(
			hangul.words.filter((w) => w.rule === undefined).map((w) => [wordId(hangul, w), st(3, T0 + 30 * DAY)])
		);
		const round = buildRound(hangul, 'read', map, T0, seeded(2));
		const asked = round.filter((q) => q.itemId.includes(':word:'));
		expect(asked.length).toBeGreaterThan(0);
		const byRule = new Map<string, number>();
		for (const q of asked) {
			const w = hangul.words.find((x) => wordId(hangul, x) === q.itemId)!;
			expect(q.scriptChoices).toBe(true);
			const rule = hangul.rules.find((r) => r.id === w.rule)!;
			if (q.note !== undefined && q.note.en === rule.text.en) byRule.set(rule.id, (byRule.get(rule.id) ?? 0) + 1);
		}
		for (const n of byRule.values()) expect(n).toBe(1);
		expect(byRule.size).toBeGreaterThan(0);

		// Once a word of the rule has been answered, the rule text is not shown again.
		const metAll = new Map([
			...map,
			...ruleWords.slice(0, 1).map((w) => [wordId(hangul, w), st(1, T0 + DAY)] as const)
		]);
		const later = buildRound(hangul, 'read', metAll, T0, seeded(2));
		const first = ruleWords[0];
		for (const q of later) {
			const w = hangul.words.find((x) => wordId(hangul, x) === q.itemId);
			if (w?.rule !== first.rule) continue;
			expect(q.note?.en).not.toBe(hangul.rules.find((r) => r.id === first.rule)!.text.en);
		}
	});

	it('keeps rule words out of the options of the plain reading questions', () => {
		const ruleRomans = new Set(ruleWords.map((w) => w.roman));
		const plain = hangul.words.filter((w) => w.rule === undefined);
		for (const w of plain) {
			const q = wordQuestion(hangul, w, seeded(4));
			for (const o of q.options)
				if (o !== w.roman) expect(ruleRomans.has(o) && !plain.some((p) => p.roman === o)).toBe(false);
		}
		expect(readIds(hangul)).toHaveLength(hangul.words.length);
	});
});
