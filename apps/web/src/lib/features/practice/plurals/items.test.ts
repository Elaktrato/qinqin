import { describe, expect, it } from 'vitest';
import { parsePtDrillData } from '../grammarData/portuguese';
import pt from '../grammarData/pt.json';
import { ptBase } from '../grammarData/testing/ptBase';
import es from '../grammarData/es.json';
import { ES_SPEC, parseRomanceDrillData } from '../grammarData/romance';
import { esBase } from '../grammarData/testing/esBase';
import { esPluralCandidates, isRight, pluralCandidates, pluralItems } from './items';

const data = parsePtDrillData(pt)!;
const noun = (id: number, written: string, gender: string, plural: string[], glosses: string[] = []) =>
	ptBase(id, written, { pos: 'noun', gender, plural }, { glosses });

describe('pluralCandidates', () => {
	it('makes the -ão plurals of every rule', () => {
		expect(pluralCandidates('cão')).toEqual(['cões', 'cães', 'cãos']);
	});

	it('makes the -l plurals by the vowel before the l, with no second accent', () => {
		expect(pluralCandidates('animal')).toEqual(['animais', 'animales', 'animals']);
		expect(pluralCandidates('papel')).toEqual(['papéis', 'papeis', 'papeles', 'papels']);
		expect(pluralCandidates('nível')).toEqual(['níveis', 'níveles', 'nívels']);
		expect(pluralCandidates('lençol')).toEqual(['lençóis', 'lençois', 'lençoles', 'lençols']);
		expect(pluralCandidates('azul')).toEqual(['azuis', 'azules', 'azuls']);
		expect(pluralCandidates('barril')).toEqual(['barris', 'barreis', 'barriles', 'barrils']);
		expect(pluralCandidates('fácil')).toEqual(['fácis', 'fáceis', 'fáciles', 'fácils']);
	});

	it('makes the -m plurals', () => {
		expect(pluralCandidates('homem')).toEqual(['homens', 'homems', 'homemes']);
		expect(pluralCandidates('jardim')).toEqual(['jardins', 'jardims', 'jardimes']);
	});

	it('has none for another ending', () => {
		expect(pluralCandidates('casa')).toBeNull();
		expect(pluralCandidates('mar')).toBeNull();
	});
});

describe('pluralItems', () => {
	const bases = new Map([
		[1, noun(1, 'cão', 'm', ['cães'], ['dog'])],
		[2, noun(2, 'mão', 'f', ['mãos'])],
		[3, noun(3, 'casa', 'f', ['casas'])],
		[4, noun(4, 'vulcão', 'm', ['vulcões', 'vulcãos'])],
		[5, noun(5, 'juiz', 'common', ['juízes'])],
		[6, ptBase(6, 'azul', { pos: 'adjective', plural: ['azuis'] })],
		[7, noun(7, 'papel', 'm', ['papéis'])],
		[8, noun(8, 'homem', 'm', ['homens'])],
		[9, noun(9, 'ar condicionado', 'm', ['ares condicionados'])],
		[10, noun(10, 'mapa', 'common', ['mapas'])]
	]);

	it('asks the nouns with one gender, one plural and an asked ending, in the order given', () => {
		const items = pluralItems([8, 1, 2, 3, 4, 5, 6, 7, 9, 10], bases, data);
		expect(items.map((i) => i.key)).toEqual(['8', '1', '2', '7']);
		const cao = items[1].data!;
		expect(cao).toMatchObject({ written: 'cão', gender: 'm', gloss: 'dog', article: 'o', pluralArticle: 'os' });
		expect(cao.answer).toBe('cães');
		expect([...cao.choices].sort()).toEqual(['cães', 'cãos', 'cões']);
		expect(items[2].data).toMatchObject({ article: 'a', pluralArticle: 'as', answer: 'mãos' });
		expect(items[3].data!.choices).toHaveLength(4);
	});

	it('keeps the choices of an item in one order', () => {
		const a = pluralItems([1], bases, data)[0].data!.choices;
		const b = pluralItems([1], bases, data)[0].data!.choices;
		expect(a).toEqual(b);
	});

	it('never offers one of the noun’s own forms as a wrong choice', () => {
		const leao = new Map([
			[1, ptBase(1, 'leão', { pos: 'noun', gender: 'm', plural: ['leões'], feminine: ['leoa'] })]
		]);
		expect(pluralItems([1], leao, data)[0].data!.choices.sort()).toEqual(['leães', 'leãos', 'leões']);
		const pao = new Map([
			[1, ptBase(1, 'pão', { pos: 'noun', gender: 'm', plural: ['pães'], feminine: ['pões'] })]
		]);
		expect(pluralItems([1], pao, data)).toEqual([]);
	});

	it('leaves out the entry with the plural its skip list names (cão:cãos), not the other', () => {
		const cao = new Map([
			[1, noun(1, 'cão', 'm', ['cães'], ['dog'])],
			[2, noun(2, 'cão', 'm', ['cãos'], ['khan'])]
		]);
		expect(pluralItems([1, 2], cao, data).map((i) => i.key)).toEqual(['1']);
	});

	it('leaves out a word of its skip lists', () => {
		const skipping = { ...data, skip: { ...data.skip, plurals: new Set(['cão']) } };
		expect(pluralItems([1, 2], bases, skipping).map((i) => i.key)).toEqual(['2']);
	});

	it('is right only for the plural', () => {
		const [cao] = pluralItems([1], bases, data);
		expect(isRight(cao.data!, 'cães')).toBe(true);
		expect(isRight(cao.data!, 'cões')).toBe(false);
	});
});

