// The conjugation trainer (#178; docs/contracts/conjugation/): a drill on the verbs (and Japanese adjectives) the
// learner studies. An item is word × form family (`<entryId>:<family>`); the workspace setting `conjugation` chooses
// the families. Japanese: the server conjugates (POST /api/drills/conjugation/words). German, Spanish, Portuguese,
// Russian and Lithuanian: the family is a tense of the entry's conjugation table (./tables.ts, conjugation/tables.json).
// Korean: a speech level or the connecting forms, conjugated by rule (./korean.ts).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { enabledFamilies, isConjugationFamily, tableLanguage } from '#lib/exercises/conjugationSettings.ts';
import { loadKoreanDrillData } from '../grammarData/korean';
import type { VerbClass } from '../politeForms/conjugate';
import { drillAppliesTo } from '../applies';
import { drillGloss, loadRomanceDrillData, romanceVerbSkipped } from '../grammarData/romance';
import type { DrillContext, DrillDef, DrillItem } from '../types';
import Question from './Question.svelte';
import { CONJUGATION_DRILL, conjugationItems, drillEntryIds, type ConjugationItemData } from './items';
import { koreanClassOf, koreanWord } from './korean';
import { familyLabel, familyLabelOf } from './labels';
import { tableItems, tableWord, type TableItemData, type TableWord } from './tables';
import { loadConjugationWords } from './words';

async function japaneseItems({ session, workspace, history }: DrillContext): Promise<DrillItem[]> {
	const families = enabledFamilies(workspace.settings).filter(isConjugationFamily);
	const ids = drillEntryIds(history);
	if (families.length === 0 || ids.length === 0) return [];
	const words = await loadConjugationWords(session.deps.api, ids);
	return conjugationItems(ids, words, families, history.drillAnswers ?? []);
}

async function tableLanguageItems({ session, workspace, history }: DrillContext): Promise<DrillItem[]> {
	const language = workspace.language;
	const families = enabledFamilies(workspace.settings, language);
	const ids = drillEntryIds(history);
	if (families.length === 0 || ids.length === 0) return [];
	// Portuguese, Spanish, Italian and French leave out the verbs their verb-form drill leaves out (said of no person:
	// chover; an Italian pronominal verb: chiamarsi; a French one: se laver).
	const romance = await loadRomanceDrillData(language);
	const bases = await loadEntryBases(session.caches.entryBases, ids);
	const words = new Map<number, TableWord>();
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		if (romance !== null && romanceVerbSkipped(romance, base.written)) continue;
		const word = tableWord(id, base, language, families, drillGloss(language, base.glosses));
		if (word !== null) words.set(id, word);
	}
	return tableItems(ids, words, families, history.drillAnswers ?? []);
}

async function koreanItems({ session, workspace, history }: DrillContext): Promise<DrillItem[]> {
	const language = workspace.language;
	const families = enabledFamilies(workspace.settings, language);
	const ids = drillEntryIds(history);
	if (families.length === 0 || ids.length === 0) return [];
	const data = await loadKoreanDrillData(language);
	const listed = new Map<string, VerbClass>((data?.verbs ?? []).map((v) => [v.verb, v.class]));
	const bases = await loadEntryBases(session.caches.entryBases, ids);
	const words = new Map<number, TableWord>();
	for (const id of ids) {
		const base = bases.get(id);
		const cls = base === undefined ? null : koreanClassOf(base.written, listed);
		if (base === undefined || cls === null) continue;
		const gloss = drillGloss(language, base.glosses);
		const word = koreanWord(id, base.written, cls, families, gloss, data?.otherVerbForms ?? []);
		if (word !== null) words.set(id, word);
	}
	return tableItems(ids, words, families, history.drillAnswers ?? []);
}

const korean = (language: string) => primaryLanguage(language) === 'ko';

export const conjugationDrill: DrillDef = {
	id: CONJUGATION_DRILL,
	icon: 'repeat',
	get title() {
		return t('practice.conjugation.title');
	},
	get description() {
		return t('practice.conjugation.description');
	},
	describe: (language) =>
		korean(language)
			? t('practice.conjugation.descriptionKo')
			: tableLanguage(language) === null
				? t('practice.conjugation.description')
				: t('practice.conjugation.descriptionTables'),
	appliesTo: drillAppliesTo(CONJUGATION_DRILL),
	items: (ctx) => {
		const language = ctx.workspace.language;
		if (korean(language)) return koreanItems(ctx);
		return tableLanguage(language) === null ? japaneseItems(ctx) : tableLanguageItems(ctx);
	},
	label: (item) => {
		const data = item.data as ConjugationItemData | TableItemData | undefined;
		if (data === undefined) return item.key;
		if ('kind' in data) return `${data.word.written} · ${familyLabelOf(data.word.language, data.tense)}`;
		return `${data.word.written} · ${familyLabel(data.family)}`;
	},
	question: Question
};
