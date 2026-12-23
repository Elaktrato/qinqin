import type { AdminUserDto } from '#lib/api/adminUsers.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { formatRelative } from '#lib/i18n/format.ts';
import { hasSecondStep } from './mfaResetView';
import { userPatchNeedsReauth, type UserPatchChange } from './adminReauthRules';

/**
 * Actions that always ask the acting administrator to confirm it's them (docs/contracts/auth/admin-reauth.json,
 * contract 146, #367): everything that signs someone out, locks them out or removes their data.
 */
const ALWAYS_REAUTH: ReadonlySet<UserActionId> = new Set([
	'makeAdmin',
	'resetLink',
	'delete',
	'signOutEverywhere',
	'removePicture',
	'resetMfa'
]);

/** The PATCH an account action sends (none for the other actions). */
export function actionPatch(id: UserActionId): UserPatchChange | null {
	switch (id) {
		case 'makeAdmin':
			return { admin: true };
		case 'removeAdmin':
			return { admin: false };
		case 'disable':
			return { disabled: true };
		case 'enable':
			return { disabled: false };
		case 'requirePasswordChange':
			return { mustChangePassword: true };
		default:
			return null;
	}
}

/** Whether an account action re-authenticates, by the server's rule. */
export function actionNeedsReauth(id: UserActionId, target: { admin: boolean; self: boolean }): boolean {
	if (ALWAYS_REAUTH.has(id)) return true;
	const p = actionPatch(id);
	return p !== null && userPatchNeedsReauth(target.admin, target.self, p);
}

/** Why the last administrator cannot be removed. */
export function lastAdminReason(): string {
	return t('admin.users.lastAdminReason');
}

export type UserActionId =
	| 'makeAdmin'
	| 'removeAdmin'
	| 'disable'
	| 'enable'
	| 'requirePasswordChange'
	| 'resetLink'
	| 'revokeResetLink'
	| 'signOutEverywhere'
	| 'resetMfa'
	| 'removePicture'
	| 'delete';

/** "Never", "Just now", "5 minutes ago", ... from an injected now. */
export function lastSeenLabel(iso: string | null, now: Date): string {
	if (!iso) return t('admin.users.lastSeen.never');
	const then = Date.parse(iso);
	if (Number.isNaN(then)) return t('admin.users.lastSeen.never');
	const minutes = Math.floor((now.getTime() - then) / 60000);
	if (minutes < 1) return t('admin.users.lastSeen.justNow');
	if (minutes < 60) return formatRelative(-minutes, 'minute');
	const hours = Math.floor(minutes / 60);
	if (hours < 24) return formatRelative(-hours, 'hour');
	return formatRelative(-Math.floor(hours / 24), 'day');
}

/** The active administrators: admin and not disabled. */
function activeAdmins(users: readonly AdminUserDto[]): number {
	return users.filter((u) => u.admin && !u.disabled).length;
}

export const USER_FILTERS = ['all', 'admins', 'disabled', 'noTwoStep'] as const;
export type UserFilter = (typeof USER_FILTERS)[number];

export const USER_FILTER_KEYS: Readonly<Record<UserFilter, MessageKey>> = {
	all: 'admin.users.filter.all',
	admins: 'admin.users.filter.admins',
	disabled: 'admin.users.filter.disabled',
	noTwoStep: 'admin.users.filter.noTwoStep'
};

export interface UserListRow {
	id: number;
	username: string;
	/** "Admin · 2 hours ago". */
	sub: string;
	/** What needs attention, in words (never colour alone). */
	flag?: string;
	/** The flag is a problem (disabled), not just a note. */
	bad: boolean;
	self: boolean;
	avatarUrl: string | null;
}

function flagOf(u: AdminUserDto): string | undefined {
	if (u.disabled) return t('admin.users.flag.disabled');
	if (u.mustChangePassword) return t('admin.users.flag.mustChangePassword');
	if (u.mfa && !hasSecondStep(u)) return t('admin.users.flag.noTwoStep');
	return undefined;
}

