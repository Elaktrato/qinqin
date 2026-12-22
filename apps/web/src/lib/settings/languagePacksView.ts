// Pure view helpers of Server admin → Packs → Languages on this server: one row per study language the bundled packs
// offer, what of it is installed, how much learners use it, and the warning before its packs go.
import type { LanguagePackRow } from '#lib/api/adminSetup.ts';
import { formatBytes } from '#lib/account/backupView.ts';
import { t } from '#lib/i18n/index.ts';

/** The state of a set of packs: all, some or none installed, with their size on disk. */
export function installState(installed: number, packs: number, bytes: number): string {
	const size = formatBytes(bytes);
	if (installed <= 0) return t('packs.languages.notInstalled', { size });
	if (installed >= packs) return t('packs.languages.installed', { size });
	return t('packs.languages.partly', { installed, packs, size });
}

function counts(row: LanguagePackRow): { workspaces: string; cards: string } {
	return {
		workspaces: t('packs.languages.workspaces', { count: row.workspaces }),
		cards: t('packs.languages.cards', { count: row.cards })
	};
}

/** How many workspaces study the language and their cards ('' when none does). */
export function usageLine(row: LanguagePackRow): string {
	if (row.workspaces <= 0) return '';
	return t('packs.languages.usage', counts(row));
}

/** Whether any of the language's packs (its meaning dictionaries too) is installed. */
export function anyInstalled(row: LanguagePackRow): boolean {
	return row.installed > 0 || row.meanings.some((m) => m.installed > 0);
}

/** The meaning languages already fully installed: they stay on while the language does. */
export function meaningsInstalled(row: LanguagePackRow): string[] {
	return row.meanings.filter((m) => m.packs > 0 && m.installed >= m.packs).map((m) => m.code);
}

/** Whether an install would add anything: a pack of the language, or of a meaning language picked, is missing. */
export function installWanted(row: LanguagePackRow, meanings: readonly string[]): boolean {
	if (row.installed < row.packs) return true;
	return row.meanings.some((m) => meanings.includes(m.code) && m.installed < m.packs);
}

/** The confirm sheet's text before the packs of `name` go: who still studies it keeps everything but the meanings. */
export function removeWarning(row: LanguagePackRow, name: string): string {
	if (row.workspaces <= 0) return t('packs.removeDialog.unused');
	return t('packs.removeDialog.inUse', { ...counts(row), language: name });
}
