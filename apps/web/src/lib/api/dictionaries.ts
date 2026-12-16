// Group and personal dictionaries (#318, docs/contracts/yomitan/README.md "Scopes"): a plain Yomitan zip added for
// oneself (Settings → Data) or for a group (the group page), and the server admin's metadata-only list.
import { api } from './client';
import { uploadWithProgress, type UploadProgress } from './upload';

/** A group or personal dictionary as its owner's routes answer it. */
export interface ScopedDictionary {
	id: number;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	bytes: number;
	updatedAt: string;
}

/** A group or personal dictionary as a server admin sees it: metadata only. */
export interface AdminScopedDictionary {
	id: number;
	scope: 'group' | 'personal';
	name: string;
	language: string;
	bytes: number;
	updatedAt: string;
	userId?: number;
	username?: string;
	groupId?: number;
	groupName?: string;
}

/** Where a list of scoped dictionaries lives: the caller's own, or a group's (its group admins). */
export function dictionariesBase(groupId?: number): string {
	return groupId === undefined ? '/api/account/dictionaries' : `/api/groups/${groupId}/dictionaries`;
}

export async function listScopedDictionaries(base: string): Promise<ScopedDictionary[]> {
	const r = await api<{ dictionaries: ScopedDictionary[] }>(base);
	return Array.isArray(r?.dictionaries) ? r.dictionaries : [];
}

/** Adds a plain Yomitan zip; language ('' = the file's own) goes first, the server reads it before the zip. */
export function addScopedDictionary(
	base: string,
	file: File,
	language: string,
	opts: { onProgress?: (p: UploadProgress) => void; signal?: AbortSignal } = {}
): Promise<ScopedDictionary> {
	const form = new FormData();
	if (language) form.append('language', language);
	form.append('pack', file, file.name);
	return uploadWithProgress<ScopedDictionary>(base, form, opts);
}

/** What the server read back from a Yomitan file before anything is installed (#366, the dry run). */
export interface DictionaryCheck {
	format: string;
	name: string;
	version: string;
	/** the language the import would store: the chosen one, else the file's */
	language: string;
	/** the file's own language ('' when it names none) */
	fileLanguage: string;
	license: string;
	attribution: string;
	terms: number;
	kanji: number;
	/** what it would count towards the installer's storage */
	bytes: number;
	fits: boolean;
}

/** Reads a Yomitan zip back without installing it (`<base>/check`, the import's dry run); it stores nothing. */
export function checkScopedDictionary(
	base: string,
	file: File,
	language: string,
	opts: { onProgress?: (p: UploadProgress) => void; signal?: AbortSignal } = {}
): Promise<DictionaryCheck> {
	const form = new FormData();
	if (language) form.append('language', language);
	form.append('pack', file, file.name);
	return uploadWithProgress<DictionaryCheck>(`${base}/check`, form, opts);
}

export async function removeScopedDictionary(base: string, id: number): Promise<void> {
	await api(`${base}/${id}`, { method: 'DELETE' });
}

export async function listAdminScopedDictionaries(): Promise<AdminScopedDictionary[]> {
	const r = await api<{ dictionaries: AdminScopedDictionary[] }, 'GET /api/admin/dictionaries/scoped'>(
		'/api/admin/dictionaries/scoped'
	);
	return Array.isArray(r?.dictionaries) ? r.dictionaries : [];
}
