// What the Passkeys section of Settings, Account shows (#156). Pure; the
// component renders it.

import type { PasskeyDto, PasskeyList } from '#lib/api/passkeys.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDate } from '#lib/i18n/format.ts';
import type { MfaState } from './mfaView';
import { relativeTime } from './sessionsView';

export type PasskeySection =
	{ kind: 'unsupported'; text: string } | { kind: 'unavailable'; text: string } | { kind: 'ready'; canAdd: boolean };

/** Where the section stands: this browser, this server, the limit. */
export function passkeySection(list: PasskeyList, browserCanUse: boolean): PasskeySection {
	if (!browserCanUse) return { kind: 'unsupported', text: t('account.passkeys.unsupported') };
	if (!list.available) {
		const text =
			list.reason === 'ip_address' || list.reason === 'not_a_domain'
				? t('account.passkeys.needsDomain')
				: t('account.passkeys.needsHttps');
		return { kind: 'unavailable', text };
	}
	return { kind: 'ready', canAdd: list.passkeys.length < list.max };
}

export interface PasskeyRow {
	id: number;
	name: string;
	/** Synced (a password manager) or bound to one device. */
	kind: string;
	created: string;
	lastUsed: string;
}

/** The Passkeys section's rows. */
export function passkeyRows(list: readonly PasskeyDto[], now: Date, tz?: string): PasskeyRow[] {
	return list.map((p) => ({
		id: p.id,
		name: p.name,
		kind: p.backedUp ? t('account.passkeys.kind.synced') : t('account.passkeys.kind.device'),
		created: t('account.passkeys.created', {
			date: formatDate(new Date(p.createdAt), { day: 'numeric', month: 'long', year: 'numeric', timeZone: tz })
		}),
		lastUsed: p.lastUsedAt
			? t('account.passkeys.lastUsed', { when: relativeTime(p.lastUsedAt, now, tz) })
			: t('account.passkeys.neverUsed')
	}));
}

/** Re-authentication asks for a code: an authenticator code, or a recovery code when the second step is a passkey. */
export function needsSecondStep(mfa: MfaState | undefined): boolean {
	return !!mfa && (mfa.totp || (mfa.passkeys ?? 0) > 0);
}

/** A first name for a new passkey: the browser and the platform ("Firefox on Linux"). */
export function defaultPasskeyName(userAgent: string): string {
	const browser = /Edg\//.test(userAgent)
		? 'Edge'
		: /Firefox\//.test(userAgent)
			? 'Firefox'
			: /Chrome\//.test(userAgent)
				? 'Chrome'
				: /Safari\//.test(userAgent)
					? 'Safari'
					: '';
	const platform = /iPhone/.test(userAgent)
		? 'iPhone'
		: /iPad/.test(userAgent)
			? 'iPad'
			: /Android/.test(userAgent)
				? 'Android'
				: /Mac OS X/.test(userAgent)
					? 'Mac'
					: /Windows/.test(userAgent)
						? 'Windows'
						: /Linux/.test(userAgent)
							? 'Linux'
							: '';
	if (browser && platform) return t('account.passkeys.defaultName', { browser, platform });
	return browser || platform || t('account.passkeys.defaultNameBare');
}
