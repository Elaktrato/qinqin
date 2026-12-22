import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/grammar/explanation.json';
import {
	GRAMMAR_LANGUAGE_KEY,
	chooseExplanation,
	explanationLanguages,
	grammarLanguagePatch,
	oneLessonEach,
	pointOf,
	readGrammarLanguage,
	shownPacks,
	type ExplainedPack
} from './explanation';

const packs: ExplainedPack[] = fixture.packs;
const byId = (ids: readonly string[]): ExplainedPack[] =>
	ids.map((id) => {
		const p = packs.find((x) => x.packId === id);
		if (!p) throw new Error(`fixture: no pack ${id}`);
		return p;
	});

// docs/contracts/grammar/explanation.json (#766): one pack of each translation group, progress under the source's point.
describe('docs/contracts/grammar/explanation.json', () => {
	it('names the workspace-settings key', () => {
		expect(GRAMMAR_LANGUAGE_KEY).toBe(fixture.key);
	});
	for (const c of fixture.languages)
		it(`languages: ${c.name}`, () => expect(explanationLanguages(byId(c.packs))).toEqual(c.expect));
	for (const c of fixture.choose)
		it(`choose: ${c.name}`, () => expect(chooseExplanation(byId(c.packs), c.prefer)).toBe(c.expect));
	for (const c of fixture.shown)
		it(`shown: ${c.name}`, () =>
			expect(shownPacks(byId(c.packs), c.language).map((p) => p.packId)).toEqual(c.expect));
	for (const c of fixture.point)
		it(`point: ${c.name}`, () => expect(pointOf(byId([c.pack])[0] as ExplainedPack, c.lesson)).toBe(c.expect));
	for (const c of fixture.parse)
		it(`parse: ${c.name}`, () =>
			expect(readGrammarLanguage(c.settings as Record<string, unknown> | null)).toBe(c.expect));
});

describe('grammarLanguagePatch', () => {
	it('stores the primary subtag, or removes the choice', () => {
		expect(grammarLanguagePatch('de-AT')).toEqual({ grammarLanguage: 'de' });
		expect(grammarLanguagePatch(null)).toEqual({ grammarLanguage: null });
	});
	it('round-trips through readGrammarLanguage', () => {
		expect(readGrammarLanguage(grammarLanguagePatch('pt'))).toBe('pt');
	});
});

describe('oneLessonEach', () => {
	const en = { point: 'ru-grammar:a', pack: 'ru-grammar', glossLanguage: 'en' };
	const de = { point: 'ru-grammar:a', pack: 'ru-grammar-de', glossLanguage: 'de' };
	const own = { point: 'ru-grammar:b', pack: 'ru-grammar' };
	it('keeps one lesson per point, in the first preferred language', () => {
		expect(oneLessonEach([en, de, own], [null, 'de', 'en'])).toEqual([de, own]);
		expect(oneLessonEach([en, de, own], ['en'])).toEqual([en, own]);
	});
	it('keeps the first when no preference matches', () => {
		expect(oneLessonEach([en, de], ['hr'])).toEqual([en]);
	});
});
