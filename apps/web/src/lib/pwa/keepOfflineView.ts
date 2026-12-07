// What a "Keep on this device" switch shows for one dictionary (#455): on or off, the sub line (the size to download,
// the size kept, the progress, the server still preparing it, a stopped download) and the waiting update (owner
// ruling 3). Pure, so the DOM tests and the screens share it.

import type { OfflineDictionaryRow } from '#lib/api/offline.ts';
import type { Progress } from '#lib/offline/offline.svelte.ts';
import type { DictionaryRecord, StrokeFileRecord } from '#lib/offline/db.ts';
import { t } from '#lib/i18n/index.ts';
import { formatBytes } from './install';

export interface KeepView {
	checked: boolean;
	sub: string;
	/** The size of the update the person may install now (a metered connection), or null. */
	update: number | null;
}

type Kept = Pick<DictionaryRecord | StrokeFileRecord, 'active' | 'installing' | 'updateAvailable' | 'error'>;

export function keepView(kept: Kept | undefined, row: Pick<OfflineDictionaryRow, 'state' | 'bytes'> | undefined, progress: Progress | undefined): KeepView {
	if (kept === undefined) {
		const sub = row === undefined || row.state !== 'ready' ? '' : t('pwa.dictionaries.keepSize', { size: formatBytes(row.bytes) });
		return { checked: false, sub, update: null };
	}
	const update = kept.updateAvailable?.bytes ?? null;
	if (progress !== undefined && progress.total > 0) {
		return { checked: true, sub: t('pwa.dictionaries.keepProgress', { percent: Math.floor((progress.done / progress.total) * 100) }), update };
	}
	if (kept.error !== null && kept.active === null) return { checked: true, sub: t('pwa.dictionaries.keepFailed'), update };
	if (kept.active !== null) return { checked: true, sub: t('pwa.dictionaries.keepKept', { size: formatBytes(kept.active.bytes) }), update };
	if (row !== undefined && row.state !== 'ready') return { checked: true, sub: t('pwa.dictionaries.keepWaiting'), update };
	if (kept.installing !== null) {
		const done = kept.installing.chunks.slice(0, kept.installing.chunksDone).reduce((n, c) => n + c.bytes, 0);
		return { checked: true, sub: t('pwa.dictionaries.keepProgress', { percent: Math.floor((done / Math.max(kept.installing.bytes, 1)) * 100) }), update };
	}
	return { checked: true, sub: row === undefined ? '' : t('pwa.dictionaries.keepSize', { size: formatBytes(row.bytes) }), update };
}
