// Pure data assembly for the Sources page: the pack tables' rows and
// notes from the API, the feature credits from the core features (lib/features),
// and the app's own credits. The page only renders what this returns.

import type { SentencePack } from '#lib/api/packs.ts';
import type { ThemePack } from '#lib/api/themes.ts';
import type { ComponentPack, LemmaPack, StrokePack } from '#lib/api/types.ts';
import type { GlyphFormPack, OriginPack } from '#lib/api/origins.ts';
import type { FamilyPack } from '#lib/api/families.ts';
import type { SayingPack } from '#lib/api/sayings.ts';
import type { CollocationPack } from '#lib/api/collocations.ts';
import type { PitchPack } from '#lib/api/pitch.ts';
import type { FontList } from '#lib/api/fonts.ts';
import type { SpeechStatus } from '#lib/api/speech.ts';
import { t } from '#lib/i18n/index.ts';
import { licenseUrl } from '#lib/sources/licenses.ts';
import { localLicensePath, type LicenseText, type SourceCredit } from './credits';
import { cjkLang, parseNotice, safeHref, type NoticeParagraph } from './notice';

/** The fields of a pack (dictionary, frequency list, level list) the page shows. */
export interface PackSource {
	id: number;
	name: string;
	language?: string;
	version?: string;
	license?: string;
	attribution?: string;
	notice?: string;
}

/** sentencePackSources adapts GET /api/sentence-packs rows (string ids) to PackSource. */
export function sentencePackSources(list: SentencePack[]): PackSource[] {
	return list.map((p, i) => ({
		id: i,
		name: p.name,
		language: p.language,
		version: p.version,
		license: p.license,
		attribution: p.attribution,
		notice: p.notice
	}));
}

/**
 * componentsSection is the Sources page's "Character components" block: the
 * table of GET /api/component-packs. It shows only while a pack is installed,
 * or on a load error (so the retry is reachable).
 */
