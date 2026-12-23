// What a role may do in a group, when the server administrator re-authenticates, and the small text rules of the
// group screens (#313). The server decides everything; these rules only choose which controls to show. Pinned by
// docs/contracts/groups/roles.json and reauth.json (rules.test.ts reads both).
import type { AdminGroup, AdminGroupPatch, GroupRole, GroupStatus } from '#lib/api/groups.ts';
import { t } from '#lib/i18n/index.ts';
import { formatList } from '#lib/i18n/format.ts';

/** A caller's place in a group as the group screens know it. */
export type Standing = 'groupAdmin' | 'member' | 'pending';

/** The actions of roles.json a member's screen offers. */
export type GroupAction =
	| 'view'
	| 'accept'
	| 'leave'
	| 'members'
	| 'addMember'
	| 'removeMember'
	| 'removeGroupAdmin'
	| 'edit'
	| 'invites'
	| 'createInvite'
	| 'revokeInvite';

const ALLOWED: Readonly<Record<GroupAction, readonly Standing[]>> = {
	view: ['groupAdmin', 'member', 'pending'],
	accept: ['groupAdmin', 'member', 'pending'],
	leave: ['groupAdmin', 'member', 'pending'],
	members: ['groupAdmin'],
	addMember: ['groupAdmin'],
	removeMember: ['groupAdmin'],
	removeGroupAdmin: [],
	edit: ['groupAdmin'],
	invites: ['groupAdmin'],
	createInvite: ['groupAdmin'],
	revokeInvite: ['groupAdmin']
};

/** A member's standing in a group: pending, group admin or member. */
export function standingOf(role: GroupRole, status: GroupStatus): Standing {
	if (status === 'pending') return 'pending';
	return role === 'groupAdmin' ? 'groupAdmin' : 'member';
}

/** groupCan: whether the server lets this standing do the action (roles.json answers 2xx). */
export function groupCan(standing: Standing, action: GroupAction): boolean {
	return ALLOWED[action].includes(standing);
}

/** A member of a locked group cannot leave; anyone else may try (the last group admin learns why from the server). */
export function leaveOffered(standing: Standing, locked: boolean): boolean {
	return groupCan(standing, 'leave') && !(standing === 'member' && locked);
}

/** Whether a group admin may remove this member from their group: plain members and requests, never a group admin or themselves. */
export function removable(
	member: { id: number; role: GroupRole; status: GroupStatus },
	selfId: number | undefined
): boolean {
	if (member.id === selfId) return false;
	return member.status === 'pending' || member.role !== 'groupAdmin';
}

/** PATCH /api/admin/groups/{id}: allowing new accounts re-authenticates (reauth.json groupPatch). */
export function groupPatchNeedsReauth(cur: Pick<AdminGroup, 'allowNewAccounts'>, patch: AdminGroupPatch): boolean {
	return patch.allowNewAccounts === true && !cur.allowNewAccounts;
}

/** PUT /api/admin/groups/{id}/members/{userId}: making a group admin re-authenticates (reauth.json memberRole). */
export function memberRoleNeedsReauth(role: GroupRole): boolean {
	return role === 'groupAdmin';
}

/**
 * joinToken: the invite token in what a person pastes or opens: a full link (`…/groups#join=<token>` or
 * `…/register#invite=<token>`), a fragment (`#join=<token>`) or the bare code. '' when there is none.
 */
export function joinToken(text: string): string {
	const s = text.trim();
	if (s === '') return '';
	const m = /[#&](?:join|invite)=([A-Za-z0-9_-]+)/.exec(s);
	if (m) return m[1];
	return /^[A-Za-z0-9_-]{16,}$/.test(s) ? s : '';
}

/** The group admins' usernames as one list in the interface language ("ann and tom", 「ann、tom」). */
export function adminNames(admins: readonly { name: string }[]): string {
	return formatList(admins.map((a) => a.name));
}

/** The label of a group role. */
export function roleLabel(role: GroupRole): string {
	return role === 'groupAdmin' ? t('groups.role.groupAdmin') : t('groups.role.member');
}

/** The label of a group membership status. */
export function statusLabel(status: GroupStatus): string {
	return status === 'pending' ? t('groups.status.pending') : t('groups.status.active');
}

/** The expiry choices of a group invite: it must expire (1-90 days). */
export const GROUP_INVITE_DAYS = [1, 7, 30, 90] as const;
