import { describe, expect, it } from 'vitest';
import { allSystems, systemById, systemsFor } from './packs';
import { composeSyllable, decompose, INITIALS, MEDIALS } from './hangul';
import { romanSyllable } from './hangul';
import { STRESS } from './packs';

describe('the script data', () => {
	it('has the five systems, each with unique ids and glyphs', () => {
		expect(allSystems().map((s) => s.id)).toEqual(['hiragana', 'katakana', 'hangul', 'cyrillic', 'bopomofo']);
		for (const s of allSystems()) {
			expect(new Set(s.items.map((i) => i.id)).size).toBe(s.items.length);
			expect(new Set(s.items.map((i) => i.glyph)).size).toBe(s.items.length);
			for (const i of s.items) {
				expect(s.groups).toContain(i.group);
				expect(i.roman).not.toBe('');
				expect(i.sounds).toContain(i.roman);
			}
		}
	});

	it('has the standard kana charts', () => {
		const h = systemById('hiragana')!;
		const count = (g: string) => h.items.filter((i) => i.group === g).length;
		expect([count('basic'), count('dakuten'), count('handakuten'), count('combo')]).toEqual([46, 20, 5, 33]);
	});

	it('mirrors hiragana as katakana, item by item', () => {
		const h = systemById('hiragana')!.items;
		const k = systemById('katakana')!.items;
		expect(k).toHaveLength(h.length);
		h.forEach((item, n) => {
			expect(k[n].roman).toBe(item.roman);
			expect(k[n].group).toBe(item.group);
			expect([...k[n].glyph].length).toBe([...item.glyph].length);
			expect(k[n].glyph).not.toBe(item.glyph);
		});
		expect(k[0].glyph).toBe('ア');
		expect(k.find((i) => i.roman === 'kya')!.glyph).toBe('キャ');
	});

	it('has 24 basic jamo, 16 more and the 11 double finals, each with a key', () => {
		const g = systemById('hangul')!;
		expect(g.items.filter((i) => i.group === 'consonant' || i.group === 'vowel')).toHaveLength(24);
		expect(g.items.filter((i) => i.group === 'cluster').map((i) => i.glyph)).toEqual([
			'ㄳ',
			'ㄵ',
			'ㄶ',
			'ㄺ',
			'ㄻ',
			'ㄼ',
			'ㄽ',
			'ㄾ',
			'ㄿ',
			'ㅀ',
			'ㅄ'
		]);
		expect(g.items).toHaveLength(51);
		for (const i of g.items) {
			expect(i.key).toBeTruthy();
			if (i.group !== 'cluster') expect(decompose(i.sound)).not.toBeNull();
			// A double final is spoken in a word that ends a block with it (값, 앉다).
			else expect([...i.sound].some((ch) => decompose(ch)?.final === i.glyph)).toBe(true);
		}
	});

	it('has the 33 Russian letters, with the Latin look-alikes marked', () => {
		const c = systemById('cyrillic')!;
		expect(c.items).toHaveLength(33);
		expect(
			c.items
				.filter((i) => i.lookalike)
				.map((i) => i.glyph)
				.sort()
		).toEqual(['В', 'Н', 'Р', 'С', 'У', 'Х', 'Ь']);
		expect(c.items.find((i) => i.glyph === 'Д')!.lower).toBe('д');
	});

	it('romanises every Hangul example word syllable by syllable, as written', () => {
		for (const w of systemById('hangul')!.words) {
			const parts = [...w.text].map((ch) => romanSyllable(ch));
			expect(
				parts.every((p) => p !== null),
				w.text
			).toBe(true);
		}
		// every word is built only from blocks the learner can compose
		expect(composeSyllable(INITIALS[0], MEDIALS[0])).toBe('가');
	});

	it('uses only the letters of its own system in example words', () => {
		for (const s of allSystems()) {
			const glyphs = new Set(s.items.flatMap((i) => [i.glyph, i.lower ?? i.glyph]));
			// Bopomofo words carry their tone marks (the 1st tone is unmarked).
			if (s.id === 'bopomofo') for (const mark of ['ˊ', 'ˇ', 'ˋ', '˙']) glyphs.add(mark);
			expect(s.words.length).toBeGreaterThanOrEqual(20);
			if (s.id === 'hangul') continue;
			for (const w of s.words) {
				for (const ch of w.text)
					expect(
						glyphs.has(ch) || glyphs.has(ch.toUpperCase()) || [...glyphs].some((g) => [...g].includes(ch)),
						`${s.id}:${w.text}:${ch}`
					).toBe(true);
			}
		}
	});

	it('picks systems by the profile list, in its order, and skips unknown ones', () => {
		expect(systemsFor(['hiragana', 'katakana']).map((s) => s.id)).toEqual(['hiragana', 'katakana']);
		expect(systemsFor(['klingon', 'hangul']).map((s) => s.id)).toEqual(['hangul']);
		expect(systemsFor([])).toEqual([]);
	});

	it('has the 37 bopomofo symbols (21 initials, 3 medials, 13 finals) and 4 tone marks, each with its key', () => {
		const b = systemById('bopomofo')!;
		expect(b.language).toBe('zh');
		expect(b.voice).toBe('zh-TW');
		const count = (g: string) => b.items.filter((i) => i.group === g).length;
		expect([count('initial'), count('medial'), count('final'), count('tone')]).toEqual([21, 3, 13, 4]);
		expect(b.items.map((i) => i.glyph).join('')).toBe(
			'ㄅㄆㄇㄈㄉㄊㄋㄌㄍㄎㄏㄐㄑㄒㄓㄔㄕㄖㄗㄘㄙㄧㄨㄩㄚㄛㄜㄝㄞㄟㄠㄡㄢㄣㄤㄥㄦˊˇˋ˙'
		);
		expect(new Set(b.items.map((i) => i.key)).size).toBe(41);
		// The Dai-Chien tone keys (#569); the 1st tone has no mark and is typed with Space (the keyboard note).
		expect(b.items.filter((i) => i.group === 'tone').map((i) => `${i.glyph}${i.key}`)).toEqual([
			'ˊ6',
			'ˇ3',
			'ˋ4',
			'˙7'
		]);
		expect(b.items.find((i) => i.glyph === 'ㄩ')?.sounds).toEqual(['ü', 'v', 'yu']);
	});

	it('speaks every other system in its own language (#568)', () => {
		for (const id of ['hiragana', 'katakana', 'hangul', 'cyrillic']) {
			const s = systemById(id)!;
			expect(s.voice).toBe(s.language);
		}
	});

	it('gives the voice the characters a bopomofo word spells, and other words as written', () => {
		for (const w of systemById('bopomofo')!.words) expect(w.sound).toMatch(/^\p{Script=Han}+$/u);
		for (const w of systemById('hangul')!.words) expect(w.sound).toBe(w.text);
	});
});

