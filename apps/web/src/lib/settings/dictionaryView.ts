// How Settings words a dictionary (#366 SettingsData, #397 DictionaryDetail).
import type { Dictionary } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';
import { languageName } from '#lib/i18n/format.ts';
import { glossLanguageOf } from '#lib/workspace/dictionaryPrefs.ts';

/** dictionaryScopeLabel: who it is installed for — everyone, the group's name, or only you (#318). */
export function dictionaryScopeLabel(d: Pick<Dictionary, 'scope' | 'groupName'>): string {
	if (d.scope === 'personal') return t('settings.dictionary.scopePersonal');
	if (d.scope === 'group') return d.groupName || t('settings.dictionary.scopeGroup');
	return t('settings.dictionary.scopeServer');
}

/** dictionaryGlossLanguage: the language its meanings are written in, named in the interface language ("Spanish"). */
export function dictionaryGlossLanguage(d: Pick<Dictionary, 'id' | 'glossLanguage'>): string {
	return languageName(glossLanguageOf(d));
}

/** dictionaryRowSub: a dictionary row's second line: who it is installed for and its meaning language. */
export function dictionaryRowSub(d: Pick<Dictionary, 'id' | 'scope' | 'groupName' | 'glossLanguage'>): string {
	return t('settings.dictionary.rowSub', {
		scope: dictionaryScopeLabel(d),
		meanings: t('settings.dictionary.meaningsInLanguage', { language: dictionaryGlossLanguage(d) })
	});
}
