// When a PATCH of an administrator route needs the acting administrator's
// re-authentication. Mirrors server/internal/api/admin_reauth_rules.go;
// both are pinned by docs/contracts/auth/admin-reauth.json. (Signing an
// account out, removing a picture or a group member (#367), granting admin,
// creating an administrator, deleting a user, reset links, the two-step
// reset, the mail settings and the server backup always need it.)
import type { AuthSettings } from '#lib/api/adminSettings.ts';

export interface UserPatchChange {
	admin?: boolean;
	disabled?: boolean;
	/** Present (a string or null): the address is set or removed. */
	email?: string | null;
	mustChangePassword?: boolean;
}

/**
 * Whether an account change needs the acting administrator's re-authentication (mirrors the server,
 * admin-reauth.json).
 */
export function userPatchNeedsReauth(targetAdmin: boolean, self: boolean, p: UserPatchChange): boolean {
	if (p.admin === true) return true;
	if ('email' in p) return true;
	// #367 (design §12): locking anyone out or signing them out (a required new password does) re-authenticates.
	if (p.disabled === true || p.mustChangePassword === true) return true;
	return targetAdmin && !self && p.admin === false;
}

export type SettingsPatch = Partial<
	Pick<
		AuthSettings,
		'registration' | 'emailPolicy' | 'mfaEnforced' | 'emailCodeLogin' | 'passwordMinLength' | 'passwordMaxAgeDays'
	>
> & {
	signOutOthers?: boolean;
};

const REGISTRATION: Record<string, number> = { closed: 0, invite: 1, approval: 2, open: 3 };
const EMAIL_POLICY: Record<string, number> = { off: 0, optional: 1, required: 2 };

function moved(rank: Record<string, number>, from: string, to: string | undefined): number {
	if (to === undefined || !(from in rank) || !(to in rank)) return 0;
	return rank[to] - rank[from];
}

/** Whether a sign-in settings change needs re-authentication: one that lowers a protection or signs people out. */
export function settingsPatchNeedsReauth(
	cur: Pick<AuthSettings, 'registration' | 'emailPolicy' | 'mfaEnforced' | 'emailCodeLogin'> &
		Partial<Pick<AuthSettings, 'passwordMinLength' | 'passwordMaxAgeDays'>>,
	p: SettingsPatch
): boolean {
	const minLength = cur.passwordMinLength ?? 12;
	const maxAge = cur.passwordMaxAgeDays ?? 0;
	return (
		(p.passwordMinLength !== undefined && p.passwordMinLength < minLength) ||
		(p.passwordMaxAgeDays !== undefined &&
			maxAge > 0 &&
			(p.passwordMaxAgeDays === 0 || p.passwordMaxAgeDays > maxAge)) ||
		p.signOutOthers === true ||
		(p.mfaEnforced === false && cur.mfaEnforced) ||
		(p.emailCodeLogin === true && !cur.emailCodeLogin) ||
		moved(REGISTRATION, cur.registration, p.registration) > 0 ||
		moved(EMAIL_POLICY, cur.emailPolicy, p.emailPolicy) < 0
	);
}
