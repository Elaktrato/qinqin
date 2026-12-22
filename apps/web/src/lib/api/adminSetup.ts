import { api } from './client';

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