describe('the Cyrillic trainer content (#711)', () => {
	const c = systemById('cyrillic')!;
	const VOWELS = /[аеёиоуыэюя]/giu;
	const vowels = (w: string) => w.match(VOWELS)?.length ?? 0;

	it('has about sixty words, each stressed where Russian textbooks mark it', () => {
		expect(c.words.length).toBeGreaterThanOrEqual(60);
		for (const w of c.words) {
			expect(w.shown.replaceAll(STRESS, ''), w.text).toBe(w.text);
			const marks = [...w.shown].filter((ch) => ch === STRESS).length;
			// One mark on a word of more than one vowel; none on ё (always stressed) or on a one-vowel word.
			expect(marks, w.shown).toBe(vowels(w.text) > 1 && !/ё/iu.test(w.text) ? 1 : 0);
			const at = w.shown.indexOf(STRESS);
			if (at > 0) expect(w.shown[at - 1], w.shown).toMatch(VOWELS);
		}
	});

	it('glosses every word in English and German, and spells every word apart', () => {
		for (const w of c.words) {
			expect(w.gloss.en, w.text).not.toBe('');
			expect(w.gloss.de, w.text).toBeTruthy();
			if (w.note) expect(w.note.de, w.text).toBeTruthy();
		}
		expect(new Set(c.words.map((w) => w.text)).size).toBe(c.words.length);
		expect(new Set(c.words.map((w) => w.roman)).size).toBe(c.words.length);
	});

	it('uses every letter of the alphabet in its words', () => {
		const used = new Set([...c.words.map((w) => w.text).join('')]);
		expect(c.items.filter((i) => !used.has(i.lower!)).map((i) => i.glyph)).toEqual([]);
	});

	it('writes every letter note, italic note and rule in English and German', () => {
		for (const i of c.items) {
			if (i.note) expect(i.note.de, i.glyph).toBeTruthy();
			if (i.italic) expect(i.italic.de, i.glyph).toBeTruthy();
		}
		expect(c.rules.length).toBeGreaterThanOrEqual(5);
		for (const r of c.rules) {
			expect(r.title.de && r.text.de, r.id).toBeTruthy();
			for (const e of r.examples) expect(e.replaceAll(STRESS, ''), r.id).toMatch(/^[а-яё]+$/u);
		}
	});

	it('gives the italic form of т, и, д, п and г, each mistaken only for other letters of the chart', () => {
		const lower = new Set(c.items.map((i) => i.lower));
		const italic = c.items.filter((i) => i.italic).map((i) => i.lower);
		expect(italic).toEqual(expect.arrayContaining(['т', 'и', 'д', 'п', 'г']));
		for (const i of c.items) {
			for (const l of i.italicLike ?? []) {
				expect(lower.has(l), `${i.glyph}: ${l}`).toBe(true);
				expect(l).not.toBe(i.lower);
			}
		}
	});

	it('pairs its hard and soft syllables both ways', () => {
		expect(c.syllables.length).toBeGreaterThanOrEqual(20);
		const byText = new Map(c.syllables.map((y) => [y.text, y]));
		expect(byText.size).toBe(c.syllables.length);
		for (const y of c.syllables) {
			expect(byText.get(y.pair!)?.pair, y.text).toBe(y.text);
			expect(byText.get(y.pair!)?.roman).not.toBe(y.roman);
		}
	});

	it('names a phonetic (ЯВЕРТЫ) key for most letters, one key per letter', () => {
		const keys = c.items.flatMap((i) => (i.phonetic === undefined ? [] : [i.phonetic]));
		expect(keys.length).toBeGreaterThanOrEqual(26);
		expect(new Set(keys).size).toBe(keys.length);
		expect(c.items.find((i) => i.glyph === 'Я')?.phonetic).toBe('Q');
		expect(c.items.find((i) => i.glyph === 'Ё')?.phonetic).toBeUndefined();
	});

	it('reads the plain strings of the older charts as English', () => {
		const b = systemById('bopomofo')!;
		const noted = b.items.find((i) => i.note !== undefined)!;
		expect(noted.note).toEqual({ en: expect.any(String) });
		expect(systemById('hiragana')!.words[0].gloss).toEqual({ en: expect.any(String) });
		expect(systemById('hiragana')!.words[0].shown).toBe(systemById('hiragana')!.words[0].text);
	});
});
