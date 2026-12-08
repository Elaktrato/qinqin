// Add a dictionary (#366 part 2, the DictionaryAdd board): who a Yomitan file can be installed for, and how the
// server's read-back of the file (POST …/dictionaries/check, docs/contracts/yomitan/README.md "Scopes") reads.
import type { DictionaryCheck } from '#lib/api/dictionaries.ts';
import { dictionariesBase } from '#lib/api/dictionaries.ts';
import type { GroupView } from '#lib/api/groups.ts';
import { t } from '#lib/i18n/index.ts';
import { languageLabel } from '#lib/languages/index.ts';

export interface InstallScope {
	/** 'me' or 'group-<id>' */
	value: string;
	label: string;
	/** the import's (and the check's) route */
	base: string;
}

/**
 * installScopes: "Install for" — Me when the person may add their own dictionaries (`importDictionaries`), then each
 * active group they are a group admin of (#318). Everyone is a server admin's staged upload, not offered here.
 */
export function installScopes(canImport: boolean, groups: readonly GroupView[]): InstallScope[] {
	const out: InstallScope[] = [];
	if (canImport) out.push({ value: 'me', label: t('settings.dictionaryAdd.forMe'), base: dictionariesBase() });
	for (const g of groups) {
		if (g.role === 'groupAdmin' && g.status === 'active') {
			out.push({ value: `group-${g.id}`, label: g.name, base: dictionariesBase(g.id) });
		}
	}
	return out;
}

/** readBackRows: the "Read from your file" rows — format and what it holds, name, language with entries, licence. */
export function readBackRows(c: DictionaryCheck): { label: string; value: string }[] {
	const holds =
		c.terms > 0 && c.kanji > 0
			? t('settings.dictionaryAdd.holdsBoth')
			: c.kanji > 0
				? t('settings.dictionaryAdd.holdsKanji')
				: t('settings.dictionaryAdd.holdsTerms');
	return [
		{ label: t('settings.dictionaryAdd.format'), value: `${t('settings.dictionaryAdd.yomitan')} · ${holds}` },
		{ label: t('settings.dictionaryAdd.name'), value: c.name },
		{
			label: t('settings.dictionaryAdd.language'),
			value: `${languageLabel(c.language)} · ${t('settings.dictionaryAdd.entries', { count: c.terms + c.kanji })}`
		},
		{ label: t('settings.dictionaryAdd.licence'), value: c.attribution || c.license }
	];
}
