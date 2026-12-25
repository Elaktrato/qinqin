// Pure view helpers of the Data tab's pack manager. The wording is
// deliberate: a licence is only ever shown "as stated by the pack", and
// nothing here says or hints that a licence was checked or is fine.

import type { InstalledPack, PackType, StagedPack, StagedTheme } from '#lib/api/packs.ts';
import type { FetchProgress } from '#lib/api/adminSpeech.ts';

import type { CatalogueRow } from '#lib/api/packages.ts';
import type { UploadProgress } from '#lib/api/upload.ts';
import { labelRecord, t, type MessageKey } from '#lib/i18n/index.ts';
import { formatNumber, formatBytes } from '#lib/i18n/format.ts';

/** The heading over a pack's licence. */
export function licenceLabel(): string {
	return t('packs.licence.label');
}
/** The note that a pack's licence was not recorded. */
export function licenceNotRecorded(): string {
	return t('packs.licence.notRecorded');
}
/** The checkbox text confirming the licence was read before installing. */
export function licenceConfirmation(): string {
	return t('packs.licence.confirmation');
}
/** The caution shown for a licence that may restrict use. */
export function licenceCautionText(): string {
	return t('packs.licence.caution');
}

export const PACK_TYPE_LABELS: Readonly<Record<PackType, string>> = labelRecord({
	dictionary: 'packs.type.dictionary',
	frequency: 'packs.type.frequency',
	levels: 'packs.type.levels',
	sentences: 'packs.type.sentences',
	grammar: 'packs.type.grammar',
	audio: 'packs.type.audio',
	components: 'packs.type.components',
	strokes: 'packs.type.strokes',
	'lemma-rules': 'packs.type.lemmaRules',
	font: 'packs.type.font',
	theme: 'packs.type.theme',
	images: 'packs.type.images',
	course: 'packs.type.course',
	origins: 'packs.type.origins',
	pitch: 'packs.type.pitch',
	speech: 'packs.type.speech',
	'glyph-forms': 'packs.type.glyphForms',
	'lemma-forms': 'packs.type.lemmaForms',
	decks: 'packs.type.decks',
	exam: 'packs.type.exam',
	families: 'packs.type.families',
	phrasebook: 'packs.type.phrasebook',
	sayings: 'packs.type.sayings',
	collocations: 'packs.type.collocations'
});

// The server's list order (docs/contracts/packages/pack-types.json).
const TYPE_ORDER: PackType[] = [
	'dictionary',
	'frequency',
	'levels',
	'sentences',
	'grammar',
	'audio',
	'components',
	'strokes',
	'lemma-rules',
	'theme',
	'font',
	'images',
	'course',
	'origins',
	'pitch',
	'speech',
	'glyph-forms',
	'lemma-forms',
	'decks',
	'exam',
	'families',
	'phrasebook',
	'sayings',
	'collocations'
];

/** packLanguages is the languages a listed pack covers: a strokes pack's list, else its one language. */
export function packLanguages(pack: InstalledPack): string[] {
	if (pack.languages && pack.languages.length > 0) return pack.languages;
	return pack.language ? [pack.language] : [];
}

/** groupPacks groups the server's list (already ordered) by type; empty groups are dropped. */
export function groupPacks(list: InstalledPack[]): { type: PackType; label: string; packs: InstalledPack[] }[] {
	return TYPE_ORDER.map((type) => ({
		type,
		label: PACK_TYPE_LABELS[type],
		packs: list.filter((p) => p.type === type)
	})).filter((g) => g.packs.length > 0);
}

/** licenceLine is the licence exactly as stored, or the not-recorded notice. */
export function licenceLine(license: string): { text: string; recorded: boolean } {
	return license.trim() === '' ? { text: licenceNotRecorded(), recorded: false } : { text: license, recorded: true };
}

// Words in a licence string that suggest restricted use. A heuristic: it
// can miss restrictive terms written in other words, and it never marks
// anything as acceptable.
const RESTRICTIVE =
	/\b(unknown|unclear|unspecified|proprietary|all rights reserved|non-?commercial|nc|research|no redistribution)\b/i;

