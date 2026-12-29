import { describe, expect, it } from 'vitest';
import { parseInfo, parsePhrasebook, sayAndHear, searchPhrases, textIn, translationIn, type Phrase } from './data';

const phrase = (text: string, more: Partial<Phrase> = {}): Phrase => ({
	text,
	reading: '',
	translation: { en: `${text} (en)` },
	note: null,
	hear: false,
	...more
});

describe('parseInfo', () => {
	it('reads a listed phrasebook with its mark', () => {
		expect(
			parseInfo({
				packId: 'ja-phrasebook',
				name: 'Japanese',
				language: 'ja',
				mark: '旅行会話',
				phrases: 3,
				hash: 'x'
			})
		).toMatchObject({ packId: 'ja-phrasebook', mark: '旅行会話', phrases: 3 });
	});
	it('leaves out one without an id or phrases', () => {
		expect(parseInfo({ name: 'x', phrases: 3 })).toBeNull();
		expect(parseInfo({ packId: 'x', phrases: 0 })).toBeNull();
		expect(parseInfo('x')).toBeNull();
	});
	it('reads a missing mark as none', () => {
		expect(parseInfo({ packId: 'x', phrases: 1 })?.mark).toBe('');
	});
});

describe('parsePhrasebook', () => {
	const body = (situations: unknown[]) => ({ packId: 'x', phrases: 1, situations });
	const ok = { text: 'Hola.', reading: '', translation: { en: 'Hello.' } };

	it('keeps known situations in the app order, each once', () => {
		const book = parsePhrasebook(
			body([
				{ id: 'pharmacy', phrases: [ok] },
				{ id: 'essentials', phrases: [ok] },
				{ id: 'essentials', phrases: [{ ...ok, text: 'Adiós.' }] },
				{ id: 'karaoke', phrases: [ok] }
			])
		);
		expect(book?.situations.map((s) => s.id)).toEqual(['essentials', 'pharmacy']);
		expect(book?.situations[0].phrases[0].text).toBe('Hola.');
	});
	it('leaves out a phrase it cannot read, and a situation left empty', () => {
		const book = parsePhrasebook(
			body([
				{ id: 'essentials', phrases: [ok, { text: '', translation: { en: 'x' } }, { text: 'Sí.' }] },
				{ id: 'hotel', phrases: [{ text: 'x' }] }
			])
		);
		expect(book?.situations.map((s) => [s.id, s.phrases.length])).toEqual([['essentials', 1]]);
	});
	it('is null with no readable situation', () => {
		expect(parsePhrasebook(body([]))).toBeNull();
		expect(parsePhrasebook(null)).toBeNull();
	});
	it('reads hear, note and tip', () => {
		const book = parsePhrasebook(
			body([{ id: 'eating', tip: { en: 'Tip.' }, phrases: [{ ...ok, hear: true, note: { en: 'Polite.' } }] }])
		);
		expect(book?.situations[0].tip).toEqual({ en: 'Tip.' });
		expect(book?.situations[0].phrases[0]).toMatchObject({ hear: true, note: { en: 'Polite.' } });
	});
});

describe('textIn', () => {
	it('picks the interface language, then the same base language, then English, then the first', () => {
		expect(textIn({ en: 'a', de: 'b' }, 'de')).toBe('b');
		expect(textIn({ en: 'a', zh: 'c' }, 'zh-Hans')).toBe('c');
		expect(textIn({ en: 'a', de: 'b' }, 'ja')).toBe('a');
		expect(textIn({ hr: 'd' }, 'ja')).toBe('d');
	});
});

describe('translationIn', () => {
	it('gives the translation, but nothing where it is the phrase itself (an English phrasebook in English)', () => {
		const p = phrase('Two return tickets, please.', {
			translation: { en: 'Two return tickets, please.', de: 'Zwei Rückfahrkarten, bitte.' }
		});
		expect(translationIn(p, 'en')).toBe('');
		expect(translationIn(p, 'de')).toBe('Zwei Rückfahrkarten, bitte.');
		expect(translationIn(phrase('Hola.'), 'en')).toBe('Hola. (en)');
	});
});

describe('sayAndHear', () => {
	it('splits the phrases the learner says from those it hears, in order', () => {
		const s = {
			id: 'eating' as const,
			tip: null,
			phrases: [phrase('a'), phrase('b', { hear: true }), phrase('c')]
		};
		const { say, hear } = sayAndHear(s);
		expect(say.map((p) => p.text)).toEqual(['a', 'c']);
		expect(hear.map((p) => p.text)).toEqual(['b']);
	});
});

describe('searchPhrases', () => {
	const book = {
		situations: [
			{ id: 'essentials' as const, tip: null, phrases: [phrase('Здра́вствуйте.', { reading: '' })] },
			{
				id: 'pharmacy' as const,
				tip: null,
				phrases: [
					phrase('薬局はどこですか。', {
						reading: 'Yakkyoku wa doko desu ka?',
						translation: { en: 'Where is a pharmacy?', de: 'Wo ist eine Apotheke?' }
					})
				]
			}
		]
	};
	it('finds by text without stress marks, by reading and by translation', () => {
		expect(searchPhrases(book, 'здравствуйте', 'en').map((r) => r.situation)).toEqual(['essentials']);
		expect(searchPhrases(book, 'yakkyoku', 'en').map((r) => r.situation)).toEqual(['pharmacy']);
		expect(searchPhrases(book, 'apotheke', 'de').map((r) => r.situation)).toEqual(['pharmacy']);
		expect(searchPhrases(book, 'PHARMACY', 'de').map((r) => r.situation)).toEqual(['pharmacy']);
	});
	it('finds nothing for an empty query', () => {
		expect(searchPhrases(book, '  ', 'en')).toEqual([]);
	});
});
