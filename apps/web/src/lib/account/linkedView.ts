// What Settings, Account, Linked accounts shows (#337). Pure; the component
// renders it.

import type { LinkedAccount, LinkedAccounts } from '#lib/api/oidc.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDate } from '#lib/i18n/format.ts';
import { relativeTime } from './sessionsView';

export interface LinkedRow {
	slug: string;
	name: string;
	link: LinkedAccount | null;
	/** "alice@corp.example · linked 2 December 2026 · used 5 minutes ago", or "Not linked". */
	detail: string;
	/** Offered and not linked yet. */
	canLink: boolean;
}

/** The linked-accounts rows: one per configured provider, then links to providers no longer configured. */
export function linkedRows(data: LinkedAccounts, now: Date, tz?: string): LinkedRow[] {
	const bySlug = new Map(data.links.map((l) => [l.slug, l]));
	const rows: LinkedRow[] = data.providers.map((p) => row(p.slug, p.name, bySlug.get(p.slug) ?? null, true, now, tz));
	for (const l of data.links) {
		if (!data.providers.some((p) => p.slug === l.slug)) rows.push(row(l.slug, l.name, l, false, now, tz));
	}
	return rows;
}

function row(
	slug: string,
	name: string,
	link: LinkedAccount | null,
	offered: boolean,
	now: Date,
	tz?: string
): LinkedRow {
	if (!link) return { slug, name, link, detail: t('account.linked.notLinked'), canLink: offered };
	const parts = [
		...(link.email ? [link.email] : []),
		t('account.linked.since', {
			date: formatDate(new Date(link.createdAt), { day: 'numeric', month: 'long', year: 'numeric', timeZone: tz })
		}),
		link.lastUsedAt
			? t('account.linked.lastUsed', { when: relativeTime(link.lastUsedAt, now, tz) })
			: t('account.linked.neverUsed')
	];
	return { slug, name, link, detail: parts.join(' · '), canLink: false };
}

/** Unlinking one link leaves a way to sign in: a password, a passkey or another link. */
export function canUnlink(data: LinkedAccounts): boolean {
	return data.hasPassword || data.passkeys > 0 || data.links.length > 1;
}

/** The section shows when the server offers a provider or the account has a link. */
export function linkedSectionShown(data: LinkedAccounts | null): boolean {
	return !!data && (data.providers.length > 0 || data.links.length > 0);
}
