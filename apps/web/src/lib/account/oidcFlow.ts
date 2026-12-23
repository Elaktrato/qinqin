// The browser side of a sign-in provider flow (#337, docs/contracts/auth/oidc.json).
// Start answers the provider's URL and a binding secret; the secret is kept
// in this tab's sessionStorage (never sent anywhere but complete) while the
// browser visits the provider. The server's callback brings the browser back
// with #oidc=<handoff> or #oidc-error=<code>; the page then completes the flow
// with the handoff and the secret. A handoff without the secret is worthless,
// so a stolen link or a flow started in another browser cannot sign anyone in.

import type { MessageKey } from '#lib/i18n/index.ts';
import type { OidcComplete, OidcStart, ProviderButton } from '#lib/api/oidc.ts';

export const OIDC_FLOW_KEY = 'qinqin.oidc.flow';

/** What the page should do after the return, beside completing the flow. */
export type PendingAction =
	| { kind: 'signIn' }
	| { kind: 'link'; slug: string }
	| { kind: 'confirm'; then: 'link'; slug: string }
	| { kind: 'confirm'; then: 'unlink'; linkId: number }
	| { kind: 'confirm'; then: 'password' }
	/** An admin action waiting on its confirm sheet (#367): `back` is the admin page, `action` the sheet to reopen. */
	| { kind: 'confirm'; then: 'admin'; back: string; action: string; provider: string };

export interface FlowStorage {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
	removeItem(key: string): void;
}

interface Kept {
	binding: string;
	pending?: PendingAction | null;
}

/** The handoff and error a provider sign-in's return address carries in its fragment; null when absent. */
export function readOidcFragment(hash: string): { handoff: string | null; error: string | null } {
	const params = new URLSearchParams(hash.startsWith('#') ? hash.slice(1) : hash);
	return { handoff: params.get('oidc') || null, error: params.get('oidc-error') || null };
}

const ERROR_KEYS: Record<string, MessageKey> = {
	flow_expired: 'auth.oidc.error.expired',
	cancelled: 'auth.oidc.error.cancelled',
	provider_error: 'auth.oidc.error.provider',
	token_invalid: 'auth.oidc.error.invalid',
	busy: 'auth.oidc.error.busy'
};

/** The text of a callback error code; an unknown code reads as a refused sign-in. */
export function oidcErrorKey(code: string): MessageKey {
	return Object.hasOwn(ERROR_KEYS, code) ? ERROR_KEYS[code] : 'auth.oidc.error.invalid';
}

/**
 * The provider buttons to show. In the Android shell none (plan Ruling): the
 * provider's page would open in the system browser and the sign-in would end
 * there, not in the app, until the shell takes the handoff back.
 */
export function providerButtons(options: { providers?: ProviderButton[] } | null, inShell: boolean): ProviderButton[] {
	if (inShell || !options?.providers) return [];
	return options.providers;
}

/** Starts a flow, keeps its binding (and what to do on return) and sends the browser to the provider. */
export async function goToProvider(
	start: () => Promise<OidcStart>,
	pending: PendingAction | null,
	deps: { storage: FlowStorage; assign: (url: string) => void }
): Promise<void> {
	const started = await start();
	const kept: Kept = { binding: started.binding, pending };
	// Throws in a browser without storage: better no flow than one that cannot finish.
	deps.storage.setItem(OIDC_FLOW_KEY, JSON.stringify(kept));
	deps.assign(started.url);
}

function take(storage: FlowStorage): Kept | null {
	try {
		const raw = storage.getItem(OIDC_FLOW_KEY);
		storage.removeItem(OIDC_FLOW_KEY);
		if (!raw) return null;
		const kept = JSON.parse(raw) as Kept;
		return typeof kept.binding === 'string' && kept.binding ? kept : null;
	} catch {
		return null;
	}
}

export type FlowOutcome =
	{ kind: 'done'; result: OidcComplete; pending: PendingAction | null } | { kind: 'error'; key: MessageKey };

/**
 * After the return: null without an #oidc fragment; otherwise the completed
 * flow, or the text of why it cannot finish. The kept binding is used once.
 * `complete` errors (an API refusal) propagate to the caller.
 */
export async function finishProviderFlow(
	hash: string,
	storage: FlowStorage,
	complete: (handoff: string, binding: string) => Promise<OidcComplete>
): Promise<FlowOutcome | null> {
	const { handoff, error } = readOidcFragment(hash);
	if (!handoff && !error) return null;
	const kept = take(storage);
	if (error) return { kind: 'error', key: oidcErrorKey(error) };
	if (!kept) return { kind: 'error', key: 'auth.oidc.error.elsewhere' };
	return { kind: 'done', result: await complete(handoff!, kept.binding), pending: kept.pending ?? null };
}

/** The tab's sessionStorage, or a stand-in that refuses (private mode, tests without a window). */
export function flowStorage(): FlowStorage {
	try {
		return window.sessionStorage;
	} catch {
		return {
			getItem: () => null,
			setItem: () => {
				throw new Error('no session storage');
			},
			removeItem: () => undefined
		};
	}
}
