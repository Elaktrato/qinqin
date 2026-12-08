// How Settings words a dictionary (#366 SettingsData, #397 DictionaryDetail).
import type { Dictionary } from '#lib/api/types.ts';
import { t } from '#lib/i18n/index.ts';

/** dictionaryScopeLabel: who it is installed for — everyone, the group's name, or only you (#318). */
export function dictionaryScopeLabel(d: Pick<Dictionary, 'scope' | 'groupName'>): string {
	if (d.scope === 'personal') return t('settings.dictionary.scopePersonal');
	if (d.scope === 'group') return d.groupName || t('settings.dictionary.scopeGroup');
	return t('settings.dictionary.scopeServer');
}