/** licenceCaution is the advisory line for a licence that may restrict use, else null. */
export function licenceCaution(license: string): string | null {
	return RESTRICTIVE.test(license) ? licenceCautionText() : null;
}

/** replaceLines describes what installing the staged pack replaces. */
export function replaceLines(staged: StagedPack): { text: string; licenceChanged: boolean }[] {
	const old = staged.replaces;
	if (!old) return [];
	const m = staged.manifest;
	const lines = [{ text: t('packs.replace.version', { old: old.version, new: m.version }), licenceChanged: false }];
	if (old.license.trim() === '') {
		lines.push({ text: t('packs.replace.licenceNew', { licence: m.license }), licenceChanged: true });
	} else if (old.license !== m.license) {
		lines.push({
			text: t('packs.replace.licenceChanged', { old: old.license, new: m.license }),
			licenceChanged: true
		});
	} else {
		lines.push({ text: t('packs.replace.licenceSame', { licence: m.license }), licenceChanged: false });
	}
	if (old.attribution !== m.attribution) {
		lines.push({
			text: t('packs.replace.attribution', { old: old.attribution, new: m.attribution }),
			licenceChanged: false
		});
	}
	return lines;
}

/** importProgressText words a running import's progress ("3 of 12 files read"); '' when it reports none. */
export function importProgressText(p: { done: number; total: number } | undefined): string {
	if (!p || p.total <= 0) return '';
	return t('packs.review.importProgress', { done: formatNumber(p.done), total: formatNumber(p.total) });
}

/** progressText formats an upload's progress, e.g. "3.4 of 11 MB (30 %)". */
export function progressText(p: UploadProgress): string {
	if (p.total <= 0) return t('packs.progress.bytes', { count: p.loaded });
	return t('packs.progress.sizes', {
		loaded: formatBytes(p.loaded),
		total: formatBytes(p.total),
		percent: Math.min(100, Math.floor((p.loaded / p.total) * 100))
	});
}

/**
 * fetchProgressText words a running fetch of Available to install: "Downloading… 52 MB of 128 MB (40 %)", then
 * checking the files, then installing (docs/contracts/speech/fetch.json progress). '' for a fetch that is not running.
 */
export function fetchProgressText(p: FetchProgress): string {
	switch (p.state) {
		case 'fetching': {
			const percent = p.total > 0 ? Math.min(100, Math.floor((p.done / p.total) * 100)) : 0;
			return t('packs.available.downloading', {
				done: formatBytes(p.done),
				total: formatBytes(p.total),
				percent
			});
		}
		case 'verifying':
			return t('packs.available.verifying');
		case 'installing':
			return t('packs.available.installing');
		default:
			return '';
	}
}

const UNINSTALL: Record<PackType, MessageKey> = {
	dictionary: 'packs.uninstall.dictionary',
	frequency: 'packs.uninstall.frequency',
	levels: 'packs.uninstall.levels',
	sentences: 'packs.uninstall.sentences',
	grammar: 'packs.uninstall.grammar',
	components: 'packs.uninstall.components',
	strokes: 'packs.uninstall.strokes',
	'lemma-rules': 'packs.uninstall.lemmaRules',
	audio: 'packs.uninstall.audio',
	font: 'packs.uninstall.font',
	theme: 'packs.uninstall.theme',
	images: 'packs.uninstall.images',
	course: 'packs.uninstall.course',
	origins: 'packs.uninstall.origins',
	pitch: 'packs.uninstall.pitch',
	speech: 'packs.uninstall.speech',
	'glyph-forms': 'packs.uninstall.glyphForms',
	'lemma-forms': 'packs.uninstall.lemmaForms',
	decks: 'packs.uninstall.decks',
	exam: 'packs.uninstall.exam',
	families: 'packs.uninstall.families',
	phrasebook: 'packs.uninstall.phrasebook',
	sayings: 'packs.uninstall.sayings',
	collocations: 'packs.uninstall.collocations'
};

/** uninstallWarning says what an uninstall removes and what stays. */
export function uninstallWarning(type: PackType): string {
	return t(UNINSTALL[type]);
}

