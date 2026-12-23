// Re-authentication of the acting administrator before a destructive admin
// action: the proof a route takes (a passkey confirmation, their own password
// and the second step, or a linked-account confirmation, #367) and the fixed
// sentences for its refusals. The confirm sheet (AdminConfirm) asks for it;
// the server decides.

import { t, type MessageKey } from '#lib/i18n/index.ts';

export type Reauth =
	| { currentPassword: string; code?: string }
	| { passkeyConfirmation: string }
	| { providerConfirmation: string; code?: string };

/** The fallback text of a refused re-authentication. */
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
