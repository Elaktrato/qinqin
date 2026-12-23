// Your themes (#311, docs/contracts/themes/README.md "Your themes"): the signed-in learner's own themes. Every answer
// is checked like GET /api/themes (a broken entry is dropped, never painted); a draft from an import is checked as a
// personal theme (parseOwnTheme) before the editor shows it.

import { review, type Check } from '#lib/theme/contrast.ts';
import { blockingChecks, parseOwnTheme } from '#lib/theme/editor.ts';
import type { Theme } from '#lib/theme/types.ts';
import { api, apiBlob } from './client';
import { parseListedTheme, type ListedTheme } from './themes';

/** The theme rule of the shared intake (docs/contracts/uploads/intake.json): a theme file is at most 256 KiB. */
export const MAX_THEME_FILE = 256 * 1024;

export interface OwnThemes {
	themes: ListedTheme[];
	limit: number;
}

export interface ImportedTheme {
	theme: Theme;
	checks: Check[];
	blocking: Check[];
}

function isObject(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

/** parseOwnThemes: the checked answer of GET /api/themes/own (personal ids only, first of each id). */
export function parseOwnThemes(raw: unknown): OwnThemes {
	const out: OwnThemes = { themes: [], limit: 0 };
	if (!isObject(raw)) return out;
	const seen = new Set<string>();
	for (const entry of Array.isArray(raw.themes) ? raw.themes : []) {
		const theme = parseListedTheme(entry);
		if (theme === null || !theme.id.startsWith('own-') || seen.has(theme.id)) continue;
		seen.add(theme.id);
		out.themes.push({ ...theme, packId: '', builtin: false, own: true });
	}
	out.limit = typeof raw.limit === 'number' && Number.isInteger(raw.limit) && raw.limit >= 0 ? raw.limit : 0;
	return out;
}

/** listOwnThemes: GET /api/themes/own, checked. */
export async function listOwnThemes(): Promise<OwnThemes> {
	return parseOwnThemes(await api<unknown>('/api/themes/own'));
}

/** saveOwnTheme: PUT /api/themes/own/{id} (422 theme_contrast, 409 theme_limit, 400 theme_invalid reject). */
export async function saveOwnTheme(theme: Theme): Promise<void> {
	await api<void, 'PUT /api/themes/own/{id}'>(`/api/themes/own/${encodeURIComponent(theme.id)}`, {
		method: 'PUT',
		body: themeFileForm(theme)
	});
}

/** themeFileForm: only the members of the theme file (a listed theme's packId, builtin, own are not theme members). */
export function themeFileForm(theme: Theme): Theme {
	const out: Theme = {
		id: theme.id,
		name: theme.name,
		scheme: theme.scheme,
		colors: { ...theme.colors },
		accents: { ...theme.accents },
		defaultAccent: theme.defaultAccent
	};
	if (theme.family) out.family = theme.family;
	return out;
}

/** deleteOwnTheme: DELETE /api/themes/own/{id}. */
export async function deleteOwnTheme(id: string): Promise<void> {
	await api<void, 'DELETE /api/themes/own/{id}'>(`/api/themes/own/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

/**
 * parseImported: the drafts of POST /api/themes/own/import that pass as personal themes, with the checks measured
 * here (the same rule as the server's).
 */
export function parseImported(raw: unknown): ImportedTheme[] {
	if (!isObject(raw) || !Array.isArray(raw.themes)) return [];
	const out: ImportedTheme[] = [];
	for (const entry of raw.themes) {
		const theme = isObject(entry) ? parseOwnTheme(entry.theme) : null;
		if (theme === null) continue;
		const checks = review(theme);
		out.push({ theme, checks, blocking: blockingChecks(checks) });
	}
	return out;
}

/** importThemeFile: POST /api/themes/own/import with a theme file; the drafts, nothing stored. */
export async function importThemeFile(file: Blob, name = 'themes.json'): Promise<ImportedTheme[]> {
	const form = new FormData();
	form.set('file', file, name);
	return parseImported(await api<unknown>('/api/themes/own/import', { method: 'POST', body: form }));
}

/** exportOwnTheme: the theme file (`file`) or the theme pack zip (`pack`) of one of your themes. */
export async function exportOwnTheme(id: string, as: 'file' | 'pack'): Promise<Blob> {
	return apiBlob(`/api/themes/own/${encodeURIComponent(id)}/export?as=${as}`);
}
