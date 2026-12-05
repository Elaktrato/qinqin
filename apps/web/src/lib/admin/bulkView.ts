// The bulk account actions dialog (#316, docs/contracts/auth/admin-bulk.json): what the options mean, what the
// confirmation says and what goes to the server. The server decides; this only shapes the form.
import type { BulkPreview, BulkRequest, BulkResult, BulkScope } from '#lib/api/adminUsers.ts';
import { t } from '#lib/i18n/index.ts';

export interface BulkOptions {
	requireChange: boolean;
	signOut: boolean;
	revokeTokens: boolean;
	notify: boolean;
}

export const NO_OPTIONS: BulkOptions = { requireChange: false, signOut: false, revokeTokens: false, notify: false };

/** A required change signs out and revokes tokens too: the form shows those boxes ticked and fixed. */
export function effectiveOptions(o: BulkOptions): BulkOptions {
	return o.requireChange ? { ...o, signOut: true, revokeTokens: true } : o;
}

/** Something to do: a password change or a sign-out. */
export function canApply(o: BulkOptions): boolean {
	return o.requireChange || o.signOut;
}

/**
 * Whether the confirmation asks for a code: the administrator has an authenticator, or a passkey as the second
 * step (then a recovery code), or the server already said code_invalid. Stricter than other admin actions.
 */
export function bulkNeedsCode(mfa: { totp?: boolean; passkeys?: number } | undefined, sawCodeInvalid: boolean): boolean {
	return !!mfa?.totp || (mfa?.passkeys ?? 0) > 0 || sawCodeInvalid;
}

export function bulkRequest(
	scope: BulkScope,
	o: BulkOptions,
	proof: { currentPassword: string; code?: string } | { passkeyConfirmation: string },
	mailConfigured: boolean
): BulkRequest {
	const e = effectiveOptions(o);
	return {
		scope,
		requirePasswordChange: e.requireChange,
		signOut: e.signOut,
		revokeTokens: e.revokeTokens,
		notify: e.notify && mailConfigured,
		...proof
	};
}

/** The confirmation's description of what the scope reaches. */
export function previewLines(p: BulkPreview): string[] {
	const lines = [
		t('admin.bulk.preview.line', {
			people: t('admin.bulk.preview.people', { count: p.users }),
			sessions: t('admin.bulk.preview.sessions', { count: p.sessions })
		})
	];
	if (p.tokens > 0) lines.push(t('admin.bulk.preview.tokenLine', { tokens: t('admin.bulk.preview.tokens', { count: p.tokens }) }));
	if (p.includesSelf) lines.push(t('admin.bulk.preview.includesSelf'));
	// Accounts made through a sign-in provider have no password (#337).
	if ((p.passwordless ?? 0) > 0) lines.push(t('admin.bulk.preview.passwordless', { count: p.passwordless! }));
	return lines;
}

/** The status line after the action. */
export function doneText(r: BulkResult): string {
	const done = t('admin.bulk.done', {
		people: t('admin.bulk.preview.people', { count: r.users }),
		sessions: t('admin.bulk.done.sessions', { count: r.sessions }),
		tokens: t('admin.bulk.preview.tokens', { count: r.tokens })
	});
	return r.emailsQueued > 0 ? `${done} ${t('admin.bulk.emailsQueued', { count: r.emailsQueued })}` : done;
}