export function componentsSection(list: ComponentPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'components',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * lemmaSection is the Sources page's "Lemmatizer rules" block: the table of
 * GET /api/lemma-packs. It shows only while a pack is installed, or on a load
 * error (so the retry is reachable).
 */
export function lemmaSection(list: LemmaPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'lemma',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * pitchSection is the Sources page's "Pitch accent" block (#182): the table of GET /api/pitch-packs with
 * each pack's notice. It shows only while a pack is installed, or on a load error (so the retry is reachable).
 */
export function pitchSection(list: PitchPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'pitch',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * familiesSection is the Sources page's "Word families" block (docs/contracts/families/): the table of GET
 * /api/family-packs with each pack's notice. It shows only while a pack is installed, or on a load error (so the retry
 * is reachable).
 */
export function familiesSection(list: FamilyPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'families',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * collocationsSection is the Sources page's "Words that go together" block (docs/contracts/collocations/): the table
 * of GET /api/collocation-packs with each pack's notice. It shows only while a pack is installed, or on a load error
 * (so the retry is reachable).
 */
export function collocationsSection(list: CollocationPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'collocations',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * sayingsSection is the Sources page's "Sayings and idioms" block (docs/contracts/sayings/): the table of GET
 * /api/saying-packs with each pack's notice. It shows only while a pack is installed, or on a load error (so the retry
 * is reachable).
 */
export function sayingsSection(list: SayingPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'sayings',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * originsSection is the Sources page's "Character origins" block (#230): the table of GET /api/origin-packs with
 * each pack's notice. It shows only while a pack is installed, or on a load error (so the retry is reachable).
 */
export function originsSection(list: OriginPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'origins',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.language,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * glyphFormsSection is the Sources page's "Historical character forms" block (#312): the table of GET
 * /api/glyph-form-packs with each pack's notice. It shows only while a pack is installed, or on a load error.
 */
export function glyphFormsSection(list: GlyphFormPack[], error: string): { show: boolean; table: PackTable } {
	const table = packTable(
		'glyph-forms',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	return { show: error !== '' || list.length > 0, table };
}

/**
 * speechSection is the Sources page's "Natural voice" block (id `sources-speech`, linked from Settings → Audio): the
 * table of the speech packs GET /api/speech says this server speaks with (one row per language, the pack's licence
 * and attribution as stated), and the credits of the models and the code that runs them (`credits`, always shown:
 * the front ends are in every server). `status` is null while unknown (signed out, or not asked yet).
 */
export function speechSection(
	status: SpeechStatus | null,
	credits: readonly SourceCredit[]
): { table: PackTable; offered: boolean; credits: CreditView[] } {
	const languages = status?.enabled ? status.languages : [];
	// Every pack once: a Kokoro language has one, a Piper language one per installed voice.
	const packs = languages.flatMap((l) =>
		[l.pack, ...Object.values(l.packs ?? {})]
			.filter((p, i, all) => all.findIndex((q) => q.id === p.id) === i)
			.map((p) => ({ lang: l.lang, p }))
	);
	const table = packTable(
		'speech',
		packs.map(({ lang, p }, i) => ({
			id: i,
			name: p.id,
			language: lang,
			version: p.version,
			license: p.licence,
			attribution: p.attribution
		}))
	);
	return { table, offered: languages.length > 0, credits: credits.map(creditView) };
}

/** Where the Arphic Public License text ships in apps/web/static (the stroke data's licence). */
const ARPHIC_TEXT = '/ARPHICPL.TXT';

/**
 * strokesSection is the Sources page's "Stroke data" block: the table of GET
 * /api/stroke-packs, with the licence text link for the Arphic Public License.
 * It shows only while a pack is installed, or on a load error.
 */
export function strokesSection(
	list: StrokePack[],
	error: string
): { show: boolean; table: PackTable; licenseHref: Record<number, string> } {
	const table = packTable(
		'strokes',
		list.map((p, i) => ({
			id: i,
			name: p.name,
			language: p.languages[0] ?? '',
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	const licenseHref: Record<number, string> = {};
	list.forEach((p, i) => {
		if (/arphic public license/i.test(p.license) && localLicensePath(ARPHIC_TEXT) !== null)
			licenseHref[i] = ARPHIC_TEXT;
	});
	return { show: error !== '' || list.length > 0, table, licenseHref };
}

/**
 * themesSection is the Sources page's "Themes" block: every theme pack of GET
 * /api/themes (built-in packs first, as the answer orders them) with the
 * names of its themes and whether it is built into the app. It shows while a
 * pack is listed (the built-ins always are), or on a load error.
 */
export function themesSection(
	answer: { themes: readonly { id: string; name: string }[]; packs: readonly ThemePack[] },
	error: string
): {
	show: boolean;
	table: PackTable;
	themeNames: Record<number, string>;
	builtin: Record<number, boolean>;
	licenseTexts: { key: number; label: string; text: string }[];
} {
	const names = new Map(answer.themes.map((th) => [th.id, th.name]));
	const table = packTable(
		'themes',
		answer.packs.map((p, i) => ({
			id: i,
			name: p.name,
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	const themeNames: Record<number, string> = {};
	const builtin: Record<number, boolean> = {};
	answer.packs.forEach((p, i) => {
		themeNames[i] = p.themes
			.map((id) => names.get(id))
			.filter((n): n is string => n !== undefined)
			.join(', ');
		builtin[i] = p.builtin;
	});
	const licenseTexts = answer.packs.flatMap((p, i) =>
		p.licenseText === ''
			? []
			: [
					{
						key: i,
						label: t('sources.themes.licenseText', { name: p.name, license: p.license }),
						text: p.licenseText
					}
				]
	);
	return { show: error !== '' || answer.packs.length > 0, table, themeNames, builtin, licenseTexts };
}

/**
 * fontsSection is the Sources page's "Fonts" block: one row per installed
 * font pack from GET /api/fonts (licence linked when known), its notice,
 * and a line naming the face each hanzi or kanji pack modifies (the slices
 * are renamed modified versions under the OFL). A Latin reading font pack
 * (#234, script Latn) is its authors' files unmodified: no such line, and
 * `latinPacks` adds the page's note about them. A Cyrillic pack (#713) has no
 * such line either (its own notice says what it is) and counts as Russian. The IPA pack (#739, script Latn) is a
 * modified version, so it has the line, and no language. Shown while a pack is
 * installed, or on a load error.
 */
export function fontsSection(
	list: FontList,
	error: string
): { show: boolean; table: PackTable; licenseHref: Record<number, string>; modified: string[]; latinPacks: boolean } {
	const scriptsOf = (packId: string) => list.faces.filter((f) => f.packId === packId).map((f) => f.script);
	const only = (packId: string, script: string) => {
		const scripts = scriptsOf(packId);
		return scripts.length > 0 && scripts.every((s) => s === script);
	};
	// The IPA face (#739) is Latin too, but a modified version (subset, renamed) of no one language.
	const latin = (packId: string) =>
		only(packId, 'Latn') && list.faces.every((f) => f.packId !== packId || f.face !== 'ipa');
	// The Cyrillic packs (#713) are their authors' files too (compressed to WOFF2, nothing else changed).
	const cyrillic = (packId: string) => only(packId, 'Cyrl');
	const language = (packId: string) => {
		const scripts = scriptsOf(packId);
		if (scripts.length === 0 || only(packId, 'Latn')) return '';
		if (cyrillic(packId)) return 'ru';
		if (scripts.includes('Cyrl')) return '';
		return scripts.every((s) => s === 'Jpan') ? 'ja' : scripts.every((s) => s !== 'Jpan') ? 'zh' : '';
	};
	const table = packTable(
		'fonts',
		list.packs.map((p, i) => ({
			id: i,
			name: p.name,
			language: language(p.packId),
			version: p.version,
			license: p.license,
			attribution: p.attribution,
			notice: p.notice
		}))
	);
	const licenseHref: Record<number, string> = {};
	const modified: string[] = [];
	list.packs.forEach((p, i) => {
		const href = licenseUrl(p.license);
		if (href) licenseHref[i] = href;
		const originals = [...new Set(list.faces.filter((f) => f.packId === p.packId).map((f) => f.original))];
		if (originals.length > 0 && !latin(p.packId) && !cyrillic(p.packId))
			modified.push(t('sources.fonts.modified', { name: p.name, original: originals.join(', ') }));
	});
	const latinPacks = list.packs.some((p) => latin(p.packId));
	return { show: error !== '' || list.packs.length > 0, table, licenseHref, modified, latinPacks };
}

export interface PackRow {
	key: number;
	name: string;
	language: string;
	version: string;
	license: string;
	attribution: string;
	/** The element id of this row's note, when the pack has a notice. */
	noteId?: string;
}

export interface PackNote {
	id: string;
	name: string;
	/** Language tag for the note's CJK runs. */
	lang: string;
	paragraphs: NoticeParagraph[];
	/**
	 * Earlier notes in the same table that hold paragraphs this note
	 * shares word for word; those paragraphs are shown there only.
	 */
	sharedWith: { id: string; name: string }[];
}

export interface PackTable {
	rows: PackRow[];
	notes: PackNote[];
}

/**
 * packTable builds a table's rows and its "Notes" block. `prefix` keeps
 * note ids unique across the page's tables (`note-levels-3`). A
 * paragraph identical to one in an earlier note of the same table (the
 * CTI terms both HSK packs carry) is shown only in the first note; the
 * later note points to it instead.
 */
export function packTable(prefix: string, packs: PackSource[]): PackTable {
	const rows: PackRow[] = [];
	const notes: PackNote[] = [];
	const seen = new Map<string, { id: string; name: string }>();
	for (const pack of packs) {
		const all = parseNotice(pack.notice);
		const noteId = all.length > 0 ? `note-${prefix}-${pack.id}` : undefined;
		const paragraphs: NoticeParagraph[] = [];
		const sharedWith: { id: string; name: string }[] = [];
		for (const paragraph of all) {
			const key = JSON.stringify(paragraph.parts);
			const first = seen.get(key);
			// A paragraph this note itself repeats is shown as written.
			if (first && first.id !== noteId) {
				if (!sharedWith.some((note) => note.id === first.id)) sharedWith.push(first);
			} else {
				paragraphs.push(paragraph);
				if (noteId && !first) seen.set(key, { id: noteId, name: pack.name });
			}
		}
		rows.push({
			key: pack.id,
			name: pack.name,
			language: pack.language ?? '',
			version: pack.version ?? '',
			license: pack.license ?? '',
			attribution: pack.attribution ?? '',
			noteId
		});
		if (noteId) {
			notes.push({
				id: noteId,
				name: pack.name,
				lang: cjkLang(pack.notice ?? '', pack.language),
				paragraphs,
				sharedWith
			});
		}
	}
	return { rows, notes };
}

export interface CreditView {
	name: string;
	/** The upstream page, only when it is an https URL. */
	href?: string;
	license: string;
	attribution: string;
	lang: string;
	paragraphs: NoticeParagraph[];
	/** Licence texts served by the app, only root-relative static files. */
	licenseTexts: LicenseText[];
}

/** creditView prepares one credit for rendering, dropping unsafe links. */
export function creditView(credit: SourceCredit): CreditView {
	return {
		name: credit.name,
		href: credit.url ? (safeHref(credit.url) ?? undefined) : undefined,
		license: credit.license ?? '',
		attribution: credit.attribution ?? '',
		lang: cjkLang(credit.notice ?? '', credit.lang),
		paragraphs: parseNotice(credit.notice),
		licenseTexts: (credit.licenseTexts ?? []).filter(
			(text) => text.label.trim() !== '' && localLicensePath(text.path) !== null
		)
	};
}

export interface FeatureCredits {
	id: string;
	name: string;
	credits: CreditView[];
}

/**
 * featureCredits lists, in the features' order, each core feature that
 * declares sources with its credits. A credit already listed under the app's
 * own credits (same name, case-insensitive) is left out, so shared material
 * appears once; a feature left with no credits is skipped.
 */
export function featureCredits(
	features: readonly { id: string; title: string; def: { sources?: SourceCredit[] } }[],
	core: SourceCredit[] = []
): FeatureCredits[] {
	const coreNames = new Set(core.map((credit) => credit.name.trim().toLowerCase()));
	return features.flatMap((feature) => {
		const credits = (feature.def.sources ?? [])
			.filter((credit) => !coreNames.has(credit.name.trim().toLowerCase()))
			.map(creditView);
		return credits.length > 0 ? [{ id: feature.id, name: feature.title, credits }] : [];
	});
}
