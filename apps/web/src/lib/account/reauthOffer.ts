// The ways the confirm sheet (lib/ui/ConfirmSheet) offers to confirm a sensitive action (#355,
// docs/contracts/auth/reauth-offer.json): what the route accepts crossed with what the person has and where they are.
// Own-account routes take a password (+ the second step), a passkey confirmation (#156) or a fresh sign-in at a
// linked provider (#337, `confirmOwn`); administrator routes the same three since contract 146 (#367,
// admin-reauth.json). The server decides; this only shapes the sheet.

import type { Reauth } from '#lib/admin/reauth.ts';
import type { ProviderProof } from '#lib/api/oidc.ts';
import type { ReauthOffer, ReauthProof } from '#lib/ui/reauth.ts';
import { browserPasskeys, PasskeyCancelled, passkeyConfirm, type PasskeyDeps } from './passkeyFlow';

export type { ReauthOffer, ReauthProof };

export interface ReauthRoute {
	password: boolean;
	passkey: boolean;
	provider: boolean;
}

/** An own-account route (`confirmOwn`): every way. */
export const ACCOUNT_ROUTE: ReauthRoute = { password: true, passkey: true, provider: true };
/** An administrator route (`requireAdminReauth`): every way too since contract 146 (#367). */
export const ADMIN_ROUTE: ReauthRoute = { password: true, passkey: true, provider: true };

export interface ReauthPerson {
	hasPassword: boolean;
	mfa?: { totp?: boolean; passkeys?: number };
	/** The person's linked providers that are enabled on this server, in display order. */
	linked: { slug: string; name: string }[];
}

export interface ReauthEnv {
	passkeysSupported: boolean;
	inShell: boolean;
}

/**
 * The ways the confirm sheet offers to confirm an action: what the route takes, crossed with what the person has and
 * where they are.
 */
export function reauthOffer(person: ReauthPerson, route: ReauthRoute, env: ReauthEnv): ReauthOffer {
	const totp = !!person.mfa?.totp;
	const passkeys = person.mfa?.passkeys ?? 0;
	const password = route.password && person.hasPassword;
	const passkey = route.passkey && passkeys > 0 && env.passkeysSupported;
	const providers = route.provider && !env.inShell ? person.linked.map((p) => ({ slug: p.slug, name: p.name })) : [];
	// The second step goes with a password or a provider confirmation (a passkey is two factors on its own).
	const withCode = password || providers.length > 0;
	const code = !withCode ? 'none' : totp ? 'code' : passkeys > 0 ? 'recovery' : 'none';
	return { password, code, passkey, providers, available: password || passkey || providers.length > 0 };
}

/** One confirmation from the sheet, before it is shaped for a route. */

const codeOf = (code: string | undefined): { code?: string } => {
	const c = code?.trim() ?? '';
	return c ? { code: c } : {};
};

/** The body of an own-account route (`ownProof`). */
export function ownProofBody(proof: ReauthProof): ProviderProof {
	if (proof.kind === 'passkey') return { passkeyConfirmation: proof.confirmation };
	if (proof.kind === 'provider') return { providerConfirmation: proof.confirmation, ...codeOf(proof.code) };
	return { password: proof.password, ...codeOf(proof.code) };
}

/** The body of an administrator route (`currentPassword`, `passkeyConfirmation` or `providerConfirmation`). */
export function adminReauthBody(proof: ReauthProof): Reauth {
	if (proof.kind === 'passkey') return { passkeyConfirmation: proof.confirmation };
	if (proof.kind === 'provider') return { providerConfirmation: proof.confirmation, ...codeOf(proof.code) };
	return { currentPassword: proof.password, ...codeOf(proof.code) };
}

/**
 * The sheet's `confirmPasskey` for this browser (#156): runs the passkey confirmation ceremony and resolves to its
 * token, or to null when the person cancelled it; throws when it failed or passkeys are missing. `api` stands in for
 * the server calls in tests.
 */
export function passkeyConfirmer(win: Window, api?: PasskeyDeps['api']): () => Promise<string | null> {
	return async () => {
		const deps = browserPasskeys(win);
		if (!deps) throw new Error('passkeys unavailable');
		try {
			return await passkeyConfirm({ ...deps, api });
		} catch (err) {
			if (err instanceof PasskeyCancelled) return null;
			throw err;
		}
	};
}
