// The way back to an admin action after a fresh sign-in at the administrator's linked account (#367, #337). The
// server always returns a confirmation to the account page (/settings?tab=account#oidc=…), which hands it to Ways to sign in (#366); that page completes the
// flow and, for a pending admin action, keeps the confirmation for this tab only (sessionStorage, never sent
// anywhere but the action's route) and goes back to the admin page, which reopens its confirm sheet confirmed.
// The confirmation itself is short-lived and bound to this session by the server.

import type { FlowStorage } from '#lib/account/oidcFlow.ts';

export const ADMIN_CONFIRM_KEY = 'qinqin.admin.confirmation';

/** Where the admin action lives: the admin pages of Settings only, never another site or page. */
export function safeAdminBack(back: string): string | null {
	if (!back.startsWith('/settings?')) return null;
	const params = new URLSearchParams(back.slice('/settings?'.length));
	return params.get('tab') === 'admin' ? back : null;
}

export interface KeptConfirmation {
	back: string;
	action: string;
	provider: string;
	confirmation: string;
}

/** Keeps a confirmation for the admin page; false when `back` is not an admin page or storage refuses. */
export function keepAdminConfirmation(storage: FlowStorage, kept: KeptConfirmation): boolean {
	if (safeAdminBack(kept.back) === null) return false;
	try {
		storage.setItem(ADMIN_CONFIRM_KEY, JSON.stringify(kept));
		return true;
	} catch {
		return false;
	}
}

/**
 * Takes the kept confirmation once, when it belongs to the page at `here` (path and query). With `wants`, a
 * confirmation for this page whose action this part does not know is left for another part of the same page
 * (#367: Backups, Storage and Moderation hold several parts).
 */
export function takeAdminConfirmation(
	storage: FlowStorage,
	here: string,
	wants?: (action: string) => boolean
): KeptConfirmation | null {
	let raw: string | null;
	try {
		raw = storage.getItem(ADMIN_CONFIRM_KEY);
		if (raw === null) return null;
	} catch {
		return null;
	}
	let kept: KeptConfirmation | null;
	try {
		const k = JSON.parse(raw) as Partial<KeptConfirmation>;
		const ok = ['back', 'action', 'provider', 'confirmation'].every(
			(x) => typeof k[x as keyof KeptConfirmation] === 'string' && k[x as keyof KeptConfirmation] !== ''
		);
		kept = ok && k.back === here ? (k as KeptConfirmation) : null;
	} catch {
		kept = null;
	}
	if (kept && wants && !wants(kept.action)) return null;
	try {
		storage.removeItem(ADMIN_CONFIRM_KEY);
	} catch {
		return null;
	}
	return kept;
}