describe('Spanish plurals (#207)', () => {
	const spanish = parseRomanceDrillData(es, ES_SPEC)!;
	const esNoun = (id: number, written: string, gender: string, plural: string[], ipa?: string) =>
		esBase(id, written, { pos: 'noun', gender, plural }, { glosses: [`${written} (gloss)`], ipa });

	it('makes the plurals of a word ending in a consonant: -es with and without its accents, -z as -ces; -s a filler', () => {
		expect(esPluralCandidates('luz')).toEqual({ errors: ['luces', 'luces', 'luzes'], fillers: ['luzs'] });
		expect(esPluralCandidates('lápiz')).toEqual({ errors: ['lápices', 'lapices', 'lápizes'], fillers: ['lápizs'] });
		expect(esPluralCandidates('canción')).toEqual({ errors: ['canciónes', 'canciones'], fillers: ['cancións'] });
		expect(esPluralCandidates('árbol')).toEqual({ errors: ['árboles', 'arboles'], fillers: ['árbols'] });
		expect(esPluralCandidates('examen')).toEqual({ errors: ['examenes', 'examenes'], fillers: ['examens'] });
	});

	it('has none for a word ending in a vowel, -s or -x', () => {
		expect(esPluralCandidates('casa')).toBeNull();
		expect(esPluralCandidates('menú')).toBeNull();
		expect(esPluralCandidates('lunes')).toBeNull();
		expect(esPluralCandidates('tórax')).toBeNull();
	});

	const bases = new Map([
		[1, esNoun(1, 'luz', 'f', ['luces'])],
		[2, esNoun(2, 'canción', 'f', ['canciones'])],
		[3, esNoun(3, 'examen', 'm', ['exámenes'])],
		[4, esNoun(4, 'árbol', 'm', ['árboles'])],
		[5, esNoun(5, 'ciudad', 'f', ['ciudades'])],
		[6, esNoun(6, 'tren', 'm', ['trenes'])],
		[7, esNoun(7, 'casa', 'f', ['casas'])],
		[8, esNoun(8, 'estudiante', 'common', ['estudiantes'])],
		[9, esNoun(9, 'haz', 'f', ['haces'], '/ˈaθ/')]
	]);

	it('asks a plural that changes a letter or an accent, with el/los or la/las; a plain -es gives too few choices', () => {
		const items = pluralItems([1, 2, 3, 4, 5, 6, 7, 8, 9], bases, spanish);
		expect(items.map((i) => i.key)).toEqual(['1', '2', '3', '4']);
		expect(items[0].data).toMatchObject({ language: 'es', article: 'la', pluralArticle: 'las', answer: 'luces' });
		expect([...items[0].data!.choices].sort()).toEqual(['luces', 'luzes', 'luzs']);
		expect(items[2].data).toMatchObject({ article: 'el', pluralArticle: 'los', answer: 'exámenes' });
		expect([...items[2].data!.choices].sort()).toEqual(['examenes', 'examens', 'exámenes']);
		expect([...items[3].data!.choices].sort()).toEqual(['arboles', 'árboles', 'árbols']);
	});

	it('offers the plain -s form only when fewer than three choices are left without it (teachers’ round 1)', () => {
		const lapiz = new Map([[1, esNoun(1, 'lápiz', 'm', ['lápices'])]]);
		const [item] = pluralItems([1], lapiz, spanish);
		expect([...item.data!.choices].sort()).toEqual(['lapices', 'lápices', 'lápizes']);
		const regimen = new Map([[1, esNoun(1, 'régimen', 'm', ['regímenes'])]]);
		expect([...pluralItems([1], regimen, spanish)[0].data!.choices].sort()).toEqual([
			'regimenes',
			'regímenes',
			'régimenes'
		]);
	});

	it('shows the first meaning not labelled archaic or of Latin America', () => {
		const cancion = new Map([
			[
				1,
				esBase(
					1,
					'canción',
					{ pos: 'noun', gender: 'f', plural: ['canciones'] },
					{ glosses: ['(archaic) poem', 'song'] }
				)
			]
		]);
		expect(pluralItems([1], cancion, spanish)[0].data!.gloss).toBe('song');
	});

	it('leaves out a feminine noun that takes el (its IPA begins with a stressed a): never la haz', () => {
		expect(pluralItems([9], bases, spanish)).toEqual([]);
	});
});
