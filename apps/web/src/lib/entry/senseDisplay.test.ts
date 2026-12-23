import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/senses/display.json';
import {
	DEROGATORY_LABEL_WORDS,
	DIMINUTIVE_WORDS,
	EUPHEMISM_WORDS,
	EXPLICIT_WORDS,
	MINOR_PREFIXES,
	MINOR_TAGS,
	NEGATION_WORDS,
	NOT_LABEL_WORDS,
	QUALIFIER_WORDS,
	SLUR_LABEL_WORDS,
	VULGAR_CHARACTERS,
	VULGAR_LABEL_WORDS,
	displayGloss,
	displaySenses,
	glossRudeMark,
	type SenseUnit
} from './senseDisplay';

describe('displaySenses (senses/display.json)', () => {
	it('is the sense display rule', () => {
		expect(fixture.rule).toBe('senses/display');
		expect(fixture.cases.length).toBeGreaterThanOrEqual(15);
		expect(EXPLICIT_WORDS).toEqual(fixture.explicitWords);
		expect([...VULGAR_CHARACTERS]).toEqual(fixture.vulgarCharacters);
		expect([...SLUR_LABEL_WORDS]).toEqual(fixture.labelWords.slur);
		expect([...VULGAR_LABEL_WORDS]).toEqual(fixture.labelWords.vulg);
		expect([...DEROGATORY_LABEL_WORDS]).toEqual(fixture.labelWords.derog);
		expect([...NOT_LABEL_WORDS]).toEqual(fixture.labelWords.notLabels);
		expect([...QUALIFIER_WORDS]).toEqual(fixture.labelWords.qualifiers);
		expect([...NEGATION_WORDS]).toEqual(fixture.labelWords.negations);
		expect([...DIMINUTIVE_WORDS]).toEqual(fixture.labelWords.diminutives);
		expect([...EUPHEMISM_WORDS]).toEqual(fixture.labelWords.euphemisms);
		expect([...MINOR_PREFIXES]).toEqual(fixture.minorPrefixes);
		expect([...MINOR_TAGS]).toEqual(fixture.minorTags);
	});

	it.each(fixture.glossMarks as { gloss: string; tags?: string[]; glossLanguage?: string; mark: string | null }[])(
		'the label audit: $gloss',
		(c) => {
			expect(glossRudeMark({ tags: c.tags, glossLanguage: c.glossLanguage, glosses: [c.gloss] }, c.gloss)).toBe(
				c.mark
			);
		}
	);

	it.each(fixture.cases)('$name', (c) => {
		const pinned = 'pinned' in c ? (c.pinned as string) : undefined;
		expect(displaySenses(c.senses, pinned)).toEqual(c.units as SenseUnit[]);
		expect(displayGloss(c.senses, pinned)).toBe(c.gloss);
	});

	it('reads missing tags as none', () => {
		expect(displaySenses([{ glosses: ['(slang) prostitute'] }, { glosses: ['chicken'] }])).toEqual([
			{ sense: 1, class: 'everyday', mark: null, folded: false, glosses: ['chicken'] },
			{ sense: 0, class: 'sensitive', mark: 'vulg', folded: true, glosses: ['(slang) prostitute'] }
		]);
	});
});
