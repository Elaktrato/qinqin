// What Settings -> Account -> App shows, as pure data, and what its
// "Clear offline data" button deletes.

import { forgetAllOffline, platformIndexedDB } from '#lib/offline/db.ts';
import { cleanupPartitions, type CachesLike } from './partitions';
import { t } from '#lib/i18n/index.ts';
import { formatBytes } from './install';
import { clearPackages } from '#lib/packages/store.ts';
import { clearReceipts } from './prepareOffline';
import type { OfflineState } from './offlineState.svelte';

export interface AppViewInput {
	secure: boolean;
	standalone: boolean;
	ios: boolean;
	canPrompt: boolean;
	prepared: OfflineState['prepared'];
	usage: { usage: number; quota: number } | null;
}

export interface AppView {
	httpsNote: string | null;
	showInstall: boolean;
	installedNote: boolean;
	iosHint: boolean;
	offlineLine: string | null;
	storageLine: string | null;
	showClear: boolean;
}

function clock(iso: string): string {
	const at = new Date(iso);
	if (Number.isNaN(at.getTime())) return '';
	return `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
}

export function appSectionView(i: AppViewInput): AppView {
	if (!i.secure) {
		return {
			httpsNote: t('pwa.app.httpsNote'),
			showInstall: false,
			installedNote: false,
			iosHint: false,
			offlineLine: null,
			storageLine: null,
			showClear: false
		};
	}
	return {
		httpsNote: null,
		showInstall: i.canPrompt && !i.standalone,
		installedNote: i.standalone,
		iosHint: i.ios && !i.standalone && !i.canPrompt,
		offlineLine:
			i.prepared === null
				? t('pwa.app.offlineNotPrepared')
				: t('pwa.app.offlineReady', { count: i.prepared.cards, time: clock(i.prepared.at) }),
		storageLine: i.usage === null ? null : t('pwa.app.storageUsed', { used: formatBytes(i.usage.usage), quota: formatBytes(i.usage.quota) }),
		showClear: true
	};
}

/**
 * clearOfflineData deletes every saved API copy (all credentials), the kept
 * packages (#274), the "prepared" receipts and the whole offline dictionary database (#455, server-wide
 * dictionaries too). The review outbox is never touched: unsent reviews are not a cache.
 */
export async function clearOfflineData(
	caches: CachesLike | undefined,
	storage: Pick<Storage, 'length' | 'key' | 'removeItem'> | null,
	indexedDB: IDBFactory | null = platformIndexedDB()
): Promise<void> {
	await cleanupPartitions(caches, null);
	await clearPackages(caches);
	clearReceipts(storage);
	await forgetAllOffline(indexedDB);
}
