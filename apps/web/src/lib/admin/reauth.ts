// Re-authentication of the acting administrator before a destructive admin
// action (grant admin, create an administrator, delete a user, issue a reset
// link, reset someone's two-step sign-in, server backup, the bulk actions):
// a passkey confirmation, or their own password and the second step whatever
// it is: a current authenticator or unused recovery code, or an unused
// recovery code when the second step is a passkey (#330 review accounts-1).
// The server decides; these rules only shape the form.

import { t, type MessageKey } from '#lib/i18n/index.ts';

export type Reauth =
	| { currentPassword: string; code?: string }
	| { passkeyConfirmation: string }
	| { providerConfirmation: string; code?: string };

/** The part of the signed-in user's two-step state the form looks at. */
export interface ReauthMfa {
	totp?: boolean;
	passkeys?: number;
}

/**
 * Whether to ask for a code: the administrator has an authenticator or a
 * passkey, or the server already answered code_invalid (a stale copy of the
 * signed-in user, e.g. an authenticator added in another tab, can still finish).
 */
export function reauthNeedsCode(mfa: ReauthMfa | undefined, sawCodeInvalid: boolean): boolean {
	return !!mfa?.totp || (mfa?.passkeys ?? 0) > 0 || sawCodeInvalid;
}

/** The code field's label: a recovery code when the second step is a passkey alone. */
export function reauthCodeLabel(mfa: ReauthMfa | undefined): MessageKey {
	return !mfa?.totp && (mfa?.passkeys ?? 0) > 0 ? 'admin.reauth.recoveryCode' : 'admin.reauth.code';
}

export function reauthReady(password: string, needsCode: boolean, code: string, passkey = ''): boolean {
	return passkey !== '' || (password !== '' && (!needsCode || code.trim() !== ''));
}

export function reauthBody(password: string, needsCode: boolean, code: string, passkey = ''): Reauth {
	if (passkey !== '') return { passkeyConfirmation: passkey };
	const c = code.trim();
	return needsCode && c ? { currentPassword: password, code: c } : { currentPassword: password };
}

export function reauthErrorFallback(): string {
	return t('admin.reauth.error.fallback');
}

// Fixed sentences, never the server's message.
const TEXT: Record<string, MessageKey> = {
	wrong_password: 'admin.reauth.error.wrongPassword',
	password_required: 'admin.reauth.error.passwordRequired',
	code_invalid: 'admin.reauth.error.codeInvalid',
	rate_limited: 'admin.reauth.error.rateLimited',
	busy: 'admin.reauth.error.busy',
	confirmation_invalid: 'admin.reauth.error.confirmationInvalid'
};

/** The sentence for a re-authentication refusal, else `fallback`. */
export function reauthError(code: string | undefined, fallback = reauthErrorFallback()): string {
	return code && Object.hasOwn(TEXT, code) ? t(TEXT[code]) : fallback;
}

/** After a refusal: which field takes focus, and which one is cleared. */
export function reauthFocus(code: string | undefined): { focus: 'password' | 'code'; clear: 'password' | 'code' | null } {
	if (code === 'code_invalid') return { focus: 'code', clear: 'code' };
	if (code === 'wrong_password') return { focus: 'password', clear: 'password' };
	return { focus: 'password', clear: null };
}
