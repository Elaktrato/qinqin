// The conjugation drill in Korean (docs/contracts/conjugation/tables.json `korean`): the verbs and adjectives the
// learner studies that the Korean drill data lists with their class (grammarData/ko.json, the polite-form drill's
// verbs) and every studied word in -하다 (the 하 class, all regular), conjugated by rule (politeForms/conjugate.ts).
// The families are the polite style (해요체: present 먹어요, past 먹었어요), the formal style (합니다체: present 먹습니다,
// past 먹었습니다) and the connecting forms (-고: 먹고; -아서/-어서: 먹어서); the slots of a family are its tenses or
// endings, asked in turn as a table language's persons (./tables.ts). The formal present takes -ㅂ니다 after a vowel
// (갑니다, 씁니다, 모릅니다), drops a final ㄹ before it (삽니다) and takes -습니다 after another consonant (먹습니다,
// 덥습니다, 듣습니다, 그렇습니다); the formal past is the polite past with -습니다 for -어요 (먹었습니다); -고 follows
// the dictionary stem (살고, 덥고); -아서/-어서 follows the 아/어 form (더워서, 해서).

import { KOREAN_FAMILIES } from '#lib/exercises/conjugationSettings.ts';
import { composeSyllable, decomposeSyllable } from '#lib/languages/hangul.ts';
import { infinitive, mistakes, pastOf, presentOf, type VerbClass } from '../politeForms/conjugate';
import type { TableWord } from './tables';

type KoreanFamily = (typeof KOREAN_FAMILIES)[number];

/** The slots of each Korean family (lib/exercises/conjugationSettings.ts KOREAN_FAMILIES), in question order. */
export const KOREAN_SLOTS: Readonly<Record<KoreanFamily, readonly string[]>> = {
	polite: ['present', 'past'],
	formal: ['present', 'past'],
	connective: ['and', 'so']
};

/** The formal present (합니다체) of a stem: -ㅂ니다 after a vowel, ㄹ dropped before it, -습니다 after a consonant. */
function formalPresent(stem: string): string | null {
	const chars = [...stem];
	const last = decomposeSyllable(chars.at(-1) ?? '');
	if (last === null) return null;
	const head = chars.slice(0, -1).join('');
	if (last.final === '' || last.final === 'ㄹ') {
		const syllable = composeSyllable(last.initial, last.medial, 'ㅂ');
		return syllable === null ? null : `${head}${syllable}니다`;
	}
	return `${stem}습니다`;
}

/** koreanForms: a verb's forms by family and slot, or null where the verb does not fit its class. */
export function koreanForms(verb: string, cls: VerbClass): Record<KoreanFamily, Record<string, string>> | null {
	const inf = infinitive(verb, cls);
	const stem = verb.endsWith('다') ? verb.slice(0, -1) : '';
	if (inf === null || stem === '') return null;
	const past = pastOf(inf);
	const formal = formalPresent(stem);
	if (past === null || formal === null || !past.endsWith('어요')) return null;
	return {
		polite: { present: presentOf(inf), past },
		formal: { present: formal, past: `${past.slice(0, -2)}습니다` },
		connective: { and: `${stem}고`, so: `${inf}서` }
	};
}

/**
 * The uncontracted 아/어 form where Korean contracts by choice and both spellings are standard (보아, 주어, 배우어, 되어,
 * 마시어; 하여 for 해), or null: a regular vowel-final stem in ㅗ (not 오, 와 only), ㅜ, ㅚ or ㅣ, and the 하 class.
 */
function uncontracted(stem: string, cls: VerbClass): string | null {
	const last = decomposeSyllable([...stem].at(-1) ?? '');
	if (last === null || last.final !== '') return null;
	if (cls === '하') return `${stem}여`;
	if (cls !== 'regular') return null;
	if (last.medial === 'ㅗ' && last.initial !== 'ㅇ') return `${stem}아`;
	return 'ㅜㅚㅣ'.includes(last.medial) ? `${stem}어` : null;
}

