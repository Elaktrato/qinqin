import { describe, expect, it } from 'vitest';
import { articlesOf, genderColors, genderOf, nounArticles, splitArticleLine } from './genders';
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
