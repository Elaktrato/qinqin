import { describe, expect, it } from 'vitest';
import {
	articleLines,
	articlesOf,
	genderColors,
	genderName,
	genderOf,
	nounArticles,
	splitArticleLine
} from './genders';
import { MIN_TEXT, ratio } from '#lib/theme/contrast.ts';

describe('nounArticles', () => {
	it('reads the article line of a German noun', () => {
		expect(nounArticles([{ type: 'article', value: 'das Haus, die Häuser' }])).toEqual(['das']);
		expect(nounArticles([{ type: 'article', value: 'der/die See, die Seen' }])).toEqual(['der', 'die']);
		expect(nounArticles([{ type: 'ipa', value: 'haʊ̯s' }])).toEqual([]);
		expect(nounArticles([])).toEqual([]);
		expect(articlesOf('Die Lampe')).toEqual(['die']);
	});
});

describe('a noun whose meanings differ in gender (Gehalt)', () => {
	const gehalt = [
		{ type: 'article', value: 'der Gehalt, die Gehalte' },
		{ type: 'ipa', value: 'ɡəˈhalt' },
		{ type: 'article', value: 'das Gehalt, die Gehälter' }
	];
	it('has the articles of every line, or of the pinned one alone', () => {
		expect(nounArticles(gehalt)).toEqual(['der', 'das']);
		expect(nounArticles(gehalt, 'das Gehalt, die Gehälter')).toEqual(['das']);
		expect(nounArticles(gehalt, 'ɡəˈhalt')).toEqual(['der', 'das']);
		expect(articleLines(gehalt)).toEqual(['der Gehalt, die Gehalte', 'das Gehalt, die Gehälter']);
		expect(articleLines(gehalt, 'der Gehalt, die Gehalte')).toEqual(['der Gehalt, die Gehalte']);
	});
	it('is coloured only when pinned to one line', () => {
		expect(genderOf('de', gehalt)).toBeNull();
		expect(genderOf('de', gehalt, undefined, 'das Gehalt, die Gehälter')).toBe('das');
		const bank = [
			{ type: 'article', value: 'die Bank, die Bänke' },
			{ type: 'article', value: 'die Bank, die Banken' }
		];
		expect(genderOf('de', bank)).toBe('die');
	});
});

describe('genderOf', () => {
	const haus = [{ type: 'article', value: 'das Haus, die Häuser' }];
	it('is the one gender of a German noun', () => {
		expect(genderOf('de', haus)).toBe('das');
		expect(genderOf('de-AT', haus)).toBe('das');
	});
	it('is none for two genders, no article line or another language', () => {
		expect(genderOf('de', [{ type: 'article', value: 'der/die See' }])).toBeNull();
		expect(genderOf('de', [])).toBeNull();
		expect(genderOf('es', haus)).toBeNull();
	});
});

describe('genderOf, Russian (#721)', () => {
	const noun = (grammar: object) => ({ grammar: JSON.stringify({ pos: 'noun', ...grammar }) });
	it('is the gender of a Russian noun from its grammar attr, drawn in der, die and das', () => {
		expect(genderOf('ru', [], noun({ gender: 'm', animate: true }))).toBe('der');
		expect(genderOf('ru-RU', [], noun({ gender: 'f' }))).toBe('die');
		expect(genderOf('ru', [], noun({ gender: 'n', number: 'singular-only' }))).toBe('das');
	});
	it('is none for a common-gender, plural-only or genderless noun, another part of speech or no grammar', () => {
		expect(genderOf('ru', [], noun({ gender: 'common' }))).toBeNull();
		expect(genderOf('ru', [], noun({ gender: 'f', number: 'plural-only' }))).toBeNull();
		expect(genderOf('ru', [], noun({}))).toBeNull();
		expect(genderOf('ru', [], { grammar: JSON.stringify({ pos: 'adjective', gender: 'm' }) })).toBeNull();
		expect(genderOf('ru', [], {})).toBeNull();
		expect(genderOf('ru', [{ type: 'article', value: 'das Haus' }])).toBeNull();
	});
	it('reads no grammar attr for German, whose gender is its article', () => {
		expect(genderOf('de', [], noun({ gender: 'm' }))).toBeNull();
	});
	it('names a Russian gender without a German article', () => {
		expect(genderName('der', 'ru')).toBe('masculine');
		expect(genderName('die', 'ru')).toBe('feminine');
		expect(genderName('das', 'ru')).toBe('neuter');
		expect(genderName('der', 'de')).toBe('masculine (der)');
		expect(genderName('der')).toBe('masculine (der)');
	});
});

describe('splitArticleLine', () => {
	it('cuts after the singular', () => {
		expect(splitArticleLine('das Haus, die Häuser')).toEqual({ singular: 'das Haus', rest: ', die Häuser' });
		expect(splitArticleLine('der Ärger')).toEqual({ singular: 'der Ärger', rest: '' });
	});
});

describe('genderColors', () => {
	it('reads on the panel of a light and a dark theme', () => {
		for (const colors of [
			{ panel: '#ffffff', text: '#1a1a1a' },
			{ panel: '#1e1e1e', text: '#f0f0f0' }
		]) {
			const c = genderColors(colors);
			for (const value of [c.der, c.die, c.das])
				expect(ratio(value, colors.panel)).toBeGreaterThanOrEqual(MIN_TEXT);
			expect(new Set([c.der, c.die, c.das]).size).toBe(3);
		}
	});
});
