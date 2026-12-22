// What a "Keep on this device" switch shows for one dictionary (#455): on or off, the sub line (the size to download
// and, when the server estimates it, about how much the dictionary takes on this device; the size kept, the progress,
// the server still preparing it, a stopped download), the waiting update (owner ruling 3) and whether the browser
// says there may not be room for it. Pure, so the DOM tests and the screens share it.

import type { OfflineDictionaryRow } from '#lib/api/offline.ts';
import type { Progress } from '#lib/offline/offline.svelte.ts';
import type { DictionaryRecord, StrokeFileRecord } from '#lib/offline/db.ts';
import { t } from '#lib/i18n/index.ts';
import { formatApproxBytes, formatBytes } from './install';

export interface KeepView {
	checked: boolean;
	sub: string;
	/** The size of the update the person may install now (a metered connection), or null. */
	update: number | null;
	/**
	 * Not kept yet, and the browser's free quota is smaller than what the dictionary takes on the device: the screen
	 * adds a calm note (keeping stays possible; the estimate is uncompressed and the browser may free space).
	 */
	low: boolean;
}

type Kept = Pick<DictionaryRecord | StrokeFileRecord, 'active' | 'installing' | 'updateAvailable' | 'error'>;
type Row = Pick<OfflineDictionaryRow, 'state' | 'bytes' | 'revision' | 'deviceBytes'>;

/** sizeLine: "7.2 MB to download", with "· about 136 MB on this device" when the catalogue has the estimate. */
export function sizeLine(row: Pick<Row, 'bytes' | 'deviceBytes'>): string {
	if (row.deviceBytes === undefined) return t('pwa.dictionaries.keepSize', { size: formatBytes(row.bytes) });
	return t('pwa.dictionaries.keepSizeDevice', {
		download: formatBytes(row.bytes),
		device: formatApproxBytes(row.deviceBytes)
	});
}

/** tooBig: the row's size on the device (or its download, without an estimate) is more than the free quota. */
export function tooBig(row: Pick<Row, 'state' | 'bytes' | 'deviceBytes'> | undefined, free: number | null): boolean {
	return row !== undefined && row.state === 'ready' && free !== null && (row.deviceBytes ?? row.bytes) > free;
}

/**
 * What a "Keep on this device" switch shows for a dictionary (#455): state, size or progress line, waiting update
 * and room warning.
 */
export function keepView(
	kept: Kept | undefined,
	row: Row | undefined,
	progress: Progress | undefined,
	free: number | null = null
): KeepView {
	if (kept === undefined) {
		const sub = row === undefined || row.state !== 'ready' ? '' : sizeLine(row);
		return { checked: false, sub, update: null, low: tooBig(row, free) };
	}
	const update = kept.updateAvailable?.bytes ?? null;
	// Once switched on the note goes: the person decided, and the free quota then counts the download itself.
	const low = false;
	if (progress !== undefined && progress.total > 0) {
		return {
			checked: true,
			sub: t('pwa.dictionaries.keepProgress', { percent: Math.floor((progress.done / progress.total) * 100) }),
			update,
			low
		};
	}
	if (kept.error !== null && kept.active === null)
		return { checked: true, sub: t('pwa.dictionaries.keepFailed'), update, low };
	if (kept.active !== null) {
		const device = row !== undefined && row.revision === kept.active.revision ? row.deviceBytes : undefined;
		const sub =
			device === undefined
				? t('pwa.dictionaries.keepKept', { size: formatBytes(kept.active.bytes) })
				: t('pwa.dictionaries.keepKeptDevice', { size: formatApproxBytes(device) });
		return { checked: true, sub, update, low };
	}
	if (row !== undefined && row.state !== 'ready')
		return { checked: true, sub: t('pwa.dictionaries.keepWaiting'), update, low };
	if (kept.installing !== null) {
		const done = kept.installing.chunks.slice(0, kept.installing.chunksDone).reduce((n, c) => n + c.bytes, 0);
		return {
			checked: true,
			sub: t('pwa.dictionaries.keepProgress', {
				percent: Math.floor((done / Math.max(kept.installing.bytes, 1)) * 100)
			}),
			update,
			low
		};
	}
	return { checked: true, sub: row === undefined ? '' : sizeLine(row), update, low };
}
