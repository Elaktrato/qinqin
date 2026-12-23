// What Settings -> Account -> App shows, as pure data, and what its
// "Clear offline data" button deletes.

import { forgetAllOffline, platformIndexedDB } from '#lib/offline/db.ts';
import { formatBytes } from '#lib/i18n/format.ts';
import { cleanupPartitions, type CachesLike } from './partitions';
import { t } from '#lib/i18n/index.ts';

import { clearPackages } from '#lib/packages/store.ts';
import { clearReceipts } from './prepareOffline';
import type { OfflineState } from './offlineState.svelte';
import { NO_QUEUED, totalQueued, type QueuedCounts } from '#lib/studycore/outbox.ts';
import { queuedItemsText } from '#lib/studycore/queuedText.ts';

/** A count and the bytes it takes on the device. */
export interface Held {
	count: number;
	bytes: number;
}

/** What the device keeps for offline use (#455): the kept dictionaries, stroke files and picture packages. */
export interface DeviceHoldings {
	dictionaries: Held;
	strokes: Held;
	pictures: Held;
}

/** One line of "On this device": what, and its size when known. */
export interface DeviceLine {
	text: string;
	size: string | null;
}

export interface AppViewInput {
	secure: boolean;
	standalone: boolean;
	ios: boolean;
	canPrompt: boolean;
	prepared: OfflineState['prepared'];
	usage: { usage: number; quota: number } | null;
	/** What the device keeps (absent: not read yet). */
	device?: DeviceHoldings;
	/** What waits in the outbox for this user. */
	queued?: QueuedCounts;
}

export interface AppView {
	httpsNote: string | null;
	showInstall: boolean;
	installedNote: boolean;
	iosHint: boolean;
	offlineLine: string | null;
	storageLine: string | null;
	showClear: boolean;
	/** Over plain http (#455): offline use needs https. */
	httpOffline: string | null;
	/** "On this device": the non-empty holdings (empty over plain http or before they are read). */
	deviceLines: DeviceLine[];
	/** The line when nothing is kept, else null. */
	deviceNothing: string | null;
	/** What waits to be sent, or that nothing does. */
	waitingLine: string;
}

function sized(text: string, bytes: number): DeviceLine {
	return { text, size: formatBytes(bytes) };
}

/** deviceLines: the non-empty holdings, in the order dictionaries, cards, strokes, pictures. */
export function deviceLines(device: DeviceHoldings, cards: number | null): DeviceLine[] {
	const lines: DeviceLine[] = [];
	if (device.dictionaries.count > 0)
		lines.push(
			sized(t('pwa.device.dictionaries', { count: device.dictionaries.count }), device.dictionaries.bytes)
		);
	if (cards !== null && cards > 0) lines.push({ text: t('pwa.device.cards', { count: cards }), size: null });
	if (device.strokes.count > 0)
		lines.push(sized(t('pwa.device.strokes', { count: device.strokes.count }), device.strokes.bytes));
	if (device.pictures.count > 0)
		lines.push(sized(t('pwa.device.pictures', { count: device.pictures.count }), device.pictures.bytes));
	return lines;
}

function waitingLine(queued: QueuedCounts | undefined): string {
	const counts = queued ?? NO_QUEUED;
	return totalQueued(counts) === 0
		? t('pwa.app.nothingWaiting')
		: t('pwa.app.waiting', { items: queuedItemsText(counts) });
}

function clock(iso: string): string {
	const at = new Date(iso);
	if (Number.isNaN(at.getTime())) return '';
	return `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`;
}

/** What Settings, Account, App shows for the browser's state; only an HTTPS note on an insecure page. */
export function appSectionView(i: AppViewInput): AppView {
	if (!i.secure) {
		return {
			httpsNote: t('pwa.app.httpsNote'),
			showInstall: false,
			installedNote: false,
			iosHint: false,
			offlineLine: null,
			storageLine: null,
			showClear: false,
			httpOffline: t('pwa.app.httpOffline'),
			deviceLines: [],
			deviceNothing: null,
			waitingLine: waitingLine(i.queued)
		};
	}
	const lines = i.device === undefined ? [] : deviceLines(i.device, i.prepared?.cards ?? null);
	return {
		httpsNote: null,
		showInstall: i.canPrompt && !i.standalone,
		installedNote: i.standalone,
		iosHint: i.ios && !i.standalone && !i.canPrompt,
		offlineLine:
			i.prepared === null
				? t('pwa.app.offlineNotPrepared')
				: t('pwa.app.offlineReady', { count: i.prepared.cards, time: clock(i.prepared.at) }),
		storageLine:
			i.usage === null
				? null
				: t('pwa.app.storageUsed', { used: formatBytes(i.usage.usage), quota: formatBytes(i.usage.quota) }),
		showClear: true,
		httpOffline: null,
		deviceLines: lines,
		deviceNothing: i.device !== undefined && lines.length === 0 ? t('pwa.device.nothing') : null,
		waitingLine: waitingLine(i.queued)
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
