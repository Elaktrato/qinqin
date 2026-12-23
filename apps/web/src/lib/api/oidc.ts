// Sign-in providers (OpenID Connect) and linked sign-in accounts (#337,
// docs/contracts/auth/oidc.json). A flow is start → the provider → the
// server's callback (which sends the browser back with #oidc=<handoff>) →
// complete with the binding secret the start answered.

import type { Reauth } from '#lib/admin/reauth.ts';
import { api } from './client';
import type { LoginBody } from './mfa';
import type { OwnProof } from './passkeys';

export interface ProviderButton {
	slug: string;
	name: string;
}

/** What start answers: where to send the browser and the secret that finishes the flow. */
export interface OidcStart {
	url: string;
	binding: string;
	expiresAt: string;
}

export interface LinkedAccount {
	id: number;
	providerId: number;
	slug: string;
	name: string;
	/** The email the provider showed at linking (display only). */
	email: string | null;
	createdAt: string;
	lastUsedAt: string | null;
}

export interface LinkedAccounts {
	available: boolean;
	providers: ProviderButton[];
	links: LinkedAccount[];
	hasPassword: boolean;
	passkeys: number;
}

/** A completed link or confirmation; a sign-in completes with a LoginBody. */
export type OidcComplete =
	| LoginBody
	| { status: 'linked'; link: LinkedAccount }
	| { status: 'confirmed'; confirmation: string; expiresAt: string };

/** A proof of a sensitive change, with a provider confirmation as one more way. */
export interface ProviderProof extends OwnProof {
	providerConfirmation?: string;
}

/**
 * POST /api/auth/oidc/{slug}/start (no auth): starts a sign-in with an identity provider; returns where to send the
 * browser.
 */
export function startProviderSignIn(
	slug: string,
	opts: { invite?: string; return?: 'web' | 'app' } = {}
): Promise<OidcStart> {
	return api<OidcStart, 'POST /api/auth/oidc/{slug}/start'>(`/api/auth/oidc/${encodeURIComponent(slug)}/start`, {
		method: 'POST',
		body: opts,
		auth: false
	});
}

/** Completes a flow; the bearer is sent when signed in (a link or confirmation needs the session that began it). */
export function completeProvider(handoff: string, binding: string, signedIn: boolean): Promise<OidcComplete> {
	return api<OidcComplete, 'POST /api/auth/oidc/complete'>('/api/auth/oidc/complete', {
		method: 'POST',
		body: { handoff, binding },
		auth: signedIn
	});
}

/** GET /api/account/oidc: the identity-provider accounts linked to the person's account. */
export function listLinkedAccounts(): Promise<LinkedAccounts> {
	return api<LinkedAccounts, 'GET /api/account/oidc'>('/api/account/oidc');
}

/** POST /api/account/oidc/{slug}/link: starts linking an identity-provider account; re-authenticated. */
export function startLink(slug: string, proof: ProviderProof): Promise<OidcStart> {
	return api<OidcStart, 'POST /api/account/oidc/{slug}/link'>(`/api/account/oidc/${encodeURIComponent(slug)}/link`, {
		method: 'POST',
		body: proof
	});
}

/** POST /api/account/oidc/{slug}/confirm: starts a re-authentication through the identity provider. */
export function startProviderConfirm(slug: string): Promise<OidcStart> {
	return api<OidcStart, 'POST /api/account/oidc/{slug}/confirm'>(
		`/api/account/oidc/${encodeURIComponent(slug)}/confirm`,
		{ method: 'POST', body: {} }
	);
}

/** DELETE /api/account/oidc/links/{id}: unlinks an identity-provider account; re-authenticated. */
export function unlinkAccount(id: number, proof: ProviderProof): Promise<void> {
	return api<void, 'DELETE /api/account/oidc/links/{id}'>(`/api/account/oidc/links/${id}`, {
		method: 'DELETE',
		body: proof
	});
}

/** The first password of an account made through a provider, confirmed with the provider or a passkey (+ code). */
export function setFirstPassword(newPassword: string, proof: ProviderProof): Promise<{ status: 'ok' }> {
	return api<{ status: 'ok' }, 'POST /api/account/password'>('/api/account/password', {
		method: 'POST',
		body: { newPassword, signOutOthers: false, ...proof }
	});
}

// ── Admin ───────────────────────────────────────────────────────────────

/** What a provider speaks (#343): OpenID Connect, or a built-in OAuth 2.0 adapter. */
export type ProviderKind = 'oidc' | 'github' | 'discord' | 'x';

export interface AdminProvider {
	id: number;
	slug: string;
	kind: ProviderKind;
	name: string;
	issuer: string;
	clientId: string;
	secret: 'none' | 'set' | 'undecryptable';
	scopes: string;
	enabled: boolean;
	allowSignup: boolean;
	trustMfa: boolean;
	/** The ID token claim read for groupRules (#379); '' reads none. Missing before contract 182. */
	groupsClaim?: string;
	groupRules?: OidcGroupRule[];
	createdAt: string;
	updatedAt: string;
	links: number;
	onlyMethod: number;
}

/** A stored group rule (#379): an exact claim value and the group, or the admin role (group null), it gives. */
export interface OidcGroupRule {
	value: string;
	group: { id: number; name: string } | null;
	admin: boolean;
}

/** A group rule as sent: a group id, or admin true. */
export interface OidcGroupRuleInput {
	value: string;
	groupId?: number;
	admin?: boolean;
}

export interface AdminProviders {
	providers: AdminProvider[];
	available: boolean;
	secretsAvailable: boolean;
	callbackUrl?: string;
	reason?: string;
}

export interface ProviderInput {
	slug?: string;
	/** POST only; never changes. */
	kind?: ProviderKind;
	name?: string;
	issuer?: string;
	clientId?: string;
	/** Omitted: unchanged; '': removed. */
	clientSecret?: string;
	scopes?: string;
	enabled?: boolean;
	allowSignup?: boolean;
	trustMfa?: boolean;
	groupsClaim?: string;
	/** Present: replaces every rule. */
	groupRules?: OidcGroupRuleInput[];
	currentPassword?: string;
	code?: string;
	passkeyConfirmation?: string;
}

/** GET /api/admin/oidc/providers: the configured identity providers. */
export function adminListProviders(): Promise<AdminProviders> {
	return api<AdminProviders, 'GET /api/admin/oidc/providers'>('/api/admin/oidc/providers');
}

/** POST /api/admin/oidc/providers: adds an identity provider; returns the full list. */
export function adminCreateProvider(input: ProviderInput): Promise<AdminProviders> {
	return api<AdminProviders, 'POST /api/admin/oidc/providers'>('/api/admin/oidc/providers', {
		method: 'POST',
		body: input
	});
}

/** PUT /api/admin/oidc/providers/{id}: replaces an identity provider's settings; returns the full list. */
export function adminUpdateProvider(id: number, input: ProviderInput): Promise<AdminProviders> {
	return api<AdminProviders, 'PUT /api/admin/oidc/providers/{id}'>(`/api/admin/oidc/providers/${id}`, {
		method: 'PUT',
		body: input
	});
}

/** DELETE /api/admin/oidc/providers/{id}: removes an identity provider; re-authenticated. */
export function adminDeleteProvider(id: number, reauth: Reauth): Promise<void> {
	return api<void, 'DELETE /api/admin/oidc/providers/{id}'>(`/api/admin/oidc/providers/${id}`, {
		method: 'DELETE',
		body: reauth
	});
}
