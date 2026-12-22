// Pure logic of the storage quotas (#317, docs/contracts/storage/quotas.json): the admin's quota forms and the
// user's own usage. Limits are bytes; the forms edit them in megabytes (decimal, as formatBytes shows them).
import { labelRecord, t } from '#lib/i18n/index.ts';
import { formatBytes } from '#lib/i18n/format.ts';
import { QUOTA_KEYS, type MyStorage, type QuotaKey, type QuotaLimits } from '#lib/api/adminStorage.ts';

export const QUOTA_KEY_LABELS: Readonly<Record<QuotaKey, string>> = labelRecord({
	total: 'admin.storage.quota.key.total',
	books: 'admin.storage.cat.books',
	journalPhotos: 'admin.storage.cat.journalPhotos',
	avatars: 'admin.storage.cat.avatars'
});

const MB = 1_000_000;

/** No limit set anywhere. */
export const EMPTY_LIMITS: QuotaLimits = { total: null, books: null, journalPhotos: null, avatars: null };

/** A limit as the text of a megabyte field: '' not set, '0' no limit. */
export function limitText(limit: number | null): string {
	if (limit === null) return '';
	return String(Math.round((limit / MB) * 100) / 100);
}

/** A megabyte field's text as a limit: '' → null (not set); a number of 0 or more → bytes; anything else → undefined. */
export function parseLimit(text: string): number | null | undefined {
	const s = text.trim().replace(',', '.');
	if (s === '') return null;
	if (!/^\d+(\.\d+)?$/.test(s)) return undefined;
	return Math.round(Number(s) * MB);
}

/** The form's texts as limits, or the first key whose text is not a number. */
export function parseLimits(texts: Record<QuotaKey, string>): { limits: QuotaLimits } | { bad: QuotaKey } {
	const limits = { ...EMPTY_LIMITS };
	for (const k of QUOTA_KEYS) {
		const v = parseLimit(texts[k]);
		if (v === undefined) return { bad: k };
		limits[k] = v;
	}
	return { limits };
}

/** One limit for a list: "no limit", a size, or "" when not set. */
export function limitLabel(limit: number | null): string {
	if (limit === null) return '';
	return limit === 0 ? t('admin.storage.quota.unlimited') : formatBytes(limit);
}

/** A quota's set limits in one line: "Total 1 GB · Books no limit"; "Nothing set" when none is. */
export function limitsLine(l: QuotaLimits): string {
	const parts = QUOTA_KEYS.filter((k) => l[k] !== null).map((k) => `${QUOTA_KEY_LABELS[k]} ${limitLabel(l[k])}`);
	return parts.length > 0 ? parts.join(' · ') : t('admin.storage.quota.notSet');
}

export interface UsageNotice {
	level: 'full' | 'near';
	text: string;
}

/** The user's notice: at a limit first, else near one; null when neither (always, with no quota). */
export function usageNotice(mine: MyStorage): UsageNotice | null {
	const full = mine.full[0];
	if (full) {
		return {
			level: 'full',
			text: t('settings.account.storage.full', {
				what: QUOTA_KEY_LABELS[full.key],
				used: formatBytes(full.usedBytes),
				limit: formatBytes(full.limitBytes)
			})
		};
	}
	const near = mine.near[0];
	if (near) {
		return {
			level: 'near',
			text: t('settings.account.storage.near', {
				what: QUOTA_KEY_LABELS[near.key],
				used: formatBytes(near.usedBytes),
				limit: formatBytes(near.limitBytes)
			})
		};
	}
	return null;
}

/** One category's line for the user: "12 MB" or "12 MB of 50 MB". */
export function usageLine(bytes: number, limitBytes: number): string {
	return limitBytes > 0
		? t('settings.account.storage.of', { used: formatBytes(bytes), limit: formatBytes(limitBytes) })
		: formatBytes(bytes);
}

/** Where a user manages a category's files ('' when nowhere: a cache or a server copy). */
export function manageLink(category: string): string {
	switch (category) {
		case 'books':
			return '/reader';
		case 'journalPhotos':
			return '/journal';
		case 'dictionaries':
			return '/settings?tab=data';
	}
	return '';
}
