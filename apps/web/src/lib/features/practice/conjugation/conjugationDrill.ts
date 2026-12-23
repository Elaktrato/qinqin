// The conjugation trainer (#178; docs/contracts/conjugation/): a drill on the verbs (and Japanese adjectives) the
// learner studies. An item is word × form family (`<entryId>:<family>`); the workspace setting `conjugation` chooses
// the families. Japanese: the server conjugates (POST /api/drills/conjugation/words). German, Spanish, Portuguese,
// Russian and Lithuanian: the family is a tense of the entry's conjugation table (./tables.ts, conjugation/tables.json).

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { tenseLabel } from '#lib/entry/tenseLabels.ts';
import type { Tense } from '#lib/entry/inflection.ts';
import { t } from '#lib/i18n/index.ts';
import { enabledFamilies, isConjugationFamily, tableLanguage } from '#lib/exercises/conjugationSettings.ts';
import { drillAppliesTo } from '../applies';
import { drillGloss, loadRomanceDrillData, romanceSkipped } from '../grammarData/romance';
import type { DrillContext, DrillDef, DrillItem } from '../types';
import Question from './Question.svelte';
import { CONJUGATION_DRILL, conjugationItems, studiedEntryIds, type ConjugationItemData } from './items';
import { familyLabel } from './labels';
import { tableItems, tableWord, type TableItemData, type TableWord } from './tables';
import { loadConjugationWords } from './words';

async function japaneseItems({ session, workspace, history }: DrillContext): Promise<DrillItem[]> {
	const families = enabledFamilies(workspace.settings).filter(isConjugationFamily);
	const ids = studiedEntryIds(history);
	if (families.length === 0 || ids.length === 0) return [];
	const words = await loadConjugationWords(session.deps.api, ids);
	return conjugationItems(ids, words, families, history.drillAnswers ?? []);
}

async function tableLanguageItems({ session, workspace, history }: DrillContext): Promise<DrillItem[]> {
	const language = workspace.language;
	const families = enabledFamilies(workspace.settings, language);
	const ids = studiedEntryIds(history);
	if (families.length === 0 || ids.length === 0) return [];
	// Portuguese and Spanish leave out the verbs their verb-form drill leaves out (said of no person: chover).
	const romance = await loadRomanceDrillData(language);
	const bases = await loadEntryBases(session.caches.entryBases, ids);
	const words = new Map<number, TableWord>();
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		if (romance !== null && romanceSkipped(romance, 'verb-forms', base.written)) continue;
		const word = tableWord(id, base, language, families, drillGloss(language, base.glosses));
		if (word !== null) words.set(id, word);
	}
	return tableItems(ids, words, families, history.drillAnswers ?? []);
}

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
		tableLanguage(language) === null
			? t('practice.conjugation.description')
			: t('practice.conjugation.descriptionTables'),
	appliesTo: drillAppliesTo(CONJUGATION_DRILL),
	items: (ctx) => (tableLanguage(ctx.workspace.language) === null ? japaneseItems(ctx) : tableLanguageItems(ctx)),
	label: (item) => {
		const data = item.data as ConjugationItemData | TableItemData | undefined;
		if (data === undefined) return item.key;
		if ('kind' in data) return `${data.word.written} · ${tenseLabel(data.word.language, data.tense as Tense)}`;
		return `${data.word.written} · ${familyLabel(data.family)}`;
	},
	question: Question
};
