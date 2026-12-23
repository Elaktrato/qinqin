import { api } from './client';
import type { Reauth } from '#lib/admin/reauth.ts';

/** A study language the bundled packs offer a new server: its packs and their size on disk (English meanings included). */
export type SeedLanguage = { code: string; packs: number; bytes: number };
/** A meaning language besides English that bundled dictionaries give, and the study languages it is for. */
export type SeedMeaning = { code: string; languages: string[]; packs: number; bytes: number };

/**
 * The first start's languages (GET /api/admin/setup/languages): `waiting` until the first administrator picks them,
 * `running` while they install (`progress` in packs, null when the server resumes a seed by itself), `done`, or `off`
 * (QINQIN_AUTO_SEED=0, no bundled packs). `failed`: the last run from Setup failed and the server waits again.
 */
export type ServerLanguages = {
	state: string;
	languages: SeedLanguage[];
	meanings: SeedMeaning[];
	progress: { done: number; total: number } | null;
	failed: boolean;
};

/** getServerLanguages reads what the bundled packs offer and the state of the first-start seed (admin). */
export function getServerLanguages(): Promise<ServerLanguages> {
	return api<ServerLanguages, 'GET /api/admin/setup/languages'>('/api/admin/setup/languages');
}

/** installServerLanguages starts installing the bundled packs of the languages picked (admin; 202 with the state). */
export function installServerLanguages(languages: string[], meanings: string[]): Promise<ServerLanguages> {
	return api<ServerLanguages, 'POST /api/admin/setup/languages'>('/api/admin/setup/languages', {
		method: 'POST',
		body: { languages, meanings }
	});
}

/** A meaning language besides English of one study language's bundled dictionaries, and how many are installed. */
export type BundledMeaning = { code: string; packs: number; installed: number; bytes: number };

/**
 * A study language the bundled packs offer (GET /api/admin/language-packs): its packs with English meanings and how
 * many are installed, their size on disk, its dictionaries in other meaning languages, and how many workspaces of all
 * users study it with how many cards (numbers only).
 */
export type LanguagePackRow = {
	code: string;
	packs: number;
	installed: number;
	bytes: number;
	meanings: BundledMeaning[];
	workspaces: number;
	cards: number;
};

/** The languages of Server admin → Packs, the install or removal (`kind`) running (null: none) and the language whose last install failed. */
export type LanguagePacks = {
	languages: LanguagePackRow[];
	running: { language: string; kind: string; done: number; total: number } | null;
	failed: string;
};

/** getLanguagePacks reads the bundled languages and what of them is installed (admin). */
export function getLanguagePacks(): Promise<LanguagePacks> {
	return api<LanguagePacks, 'GET /api/admin/language-packs'>('/api/admin/language-packs');
}

/** installLanguagePacks starts installing one language's bundled packs, with dictionaries in `meanings` (admin; 202). */
export function installLanguagePacks(code: string, meanings: string[]): Promise<LanguagePacks> {
	return api<LanguagePacks, 'POST /api/admin/language-packs/{code}'>(
		`/api/admin/language-packs/${encodeURIComponent(code)}`,
		{ method: 'POST', body: { meanings } }
	);
}

/** removeLanguagePacks uninstalls one language's bundled packs; the administrator re-authenticates (admin-reauth.json). */
export function removeLanguagePacks(code: string, reauth: Reauth): Promise<LanguagePacks> {
	return api<LanguagePacks, 'DELETE /api/admin/language-packs/{code}'>(
		`/api/admin/language-packs/${encodeURIComponent(code)}`,
		{ method: 'DELETE', body: { ...reauth } }
	);
}
