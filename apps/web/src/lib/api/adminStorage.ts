// The storage overview (#310, docs/contracts/storage/README.md; server: handlers_admin_storage.go). Sizes and counts
// only: no answer names a file, an item or any content.
import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';

export type StorageCategory =
	| 'database'
	| 'packs'
	| 'importedDictionaries'
	| 'dataPackages'
	| 'books'
	| 'journalPhotos'
	| 'avatars'
	| 'aiAudio'
	| 'backups'
	| 'cache'
	| 'temporary'
	| 'other';
export type StorageGroup = 'userData' | 'packContent' | 'searchIndex' | 'server' | 'free' | 'other';
export type UserCategory = 'books' | 'journalPhotos' | 'avatars' | 'aiAudio' | 'backups';

export interface Usage {
	bytes: number;
	files: number;
}
/** A database share: rows exact, bytes estimated. */
export interface Share {
	bytes: number;
	rows: number;
}

export interface StorageUser extends Record<UserCategory, Usage> {
	id: number;
	username: string;
	database: Share;
	searchIndex: Share;
	totalBytes: number;
}

export interface StoragePack {
	type: string;
	packId: string;
	name: string;
	version: string;
	installed: boolean;
	local: boolean;
	files: Usage;
	audio: Usage;
	fonts: Usage;
	database: Share;
	totalBytes: number;
}

export interface StorageItem {
	category: StorageCategory;
	userId: number;
	username: string;
	bytes: number;
}

export interface StorageReport {
	computedAt: string;
	durationMs: number;
	stale: boolean;
	disk: { totalBytes: number; freeBytes: number } | null;
	totalBytes: number;
	files: number;
	categories: ({ id: StorageCategory } & Usage)[];
	database: {
		fileBytes: number;
		walBytes: number;
		shmBytes: number;
		pageBytes: number;
		groups: { id: StorageGroup; bytes: number }[];
		tables: { name: string; group: StorageGroup; bytes: number; rows: number }[];
	};
	packs: StoragePack[];
	orphans: ({ id: StorageCategory } & Usage)[];
	largest: StorageItem[];
	users: StorageUser[];
	userCount: number;
}

export interface StorageScan {
	running: boolean;
	startedAt: string | null;
	progress: { phase: 'files' | 'database' | 'done'; files: number; bytes: number } | null;
	failed: boolean;
}

/** GET /api/admin/storage. */
export interface StorageAnswer {
	scan: StorageScan;
	report: StorageReport | null;
	freshSeconds: number;
}

export interface StorageUsersPage {
	computedAt: string | null;
	total: number;
	users: StorageUser[];
}

/** GET /api/admin/storage: the last storage scan and disk figures. */
export function getStorage(): Promise<StorageAnswer> {
	return api<StorageAnswer, 'GET /api/admin/storage'>('/api/admin/storage');
}

/** POST /api/admin/storage/refresh: starts a new storage scan. */
export function refreshStorage(): Promise<{ scan: StorageScan }> {
	return api<{ scan: StorageScan }, 'POST /api/admin/storage/refresh'>('/api/admin/storage/refresh', {
		method: 'POST'
	});
}

/** GET /api/admin/storage/users: a page of per-account storage use. */
export function getStorageUsers(offset: number, limit: number): Promise<StorageUsersPage> {
	return api<StorageUsersPage, 'GET /api/admin/storage/users'>(
		`/api/admin/storage/users?offset=${offset}&limit=${limit}`
	);
}

/** The administrator re-authenticates (#367, admin-reauth.json). */
export function clearUserAIAudio(userId: number, reauth: Reauth): Promise<{ clips: number; bytes: number }> {
	return api<{ clips: number; bytes: number }, 'DELETE /api/admin/storage/users/{id}/ai-audio'>(
		`/api/admin/storage/users/${userId}/ai-audio`,
		{ method: 'DELETE', body: { ...reauth } }
	);
}

/** The administrator re-authenticates (#367). */
export function pruneSafetyExports(reauth: Reauth): Promise<{ files: number; bytes: number }> {
	return api<{ files: number; bytes: number }, 'POST /api/admin/storage/backups/prune'>(
		'/api/admin/storage/backups/prune',
		{ method: 'POST', body: { ...reauth } }
	);
}

// ---- quotas, the file browser and orphaned files (#317, docs/contracts/storage/quotas.json) ----