/** The accounts list (AdminUsers board): the filter, then a search over the user name and the address. */
export function userListRows(
	users: readonly AdminUserDto[],
	filter: UserFilter,
	query: string,
	selfId: number,
	now: Date
): UserListRow[] {
	const q = query.trim().toLowerCase();
	return users
		.filter((u) => {
			if (filter === 'admins' && !u.admin) return false;
			if (filter === 'disabled' && !u.disabled) return false;
			if (filter === 'noTwoStep' && (!u.mfa || hasSecondStep(u))) return false;
			return q === '' || u.username.toLowerCase().includes(q) || (u.email ?? '').toLowerCase().includes(q);
		})
		.map((u) => ({
			id: u.id,
			username: u.username,
			sub: t('admin.users.sub', {
				role: u.admin ? t('admin.users.role.admin') : t('admin.users.role.member'),
				seen: lastSeenLabel(u.lastSeenAt, now)
			}),
			flag: flagOf(u),
			bad: u.disabled,
			self: u.id === selfId,
			avatarUrl: u.avatarUrl ?? null
		}));
}

export interface AccountView {
	self: boolean;
	/** The last active administrator: no demote, disable or delete. */
	lastAdmin: boolean;
	lastAdminReason?: string;
	canDisable: boolean;
	canDelete: boolean;
	canResetMfa: boolean;
	hasPicture: boolean;
}

/**
 * What one account's page offers (AdminUser board). The own account has no disable, delete or two-step reset
 * (Settings, Account does those); the last active administrator cannot be demoted, disabled or deleted, and says
 * why; the two-step reset only for someone with a second step; Remove picture only with a picture.
 */
export function accountView(user: AdminUserDto, users: readonly AdminUserDto[], selfId: number): AccountView {
	const self = user.id === selfId;
	const lastAdmin = user.admin && !user.disabled && activeAdmins(users) <= 1;
	return {
		self,
		lastAdmin,
		...(lastAdmin ? { lastAdminReason: lastAdminReason() } : {}),
		canDisable: !self && !lastAdmin,
		canDelete: !self && !lastAdmin,
		canResetMfa: !self && hasSecondStep(user),
		hasPicture: !!user.avatarUrl
	};
}

// No look-alike characters (0/O, 1/l/I) so the password survives being read out.
const ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789';

const UPPER = 'ABCDEFGHJKLMNPQRSTUVWXYZ';
const LOWER = 'abcdefghijkmnopqrstuvwxyz';
const DIGITS = '23456789';

type Fill = (bytes: Uint8Array<ArrayBuffer>) => Uint8Array<ArrayBuffer>;
const cryptoFill: Fill = (b) => crypto.getRandomValues(b);

/** Rounds of random bytes a draw may take before the source counts as broken (a real one needs one or two). */
const MAX_ROUNDS = 64;

/** sampleFrom returns `length` characters of `set` by unbiased rejection sampling over `fill`; bounded. */
function sampleFrom(set: string, length: number, fill: Fill): string {
	const limit = 256 - (256 % set.length);
	let out = '';
	for (let round = 0; out.length < length; round++) {
		if (round === MAX_ROUNDS) throw new Error('the random source gave no usable bytes');
		for (const byte of fill(new Uint8Array(length * 2))) {
			if (byte < limit && out.length < length) out += set[byte % set.length];
		}
	}
	return out;
}

/** sampleChars returns `length` characters of the alphabet by unbiased rejection sampling over `fill`. */
export function sampleChars(length: number, fill: Fill = cryptoFill): string {
	return sampleFrom(ALPHABET, length, fill);
}

/**
 * generateTempPassword returns four groups of four alphabet characters joined by hyphens (the special character
 * of the password policy, #316). It has a digit and both letter cases by construction: 13 characters from the whole
 * alphabet plus one uppercase letter, one lowercase letter and one digit, each put at a random place. No "draw
 * again until it fits" loop: that never ended when the random source repeated itself.
 */
export function generateTempPassword(fill: Fill = cryptoFill): string {
	const chars = [...sampleChars(13, fill)];
	for (const set of [UPPER, LOWER, DIGITS]) {
		const at = ALPHABET.indexOf(sampleFrom(ALPHABET.slice(0, chars.length + 1), 1, fill)); // a place 0..length
		chars.splice(at, 0, sampleFrom(set, 1, fill));
	}
	return chars.join('').match(/.{4}/g)!.join('-');
}
