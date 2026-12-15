// Settings, Admin, Sign-in: the sign-in providers (#337). Pure; the
// component renders it. The re-authentication rule mirrors the server's
// (docs/contracts/auth/admin-reauth.json, "oidcProvider").

import type { AdminProvider, AdminProviders, ProviderInput } from '#lib/api/oidc.ts';
import type { MessageKey } from '#lib/i18n/index.ts';

export interface ProviderDraft {
	slug: string;
	name: string;
	issuer: string;
	clientId: string;
	/** Typed in the form; '' keeps the stored secret on an edit. */
	clientSecret: string;
	removeSecret: boolean;
	scopes: string;
	enabled: boolean;
	allowSignup: boolean;
	trustMfa: boolean;
}

export function blankDraft(): ProviderDraft {
	return {
		slug: '',
		name: '',
		issuer: '',
		clientId: '',
		clientSecret: '',
		removeSecret: false,
		scopes: '',
		enabled: true,
		allowSignup: false,
		trustMfa: false
	};
}

export function draftOf(p: AdminProvider): ProviderDraft {
	return {
		slug: p.slug,
		name: p.name,
		issuer: p.issuer,
		clientId: p.clientId,
		clientSecret: '',
		removeSecret: false,
		scopes: p.scopes,
		enabled: p.enabled,
		allowSignup: p.allowSignup,
		trustMfa: p.trustMfa
	};
}

export function providerCreate(d: ProviderDraft): ProviderInput {
	return {
		slug: d.slug.trim(),
		name: d.name.trim(),
		issuer: d.issuer.trim(),
		clientId: d.clientId.trim(),
		...(d.clientSecret ? { clientSecret: d.clientSecret } : {}),
		scopes: d.scopes.trim(),
		enabled: d.enabled,
		allowSignup: d.allowSignup,
		trustMfa: d.trustMfa
	};
}

/** The PUT body: only the fields that changed (the slug and the issuer never do). */
export function providerUpdate(cur: AdminProvider, d: ProviderDraft): ProviderInput {
	const out: ProviderInput = {};
	if (d.name.trim() !== cur.name) out.name = d.name.trim();
	if (d.clientId.trim() !== cur.clientId) out.clientId = d.clientId.trim();
	if (d.scopes.trim() !== cur.scopes) out.scopes = d.scopes.trim();
	if (d.enabled !== cur.enabled) out.enabled = d.enabled;
	if (d.allowSignup !== cur.allowSignup) out.allowSignup = d.allowSignup;
	if (d.trustMfa !== cur.trustMfa) out.trustMfa = d.trustMfa;
	if (d.clientSecret) out.clientSecret = d.clientSecret;
	else if (d.removeSecret) out.clientSecret = '';
	return out;
}

/** Whether an update needs the administrator's password: it opens a way in or lowers a protection. */
export function providerReauthNeeded(
	cur: Pick<AdminProvider, 'enabled' | 'allowSignup' | 'trustMfa' | 'clientId'>,
	patch: Partial<Pick<ProviderInput, 'enabled' | 'allowSignup' | 'trustMfa' | 'clientId' | 'clientSecret'>>
): boolean {
	const on = (v: boolean | undefined, was: boolean) => v === true && !was;
	return (
		on(patch.enabled, cur.enabled) ||
		on(patch.allowSignup, cur.allowSignup) ||
		on(patch.trustMfa, cur.trustMfa) ||
		patch.clientSecret !== undefined ||
		(patch.clientId !== undefined && patch.clientId !== cur.clientId)
	);
}

/** Why provider sign-in is not offered on this server, or null when it is. */
export function availabilityKey(list: Pick<AdminProviders, 'available' | 'reason'>): MessageKey | null {
	if (list.available) return null;
	return list.reason === 'no_public_url' ? 'admin.signin.needsPublicUrl' : 'admin.signin.needsHttps';
}
