import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';
import type { Language } from './types';

/** registerLanguage adds a data-only language by code (admin); the server normalizes the code. */
export function registerLanguage(code: string): Promise<Language> {
	return api<Language, 'POST /api/admin/languages'>('/api/admin/languages', { method: 'POST', body: { code } });
}

/** removeLanguage deletes an unused data-only language by its stored code (admin, re-authenticated: #367). */
export async function removeLanguage(code: string, reauth: Reauth): Promise<void> {
	await api<void, 'DELETE /api/admin/languages/{code}'>(`/api/admin/languages/${encodeURIComponent(code)}`, {
		method: 'DELETE',
		body: { ...reauth }
	});
}

/** languageUsage counts the workspaces of all users per language (admin). */
export function languageUsage(): Promise<{ code: string; workspaces: number }[]> {
	return api<{ code: string; workspaces: number }[], 'GET /api/admin/languages/usage'>('/api/admin/languages/usage');
}
