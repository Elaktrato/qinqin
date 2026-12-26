import { describe, expect, it as test } from 'vitest';
import frData from './fr.json';
import {
	frenchArticleUnsure,
	frenchDefinite,
	frenchDrillArticle,
	frenchElides,
	frenchGenderArticles,
	frenchIndefinite
} from './frenchArticles';
import {
	drillGloss,
	FR_SPEC,
	frenchCueBefore,
	isRomanceDrillLanguage,
	parseRomanceDrillData,
	romanceArticle,
	romanceSkipped,
	romanceVerbSkipped
} from './romance';

describe('French articles', () => {
	test('le and la, elided to l’ before a vowel or a mute h; les in the plural', () => {
		expect(frenchDefinite('chat', 'm')).toBe('le');
		expect(frenchDefinite('maison', 'f')).toBe('la');
		expect(frenchDefinite('arbre', 'm')).toBe("l'");
		expect(frenchDefinite('eau', 'f')).toBe("l'");
		expect(frenchDefinite('œil', 'm')).toBe("l'");
		expect(frenchDefinite('hôtel', 'm')).toBe("l'");
		expect(frenchDefinite('homme', 'm')).toBe("l'");
		expect(frenchDefinite('chats', 'm', true)).toBe('les');
	});

	test('an aspirated h, a y and onze keep le and la', () => {
		expect(frenchDefinite('hibou', 'm')).toBe('le');
		expect(frenchDefinite('hache', 'f')).toBe('la');
		expect(frenchDefinite('haricot', 'm')).toBe('le');
		expect(frenchDefinite('yaourt', 'm')).toBe('le');
		expect(frenchDefinite('onze', 'm')).toBe('le');
		expect(frenchElides('héros')).toBe(false);
		expect(frenchElides('heure')).toBe(true);
	});

	test('the indefinite un and une are never elided', () => {
		expect(frenchIndefinite('m')).toBe('un');
		expect(frenchIndefinite('f')).toBe('une');
		expect(frenchIndefinite('f', true)).toBe('des');
	});

	test('the gender drill offers le and la, or un and une where l’ hides the gender or the noun begins with h', () => {
		expect(frenchGenderArticles('chat')).toEqual({ m: 'le', f: 'la' });
		expect(frenchGenderArticles('eau')).toEqual({ m: 'un', f: 'une' });
		expect(frenchGenderArticles('hibou')).toEqual({ m: 'un', f: 'une' });
		expect(frenchGenderArticles('hôtel')).toEqual({ m: 'un', f: 'une' });
		expect(frenchGenderArticles('yaourt')).toEqual({ m: 'le', f: 'la' });
	});

	test('the plural drill shows the definite article, or the indefinite one before an h', () => {
		expect(frenchDrillArticle('cheval', 'm', false)).toBe('le');
		expect(frenchDrillArticle('chevaux', 'm', true)).toBe('les');
		expect(frenchDrillArticle('oiseau', 'm', false)).toBe("l'");
		expect(frenchDrillArticle('hibou', 'm', false)).toBe('un');
		expect(frenchDrillArticle('hiboux', 'm', true)).toBe('des');
	});

	test('abbreviations, initialisms and phrases with an article are not asked', () => {
		for (const w of ['SMS', 'TGV', 'M.', '3e', 'la plupart', "l'un"]) expect(frenchArticleUnsure(w), w).toBe(true);
		for (const w of ['chat', 'pomme de terre', 'grand-mère', 'Paris', 'arc-en-ciel'])
			expect(frenchArticleUnsure(w), w).toBe(false);
	});
});

describe('parseRomanceDrillData: the French file', () => {
	const data = parseRomanceDrillData(frData, FR_SPEC);

	test('reads the présent, imparfait and futur simple with je, tu, il/elle, nous, vous, ils/elles', () => {
		expect(data).not.toBeNull();
		expect(data!.language).toBe('fr');
		expect(data!.verbTenses).toEqual(['present', 'imperfect', 'future']);
		expect(data!.verbFrames.present['1s']).toBe('je ___');
		expect(data!.verbFrames.future['3p']).toBe('ils/elles ___');
		expect(isRomanceDrillLanguage('fr')).toBe(true);
		expect(isRomanceDrillLanguage('fr-FR')).toBe(true);
	});

	test('takes the article from the noun, not the file', () => {
		expect(romanceArticle(data!, 'arbre', 'm', false)).toBe("l'");
		expect(romanceArticle(data!, 'arbres', 'm', true)).toBe('les');
		expect(romanceArticle(data!, 'maison', 'f', false)).toBe('la');
	});

	test('je is j’ before a vowel or a mute h, never before an aspirated one', () => {
		expect(frenchCueBefore('je ', 'aime', 'aimer')).toBe("j'");
		expect(frenchCueBefore('je ', 'irai', 'aller')).toBe("j'");
		expect(frenchCueBefore('je ', 'vais', 'aller')).toBe('je ');
		expect(frenchCueBefore('je ', 'habite', 'habiter')).toBe("j'");
		expect(frenchCueBefore('je ', 'hais', 'haïr')).toBe('je ');
		expect(frenchCueBefore('tu ', 'aimes', 'aimer')).toBe('tu ');
	});

	test('leaves out plural forms, months, nouns for both sexes, impersonal and pronominal verbs', () => {
		for (const w of ['lunettes', 'mars', 'juge', 'madame'])
			expect(romanceSkipped(data!, 'genders', w), w).toBe(true);
		for (const w of ['riz', 'ail', 'lunettes']) expect(romanceSkipped(data!, 'plurals', w), w).toBe(true);
		for (const w of ['pleuvoir', 'asseoir', 'accueillir']) expect(romanceVerbSkipped(data!, w), w).toBe(true);
		for (const w of ['se laver', "s'appeler", 'Noël']) expect(romanceVerbSkipped(data!, w), w).toBe(true);
		for (const w of ['parler', 'finir', 'prendre', 'haïr']) expect(romanceVerbSkipped(data!, w), w).toBe(false);
	});

	test('a drill shows the first meaning that is neither archaic, historical nor of a region outside France', () => {
		expect(drillGloss('fr', ['(historical) carriage', 'car'])).toBe('car');
		expect(drillGloss('fr', ['(Quebec) breakfast', 'lunch'])).toBe('lunch');
		expect(drillGloss('fr', ['(obsolete) x', 'y'])).toBe('y');
		expect(drillGloss('fr', ['(chiefly France, Réunion, West Africa) breakfast', 'lunch'])).toBe(
			'(chiefly France, Réunion, West Africa) breakfast'
		);
		expect(drillGloss('fr', ['(outside France) x', 'y'])).toBe('y');
		expect(drillGloss('fr', ['(außerhalb Frankreichs) x', 'y'])).toBe('y');
		expect(drillGloss('fr', ['(Quebec) breakfast'])).toBe('(Quebec) breakfast');
	});
});
