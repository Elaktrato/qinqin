import { describe, expect, it as test } from 'vitest';
import itData from './it.json';
import {
	italianArticleUnsure,
	italianDefinite,
	italianGenderArticles,
	italianIndefinite,
	withArticle
} from './italianArticles';
import {
	drillGloss,
	IT_SPEC,
	isRomanceDrillLanguage,
	parseRomanceDrillData,
	romanceArticle,
	romanceSkipped
} from './romance';

describe('Italian articles by the first sound (Italian plan I6)', () => {
	test('il, lo and l’ for a masculine noun; i and gli in the plural', () => {
		expect(italianDefinite('libro', 'm')).toBe('il');
		expect(italianDefinite('studente', 'm')).toBe('lo');
		expect(italianDefinite('zio', 'm')).toBe('lo');
		expect(italianDefinite('gnomo', 'm')).toBe('lo');
		expect(italianDefinite('iato', 'm')).toBe('lo');
		expect(italianDefinite('amico', 'm')).toBe("l'");
		expect(italianDefinite('hotel', 'm')).toBe("l'");
		expect(italianDefinite('libri', 'm', true)).toBe('i');
		expect(italianDefinite('studenti', 'm', true)).toBe('gli');
		expect(italianDefinite('amici', 'm', true)).toBe('gli');
	});

	test('la and l’ for a feminine noun, le in the plural; the indefinite un, uno, una, un’', () => {
		expect(italianDefinite('casa', 'f')).toBe('la');
		expect(italianDefinite('scuola', 'f')).toBe('la');
		expect(italianDefinite('amica', 'f')).toBe("l'");
		expect(italianDefinite('amiche', 'f', true)).toBe('le');
		expect(italianIndefinite('libro', 'm')).toBe('un');
		expect(italianIndefinite('amico', 'm')).toBe('un');
		expect(italianIndefinite('studente', 'm')).toBe('uno');
		expect(italianIndefinite('casa', 'f')).toBe('una');
		expect(italianIndefinite('amica', 'f')).toBe("un'");
	});

	test('the gender drill offers the definite pair, or un and un’ where both would be l’', () => {
		expect(italianGenderArticles('libro')).toEqual({ m: 'il', f: 'la' });
		expect(italianGenderArticles('zaino')).toEqual({ m: 'lo', f: 'la' });
		expect(italianGenderArticles('acqua')).toEqual({ m: 'un', f: "un'" });
	});

	test('an elided article joins the noun; another takes a space', () => {
		expect(withArticle("l'", 'amico')).toBe("l'amico");
		expect(withArticle("un'", 'amica')).toBe("un'amica");
		expect(withArticle('il', 'libro')).toBe('il libro');
		expect(withArticle('', 'libro')).toBe('libro');
	});

	test('loanwords and ps-, pn-, gn- nouns are not settled by the rule (teachers’ round 1)', () => {
		for (const w of ['hotel', 'whisky', 'yogurt', 'psicologo', 'pneumatico', 'gnocco', 'jeans'])
			expect(italianArticleUnsure(w), w).toBe(true);
		for (const w of ['SMS', 'RPG', 'S.', 'nov.', 'la notte dei tempi', 'una tantum'])
			expect(italianArticleUnsure(w), w).toBe(true);
		for (const w of ['libro', 'studente', 'amico', 'zio', 'Roma', 'effetto serra', 'essere umano'])
			expect(italianArticleUnsure(w), w).toBe(false);
	});
});

describe('parseRomanceDrillData: the Italian file', () => {
	const data = parseRomanceDrillData(itData, IT_SPEC);

	test('reads the present, imperfetto and futuro with io, tu, lui/lei, noi, voi, loro', () => {
		expect(data).not.toBeNull();
		expect(data!.language).toBe('it');
		expect(data!.verbTenses).toEqual(['present', 'imperfect', 'future']);
		expect(data!.verbFrames.future['3s']).toBe('lui/lei ___');
		expect(data!.verbFrames.present['2p']).toBe('voi ___');
		expect(isRomanceDrillLanguage('it')).toBe(true);
	});

	test('takes the article from the noun, not the file', () => {
		expect(romanceArticle(data!, 'studente', 'm', false)).toBe('lo');
		expect(romanceArticle(data!, 'studenti', 'm', true)).toBe('gli');
		expect(romanceArticle(data!, 'casa', 'f', false)).toBe('la');
	});

	test('leaves out what the teachers’ round 1 named (REVIEW-it.md)', () => {
		for (const w of ['fine', 'medico', 'email', 'soldi', 'ottobre'])
			expect(romanceSkipped(data!, 'genders', w), w).toBe(true);
		for (const w of ['dio', 'farmaco', 'coraggio']) expect(romanceSkipped(data!, 'plurals', w), w).toBe(true);
		for (const w of ['piovere', 'succedere', 'sedere'])
			expect(romanceSkipped(data!, 'verb-forms', w), w).toBe(true);
	});

	test('a drill shows the first meaning that is not archaic', () => {
		expect(drillGloss('it', ['(archaic) moral duty', 'office'])).toBe('office');
		expect(drillGloss('it', ['office'])).toBe('office');
	});
});