/** The note that packages are being built. */
export function packagesBuilding(): string {
	return t('packs.packages.building');
}
/** The note that the package state is not available. */
export function packagesUnavailable(): string {
	return t('packs.packages.unavailable');
}

/**
 * packagesOf lists the live packages the server built from an installed pack:
 * a package names its source packs, a lexicon several of them. Tombstones
 * (uninstalled packages) are left out.
 */
export function packagesOf(pack: InstalledPack, rows: readonly CatalogueRow[]): CatalogueRow[] {
	return rows.filter((r) => r.state !== 'deleted' && r.sources.some((s) => s.packId === pack.packId));
}

/**
 * packageLine describes one package for the pack list: revision, size in MB
 * and state, or that its first build is pending or failed. `error` is the
 * build error text an administrator's catalogue carries.
 */
export function packageLine(row: CatalogueRow): { text: string; error: string | null } {
	const error = row.error ?? null;
	switch (row.state) {
		case 'ready':
			return {
				text: t('packs.package.ready', {
					id: row.id,
					revision: row.revision,
					size: formatBytes(row.bytes)
				}),
				error
			};
		case 'building':
			return { text: t('packs.package.building', { id: row.id }), error };
		case 'failed':
			return { text: t('packs.package.failed', { id: row.id }), error };
		default:
			return { text: t('packs.package.removed', { id: row.id }), error };
	}
}

// The staged review of a theme pack: the measured contrast per theme, the
// result always in words (never by colour alone). Reported, never enforced.

const COLOR_NAMES: Record<string, MessageKey> = {
	text: 'packs.contrast.color.text',
	muted: 'packs.contrast.color.muted',
	raised: 'packs.contrast.color.raised',
	bad: 'packs.contrast.color.bad',
	onAccent: 'packs.contrast.color.onAccent',
	panel: 'packs.contrast.color.panel',
	chrome: 'packs.contrast.color.chrome',
	gradeAgain: 'packs.contrast.color.gradeAgain',
	gradeHard: 'packs.contrast.color.gradeHard',
	gradeGood: 'packs.contrast.color.gradeGood',
	gradeEasy: 'packs.contrast.color.gradeEasy'
};

function colorName(key: string): string {
	if (key.startsWith('accent:')) return t('packs.contrast.color.accent', { name: key.slice('accent:'.length) });
	const known = COLOR_NAMES[key];
	return known ? t(known) : key;
}

function ratioText(ratio: number, digits: number): string {
	return t('packs.contrast.ratio', {
		ratio: formatNumber(ratio, { minimumFractionDigits: digits, maximumFractionDigits: 2 })
	});
}

export interface ContrastRow {
	pair: string;
	ratio: string;
	needed: string;
	result: string;
	pass: boolean;
}

/** contrastView: one staged theme's caption and table rows. */
export function contrastView(theme: StagedTheme): { caption: string; rows: ContrastRow[] } {
	const name = theme.family ? t('packs.contrast.familyName', { family: theme.family, name: theme.name }) : theme.name;
	const scheme = theme.scheme === 'dark' ? t('packs.contrast.scheme.dark') : t('packs.contrast.scheme.light');
	const result =
		theme.failing === 0 ? t('packs.contrast.allPassTheme') : t('packs.contrast.failing', { count: theme.failing });
	return {
		caption: t('packs.contrast.caption', { name, scheme, result }),
		rows: theme.checks.map((c) => ({
			pair: t('packs.contrast.pair', { fg: colorName(c.fg), bg: colorName(c.bg) }),
			ratio: ratioText(c.ratio, 2),
			needed: ratioText(c.min, 0),
			result: c.pass ? t('packs.contrast.pass') : t('packs.contrast.below'),
			pass: c.pass
		}))
	};
}

/** contrastSummary: the pack's failing checks in all, with the note that a failing pack may still be installed. */
export function contrastSummary(themes: readonly StagedTheme[]): string {
	const failing = themes.reduce((n, th) => n + th.failing, 0);
	if (failing === 0) return t('packs.contrast.allPass');
	return `${t('packs.contrast.failing', { count: failing })} ${t('packs.contrast.note')}`;
}
