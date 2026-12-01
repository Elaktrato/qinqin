// The storage overview (#310, docs/contracts/storage/README.md; server: handlers_admin_storage.go). Sizes and counts
// only: no answer names a file, an item or any content.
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

export function getStorage(): Promise<StorageAnswer> {
	return api('/api/admin/storage');
}

export function refreshStorage(): Promise<{ scan: StorageScan }> {
	return api('/api/admin/storage/refresh', { method: 'POST' });
}

export function getStorageUsers(offset: number, limit: number): Promise<StorageUsersPage> {
	return api(`/api/admin/storage/users?offset=${offset}&limit=${limit}`);
}

export function clearUserAIAudio(userId: number): Promise<{ clips: number; bytes: number }> {
	return api(`/api/admin/storage/users/${userId}/ai-audio`, { method: 'DELETE' });
}

export function pruneSafetyExports(): Promise<{ files: number; bytes: number }> {
	return api('/api/admin/storage/backups/prune', { method: 'POST' });
}