/** The past stem of a 아/어/여 form: 보아 → 보았, 하여 → 하였. */
function pastStem(form: string): string | null {
	const chars = [...form];
	const last = decomposeSyllable(chars.at(-1) ?? '');
	const syllable = last === null ? null : composeSyllable(last.initial, last.medial, 'ㅆ');
	return syllable === null ? null : `${chars.slice(0, -1).join('')}${syllable}`;
}

/**
 * koreanAccepted: the other standard spellings of a verb's forms, accepted when typed (never shown): the uncontracted
 * ones (보아요, 보았어요, 보았습니다, 보아서; 공부하여요, 공부하였습니다), by family and slot; none for most verbs.
 */
export function koreanAccepted(verb: string, cls: VerbClass): Record<KoreanFamily, Record<string, string[]>> {
	const stem = verb.endsWith('다') ? verb.slice(0, -1) : '';
	const open = stem === '' ? null : uncontracted(stem, cls);
	const past = open === null ? null : pastStem(open);
	if (open === null || past === null) return { polite: {}, formal: {}, connective: {} };
	return {
		polite: { present: [`${open}요`], past: [`${past}어요`] },
		formal: { past: [`${past}습니다`] },
		connective: { so: [`${open}서`] }
	};
}

/**
 * koreanMistakes: the learner's wrong forms offered beside the right one after "Show choices", from the polite-form
 * drill's mistakes (politeForms/conjugate.ts) less the real forms of another verb (`otherVerbForms`, 나요 of 나다 for
 * 낫다): the polite ones as they are, the formal past from the polite past's (덥었어요 → 덥었습니다), -아서/-어서 from the
 * polite present's (덥어요 → 덥어서). The formal present and -고 have none.
 */
function koreanMistakes(
	verb: string,
	cls: VerbClass,
	otherVerbForms: readonly string[]
): Record<KoreanFamily, Record<string, string[]>> {
	const real = (m: string) => !otherVerbForms.includes(m);
	const present = mistakes(verb, cls, 'present').filter(real);
	const past = mistakes(verb, cls, 'past').filter(real);
	return {
		polite: { present, past },
		formal: { past: past.filter((m) => m.endsWith('어요')).map((m) => `${m.slice(0, -2)}습니다`) },
		connective: { so: present.filter((m) => m.endsWith('요')).map((m) => `${m.slice(0, -1)}서`) }
	};
}

/** koreanClassOf: a studied word's class: the drill data's, else 하 for a word in -하다, else none (not asked). */
export function koreanClassOf(written: string, listed: ReadonlyMap<string, VerbClass>): VerbClass | null {
	const known = listed.get(written);
	if (known !== undefined) return known;
	return written.endsWith('하다') ? '하' : null;
}

/** koreanWord: a studied verb as a word of the drill with the families switched on, or null. */
export function koreanWord(
	id: number,
	written: string,
	cls: VerbClass,
	families: readonly string[],
	gloss: string,
	otherVerbForms: readonly string[] = []
): TableWord | null {
	const forms = koreanForms(written, cls);
	if (forms === null) return null;
	const accepted = koreanAccepted(written, cls);
	const wrong = koreanMistakes(written, cls, otherVerbForms);
	const tenses: TableWord['tenses'] = {};
	for (const family of KOREAN_FAMILIES) {
		if (!families.includes(family)) continue;
		tenses[family] = KOREAN_SLOTS[family].map((slot) => ({
			person: slot,
			forms: [forms[family][slot], ...(accepted[family][slot] ?? [])],
			wrong: wrong[family][slot] ?? []
		}));
	}
	if (Object.keys(tenses).length === 0) return null;
	// The connecting forms are only typed: their labels name the ending (and, -고), so recognising them is no test.
	return { id, written, gloss, language: 'ko', tenses, produceOnly: ['connective'] };
}
