import { describe, expect, it } from 'vitest';
import structured from '../../../../../docs/contracts/yomitan/structured-content.json';
import mapping from '../../../../../docs/contracts/yomitan/mapping.json';
import { mediaUrl, parseRich, parseSenseRich, richGlossesFor, searchUrl } from './richGloss';

// docs/contracts/yomitan/: a client shows every rich gloss the server writes unchanged, and re-applies the whitelist
// to anything else (the client cases).
describe('yomitan/structured-content', () => {
	it('is the fixture this test reads', () => {
		expect(structured.rule).toBe('yomitan/structured-content');
		expect(structured.cases.length).toBeGreaterThan(10);
	});

	for (const c of structured.cases) {
		it(`shows the server's tree as it is: ${c.name}`, () => {
			expect(parseRich(c.rich)).toEqual(c.rich);
		});
	}

	for (const c of structured.client) {
		it(`client: ${c.name}`, () => {
			expect(parseRich(c.rich)).toEqual(c.shown);
		});
	}
});

describe('yomitan/mapping', () => {
	it('is the fixture this test reads', () => {
		expect(mapping.rule).toBe('yomitan/mapping');
	});

	for (const c of mapping.terms) {
		if (!c.term || !c.term.rich) continue;
		const term = c.term;
		it(`a term's rich glosses align with its glosses: ${c.name}`, () => {
			const rich = parseSenseRich({ glosses: term.rich, tagNotes: term.tagNotes });
			expect(rich.glosses).toHaveLength(term.glosses.length);
			expect(richGlossesFor({ glosses: term.glosses, rich: { glosses: term.rich } }, term.glosses)).toEqual(
				term.rich.map((g) => (g === null ? null : parseRich(g)))
			);
		});
	}

	for (const c of mapping.kanji) {
		if (!c.kanji) continue;
		const kanji = c.kanji;
		it(`a kanji sense's info is read: ${c.name}`, () => {
			expect(parseSenseRich({ info: kanji.info }).info).toEqual(kanji.info);
		});
	}
});

describe('richGloss helpers', () => {
	it('aligns the rich trees with the glosses a display unit shows', () => {
		const sense = { glosses: ['a', 'b', 'c'], rich: { glosses: [null, ['B'], [{ tag: 'span', content: ['C'] }]] } };
		expect(richGlossesFor(sense, ['c', 'a'])).toEqual([[{ tag: 'span', content: ['C'] }], null]);
		expect(richGlossesFor({ glosses: ['a'] }, ['a'])).toEqual([null]);
	});

	it('builds the picture and search links', () => {
		expect(mediaUrl(3, 'img/a b.png')).toBe('/api/dictionaries/3/media?path=img%2Fa%20b.png');
		expect(searchUrl('search:凄い')).toBe('/search?q=%E5%87%84%E3%81%84');
	});

	it('reads nothing rich from a malformed column', () => {
		expect(parseSenseRich('x')).toEqual({ glosses: [], tagNotes: {}, info: [] });
		expect(parseSenseRich({ info: [{ key: 'evil', value: 'x' }, { key: 'freq' }] }).info).toEqual([]);
	});
});