/** A quota key: all counted categories together, or one of them. */
export type QuotaKey = 'total' | 'books' | 'journalPhotos' | 'avatars';
export const QUOTA_KEYS: readonly QuotaKey[] = ['total', 'books', 'journalPhotos', 'avatars'];

/** One quota source's limits in bytes: null not set (inherit), 0 no limit, otherwise the limit. */
export type QuotaLimits = Record<QuotaKey, number | null>;

export interface NamedQuota {
	id: number;
	name: string;
	limits: QuotaLimits;
}

/** GET /api/admin/storage/quotas. */
export interface QuotasAnswer {
	server: QuotaLimits;
	groups: NamedQuota[];
	users: NamedQuota[];
	categories: QuotaKey[];
	nearShare: number;
}

export type QuotaScope = 'server' | 'group' | 'user';

/** One user item of the file browser: metadata only (no name, title or content). */
export interface StorageFile {
	category: UserCategory;
	userId: number;
	username: string;
	bytes: number;
	files: number;
	modifiedAt: string;
}

export interface StorageFilesPage {
	computedAt: string | null;
	total: number;
	files: StorageFile[];
}

export interface StorageFilesQuery {
	category?: UserCategory | '';
	user?: number;
	sort?: 'size' | 'date';
	offset: number;
	limit: number;
}

export interface OrphanFiles {
	category: UserCategory;
	userId: number;
	userExists: boolean;
	bytes: number;
	files: number;
}

export interface OrphansAnswer {
	orphans: OrphanFiles[];
	files: number;
	bytes: number;
}

/** GET /api/admin/storage/quotas: the storage quotas. */
export function getQuotas(): Promise<QuotasAnswer> {
	return api<QuotasAnswer, 'GET /api/admin/storage/quotas'>('/api/admin/storage/quotas');
}

/** Replaces a quota; all limits null removes it. */
export function putQuota(scope: QuotaScope, id: number, limits: QuotaLimits): Promise<{ limits: QuotaLimits }> {
	type Out = { limits: QuotaLimits };
	switch (scope) {
		case 'server':
			return api<Out, 'PUT /api/admin/storage/quotas/server'>('/api/admin/storage/quotas/server', {
				method: 'PUT',
				body: { limits }
			});
		case 'group':
			return api<Out, 'PUT /api/admin/storage/quotas/groups/{id}'>(`/api/admin/storage/quotas/groups/${id}`, {
				method: 'PUT',
				body: { limits }
			});
		case 'user':
			return api<Out, 'PUT /api/admin/storage/quotas/users/{id}'>(`/api/admin/storage/quotas/users/${id}`, {
				method: 'PUT',
				body: { limits }
			});
	}
}

/** GET /api/admin/storage/files: a page of stored files, filtered by category and account. */
export function getStorageFiles(q: StorageFilesQuery): Promise<StorageFilesPage> {
	const p = new URLSearchParams({ offset: String(q.offset), limit: String(q.limit) });
	if (q.category) p.set('category', q.category);
	if (q.user) p.set('user', String(q.user));
	if (q.sort) p.set('sort', q.sort);
	return api<StorageFilesPage, 'GET /api/admin/storage/files'>(`/api/admin/storage/files?${p}`);
}

/** GET /api/admin/storage/orphans: stored files no row refers to any more. */
export function getOrphans(): Promise<OrphansAnswer> {
	return api<OrphansAnswer, 'GET /api/admin/storage/orphans'>('/api/admin/storage/orphans');
}

/** The administrator re-authenticates (#367). */
export function removeOrphans(reauth: Reauth): Promise<{ files: number; bytes: number }> {
	return api<{ files: number; bytes: number }, 'POST /api/admin/storage/orphans/remove'>(
		'/api/admin/storage/orphans/remove',
		{ method: 'POST', body: { ...reauth } }
	);
}

/** GET /api/account/storage: the caller's own files and the limits that apply (0: none). */
export interface MyStorage {
	/** The own files by kind, and (#318) `dictionaries`: the group and personal dictionaries the user added. */
	categories: {
		id: UserCategory | 'dictionaries';
		bytes: number;
		files: number;
		limitBytes: number;
		counted: boolean;
	}[];
	totalBytes: number;
	totalLimitBytes: number;
	near: { key: QuotaKey; usedBytes: number; limitBytes: number }[];
	full: { key: QuotaKey; usedBytes: number; limitBytes: number }[];
}

/** GET /api/account/storage: the signed-in person's own storage use. */
export function getMyStorage(): Promise<MyStorage> {
	return api<MyStorage, 'GET /api/account/storage'>('/api/account/storage');
}
