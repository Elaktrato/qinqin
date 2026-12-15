// Pure logic of Settings -> Admin -> Storage (#310, docs/contracts/storage/). Sizes and counts only: an item is named
// by its kind and its owner, never by a file, a title or a date.
import { labelRecord, t } from '#lib/i18n/index.ts';
import { formatDateTime, formatNumber } from '#lib/i18n/format.ts';
import type {
	Share,
	StorageAnswer,
	StorageCategory,
	StorageGroup,
	StorageItem,
	StoragePack,
	StorageUser,
	Usage,
	UserCategory
} from '#lib/api/adminStorage.ts';

export const CATEGORY_LABELS: Readonly<Record<StorageCategory, string>> = labelRecord({
	database: 'admin.storage.cat.database',
	packs: 'admin.storage.cat.packs',
	importedDictionaries: 'admin.storage.cat.importedDictionaries',
	dataPackages: 'admin.storage.cat.dataPackages',
	books: 'admin.storage.cat.books',
	journalPhotos: 'admin.storage.cat.journalPhotos',
	avatars: 'admin.storage.cat.avatars',
	aiAudio: 'admin.storage.cat.aiAudio',
	backups: 'admin.storage.cat.backups',
	cache: 'admin.storage.cat.cache',
	temporary: 'admin.storage.cat.temporary',
	other: 'admin.storage.cat.other'
});

export const GROUP_LABELS: Readonly<Record<StorageGroup, string>> = labelRecord({
	userData: 'admin.storage.group.userData',
	packContent: 'admin.storage.group.packContent',
	searchIndex: 'admin.storage.group.searchIndex',
	server: 'admin.storage.group.server',
	free: 'admin.storage.group.free',
	other: 'admin.storage.group.other'
});

/** The file categories a user owns (the contract's `userCategories`). */
export const USER_CATEGORIES: readonly UserCategory[] = ['books', 'journalPhotos', 'avatars', 'aiAudio', 'backups'];

const UNITS = ['kilobyte', 'megabyte', 'gigabyte', 'terabyte'] as const;

/** A size in decimal units in the format locale: `999 B`, `1.5 kB`, `52 MB`. */
export function formatSize(bytes: number): string {
	if (bytes < 1000) return `${formatNumber(bytes)} B`;
	let value = bytes / 1000;
	let unit = 0;
	while (value >= 1000 && unit < UNITS.length - 1) {
		value /= 1000;
		unit++;
	}
	return formatNumber(value, { style: 'unit', unit: UNITS[unit], maximumFractionDigits: value < 10 ? 1 : 0 });
}

export interface SizeRow<K extends string> {
	id: K;
	label: string;
	bytes: number;
	size: string;
	/** The part of the whole, 0..1, for the bar. */
	share: number;
}

function rows<K extends string>(
	list: { id: K; bytes: number; files?: number }[],
	whole: number,
	labels: Readonly<Record<K, string>>
): SizeRow<K>[] {
	return list
		.filter((c) => c.bytes > 0 || (c.files ?? 0) > 0)
		.map((c) => ({
			id: c.id,
			label: labels[c.id] ?? c.id,
			bytes: c.bytes,
			size: formatSize(c.bytes),
			share: whole > 0 ? c.bytes / whole : 0
		}))
		.sort((a, b) => b.bytes - a.bytes);
}

/** The categories that hold anything, largest first. */
export function categoryRows(list: ({ id: StorageCategory } & Usage)[], total: number): SizeRow<StorageCategory>[] {
	return rows(list, total, CATEGORY_LABELS);
}

/** The database's table groups that hold anything, largest first. */
export function groupRows(list: { id: StorageGroup; bytes: number }[], pageBytes: number): SizeRow<StorageGroup>[] {
	return rows(list, pageBytes, GROUP_LABELS);
}

/** The one line that says where the measurement stands. */
export function scanLine(a: StorageAnswer): string {
	const s = a.scan;
	if (s.running) {
		if (s.progress?.phase === 'database') return t('admin.storage.scan.database');
		return t('admin.storage.scan.files', {
			count: s.progress?.files ?? 0,
			size: formatSize(s.progress?.bytes ?? 0)
		});
	}
	if (s.failed) return t('admin.storage.scan.failed');
	if (!a.report) return t('admin.storage.scan.none');
	return t('admin.storage.scan.done', { when: formatDateTime(a.report.computedAt) });
}

/** A user's parts that hold anything, largest first; database shares are marked as estimates. */
export function userParts(u: StorageUser): { label: string; size: string; bytes: number }[] {
	const parts: { label: string; bytes: number }[] = USER_CATEGORIES.map((c) => ({
		label: CATEGORY_LABELS[c],
		bytes: u[c].bytes
	}));
	const share = (s: Share | undefined) => s?.bytes ?? 0;
	parts.push({ label: t('admin.storage.user.database'), bytes: share(u.database) });
	parts.push({ label: t('admin.storage.user.searchIndex'), bytes: share(u.searchIndex) });
	return parts
		.filter((p) => p.bytes > 0)
		.sort((a, b) => b.bytes - a.bytes)
		.map((p) => ({ ...p, size: formatSize(p.bytes) }));
}

/** Clearing the AI audio is offered only when the user has some. */
export function canClearAIAudio(u: StorageUser): boolean {
	return u.aiAudio.bytes > 0 || u.aiAudio.files > 0;
}

/** A pack's name, or its id when no registry row names it (a folder left after an uninstall). */
export function packTitle(p: StoragePack): string {
	return p.name || p.packId;
}

/** An item by its kind and owner: never more. */
export function itemLine(it: StorageItem): string {
	return t('admin.storage.item', {
		kind: CATEGORY_LABELS[it.category] ?? it.category,
		owner: it.username || t('admin.storage.deletedAccount')
	});
}

/** Polling while a scan runs: every second at first, then every three. */
export function pollDelay(attempt: number): number {
	return attempt < 10 ? 1000 : 3000;
}
