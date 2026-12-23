// The server's sign-in settings as Security and Sign-up change them (#316, #321; AdminSecurity and AdminSignup boards,
// #367): one PATCH per change, and a change that lowers a protection or signs people out (the server's rule,
// docs/contracts/auth/admin-reauth.json authSettings) goes through the admin confirm sheet with the administrator's
// re-authentication. Cancelling redraws the controls from the stored settings (`shown`).
import { errorText } from '#lib/api/apiErrors.ts';
import {
	getAuthSettings,
	patchAuthSettings,
	type AuthSettings,
	type EmailPolicy,
	type Registration
} from '#lib/api/adminSettings.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { AdminConfirm, type AdminAction } from './adminConfirm.svelte.ts';
import { settingsPatchNeedsReauth, type SettingsPatch } from './adminReauthRules';
import type { ReauthPerson } from '#lib/account/reauthOffer.ts';

const REGISTRATION_SAVED: Record<Registration, MessageKey> = {
	closed: 'admin.security.saved.registration.closed',
	invite: 'admin.security.saved.registration.invite',
	approval: 'admin.security.saved.registration.approval',
	open: 'admin.security.saved.registration.open'
};
const EMAIL_SAVED: Record<EmailPolicy, MessageKey> = {
	off: 'admin.security.saved.email.off',
	optional: 'admin.security.saved.email.optional',
	required: 'admin.security.saved.email.required'
};

const PATCH_KEYS = [
	'registration',
	'emailPolicy',
	'mfaEnforced',
	'emailCodeLogin',
	'passwordMinLength',
	'passwordMaxAgeDays',
	'signOutOthers'
] as const;

/** The sentence after a change was saved. */
export function savedText(patch: SettingsPatch): string {
	if (patch.registration) return t(REGISTRATION_SAVED[patch.registration]);
	if (patch.emailPolicy) return t(EMAIL_SAVED[patch.emailPolicy]);
	if (patch.mfaEnforced !== undefined) return t('admin.security.saved.mfa');
	if (patch.emailCodeLogin !== undefined) return t('admin.security.saved.emailCode');
	return t('admin.security.saved.passwords');
}

/** A patch kept in an action id (the way back from a linked-account sign-in): only the known keys, else null. */
export function patchFromId(id: string): SettingsPatch | null {
	if (!id.startsWith('settings:')) return null;
	try {
		const raw = JSON.parse(id.slice('settings:'.length)) as Record<string, unknown>;
		if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return null;
		const keys = Object.keys(raw);
		if (keys.length === 0 || !keys.every((k) => (PATCH_KEYS as readonly string[]).includes(k))) return null;
		return raw as SettingsPatch;
	} catch {
		return null;
	}
}

/**
 * The sign-in settings as Security and Sign-up change them: one PATCH per change, through the confirm sheet when
 * re-authentication is needed.
 */
export class AuthSettingsEditor {
	settings = $state<AuthSettings | null>(null);
	error = $state('');
	status = $state('');
	busy = $state(false);
	/** Bumped to redraw the controls from the stored settings (after a cancel or a refusal). */
	shown = $state(0);
	readonly confirm: AdminConfirm;

	constructor(opts: { here: () => string; mfa: () => ReauthPerson['mfa'] }) {
		this.confirm = new AdminConfirm(opts);
	}

	async load(): Promise<void> {
		try {
			this.settings = await getAuthSettings();
			this.error = '';
			this.confirm.resume((id) => {
				const patch = patchFromId(id);
				return patch ? this.#action(patch) : null;
			});
		} catch (err) {
			this.error = errorText(err, t('admin.security.error.load'));
		}
	}

	#action(patch: SettingsPatch): AdminAction {
		return {
			id: `settings:${JSON.stringify(patch)}`,
			title: t('admin.security.confirm.title'),
			text: t('admin.security.confirm.text'),
			confirmLabel: t('admin.security.confirm.submit'),
			reauth: true,
			failed: t('admin.security.error.save'),
			oncancel: () => this.shown++,
			run: async (proof) => {
				this.settings = await patchAuthSettings({ ...patch, ...(proof ?? {}) });
				this.status = savedText(patch);
			}
		};
	}

	/** Saves one change; one that lowers a protection asks for the confirmation first. */
	async change(patch: SettingsPatch): Promise<void> {
		const cur = this.settings;
		if (this.busy || !cur) return;
		this.status = '';
		this.error = '';
		if (settingsPatchNeedsReauth(cur, patch)) {
			this.confirm.ask(this.#action(patch));
			return;
		}
		this.busy = true;
		try {
			this.settings = await patchAuthSettings(patch);
			this.status = savedText(patch);
		} catch (err) {
			this.error = errorText(err, t('admin.security.error.save'));
			this.shown++;
		} finally {
			this.busy = false;
		}
	}
}
