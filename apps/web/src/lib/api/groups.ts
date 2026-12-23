// User groups (#313, docs/contracts/groups/): the caller's groups, the group
// admins' routes and the server administrator's.
import { api } from './client';
import type { Reauth } from '#lib/admin/reauth.ts';
import type { InviteDto } from './adminSettings';

export type GroupRole = 'member' | 'groupAdmin';
export type GroupStatus = 'active' | 'pending';

/** A group as its members (and a person asked to join) see it: never the member list. */
export interface GroupView {
	id: number;
	name: string;
	description: string;
	locked: boolean;
	memberCount: number;
	admins: { id: number; name: string }[];
	role: GroupRole;
	status: GroupStatus;
	joinedAt: string | null;
}

export interface GroupMember {
	id: number;
	username: string;
	role: GroupRole;
	status: GroupStatus;
	joinedAt: string | null;
}

/** A group as the server administrator sees it. */
export interface AdminGroup {
	id: number;
	name: string;
	description: string;
	locked: boolean;
	allowNewAccounts: boolean;
	memberCount: number;
	adminCount: number;
	pendingCount: number;
	createdAt: string;
	updatedAt: string;
}

export interface UserGroup {
	id: number;
	name: string;
	role: GroupRole;
	status: GroupStatus;
	joinedAt: string | null;
}

export interface GroupInviteCreated {
	invite: InviteDto;
	token: string;
	joinPath: string;
	registerPath: string | null;
	newAccounts: boolean;
}

/** GET /api/groups: the person's groups, including ones they are asked to join. */
export async function myGroups(): Promise<GroupView[]> {
	const out = await api<{ groups: GroupView[] }, 'GET /api/groups'>('/api/groups');
	return Array.isArray(out?.groups) ? out.groups : [];
}

/** POST /api/groups/join/check: the group an invite leads to, without joining; throws when the invite is not valid. */
export function checkJoin(invite: string): Promise<{ group: { id: number; name: string; description: string } }> {
	return api<{ group: { id: number; name: string; description: string } }, 'POST /api/groups/join/check'>(
		'/api/groups/join/check',
		{ method: 'POST', body: { invite } }
	);
}

/** POST /api/groups/join: joins the group with an invite; `joined` is false when the person was already a member. */
export function joinGroup(invite: string): Promise<{ group: GroupView; joined: boolean }> {
	return api<{ group: GroupView; joined: boolean }, 'POST /api/groups/join'>('/api/groups/join', {
		method: 'POST',
		body: { invite }
	});
}

/** GET /api/groups/{id}: one of the person's groups. */
export function getGroup(id: number): Promise<{ group: GroupView }> {
	return api<{ group: GroupView }, 'GET /api/groups/{id}'>(`/api/groups/${id}`);
}

/** POST /api/groups/{id}/accept: accepts a request to join a group. */
export function acceptGroup(id: number): Promise<{ group: GroupView }> {
	return api<{ group: GroupView }, 'POST /api/groups/{id}/accept'>(`/api/groups/${id}/accept`, { method: 'POST' });
}

/** POST /api/groups/{id}/leave: leaves a group (or declines the request to join). */
export function leaveGroup(id: number): Promise<void> {
	return api<void, 'POST /api/groups/{id}/leave'>(`/api/groups/${id}/leave`, { method: 'POST' });
}

/** PATCH /api/groups/{id}: a group admin changes the description or locks the group. */
export function editGroup(
	id: number,
	patch: { description?: string; locked?: boolean }
): Promise<{ group: GroupView }> {
	return api<{ group: GroupView }, 'PATCH /api/groups/{id}'>(`/api/groups/${id}`, { method: 'PATCH', body: patch });
}

/** GET /api/groups/{id}/members: a group's members. */
export async function groupMembers(id: number): Promise<GroupMember[]> {
	const out = await api<{ members: GroupMember[] }, 'GET /api/groups/{id}/members'>(`/api/groups/${id}/members`);
	return Array.isArray(out?.members) ? out.members : [];
}

/** POST /api/groups/{id}/members: a group admin asks a person, by username, to join the group. */
export function askToJoin(id: number, username: string): Promise<{ member: GroupMember }> {
	return api<{ member: GroupMember }, 'POST /api/groups/{id}/members'>(`/api/groups/${id}/members`, {
		method: 'POST',
		body: { username }
	});
}

/** DELETE /api/groups/{id}/members/{userId}: removes a member from a group. */
export function removeGroupMember(id: number, userId: number): Promise<void> {
	return api<void, 'DELETE /api/groups/{id}/members/{userId}'>(`/api/groups/${id}/members/${userId}`, {
		method: 'DELETE'
	});
}

/** GET /api/groups/{id}/invites: a group's invite links. */
export async function groupInvites(id: number): Promise<InviteDto[]> {
	const out = await api<{ invites: InviteDto[] }, 'GET /api/groups/{id}/invites'>(`/api/groups/${id}/invites`);
	return Array.isArray(out?.invites) ? out.invites : [];
}

/** POST /api/groups/{id}/invites: creates an invite link for a group. */
export function createGroupInvite(
	id: number,
	body: { maxUses: number; expiresInDays: number; note: string }
): Promise<GroupInviteCreated> {
	return api<GroupInviteCreated, 'POST /api/groups/{id}/invites'>(`/api/groups/${id}/invites`, {
		method: 'POST',
		body
	});
}

/** DELETE /api/groups/{id}/invites/{inviteId}: revokes a group invite link. */
export function revokeGroupInvite(id: number, inviteId: number): Promise<void> {
	return api<void, 'DELETE /api/groups/{id}/invites/{inviteId}'>(`/api/groups/${id}/invites/${inviteId}`, {
		method: 'DELETE'
	});
}

// ---- server administrator ----

/** GET /api/admin/groups: every group on the server. */
export async function adminGroups(): Promise<AdminGroup[]> {
	const out = await api<{ groups: AdminGroup[] }, 'GET /api/admin/groups'>('/api/admin/groups');
	return Array.isArray(out?.groups) ? out.groups : [];
}

/** POST /api/admin/groups: creates a group. */
export function adminCreateGroup(name: string, description: string): Promise<{ group: AdminGroup }> {
	return api<{ group: AdminGroup }, 'POST /api/admin/groups'>('/api/admin/groups', {
		method: 'POST',
		body: { name, description }
	});
}

/** GET /api/admin/groups/{id}: a group with its members. */
export function adminGetGroup(id: number): Promise<{ group: AdminGroup; members: GroupMember[] }> {
	return api<{ group: AdminGroup; members: GroupMember[] }, 'GET /api/admin/groups/{id}'>(`/api/admin/groups/${id}`);
}

export interface AdminGroupPatch {
	name?: string;
	description?: string;
	locked?: boolean;
	allowNewAccounts?: boolean;
}

/** PATCH /api/admin/groups/{id}: changes a group; some changes need re-authentication. */
export function adminPatchGroup(id: number, patch: AdminGroupPatch & Partial<Reauth>): Promise<{ group: AdminGroup }> {
	return api<{ group: AdminGroup }, 'PATCH /api/admin/groups/{id}'>(`/api/admin/groups/${id}`, {
		method: 'PATCH',
		body: patch
	});
}

/**
 * DELETE /api/admin/groups/{id}: deletes a group; `confirm` is the typed confirmation, and the administrator
 * re-authenticates.
 */
export function adminDeleteGroup(id: number, confirm: string, reauth: Reauth): Promise<void> {
	return api<void, 'DELETE /api/admin/groups/{id}'>(`/api/admin/groups/${id}`, {
		method: 'DELETE',
		body: { confirm, ...reauth }
	});
}

/** PUT /api/admin/groups/{id}/members/{userId}: adds a person to a group or changes their role. */
export function adminSetMember(
	id: number,
	userId: number,
	role: GroupRole,
	reauth?: Reauth
): Promise<{ member: GroupMember }> {
	return api<{ member: GroupMember }, 'PUT /api/admin/groups/{id}/members/{userId}'>(
		`/api/admin/groups/${id}/members/${userId}`,
		{ method: 'PUT', body: { role, ...reauth } }
	);
}

/** Takes someone out of a group; re-authenticated (#367, contract 146). */
export function adminRemoveMember(id: number, userId: number, reauth: Reauth): Promise<void> {
	return api<void, 'DELETE /api/admin/groups/{id}/members/{userId}'>(`/api/admin/groups/${id}/members/${userId}`, {
		method: 'DELETE',
		body: { ...reauth }
	});
}

/** GET /api/admin/users/{id}/groups: the groups an account belongs to. */
export async function adminUserGroups(userId: number): Promise<UserGroup[]> {
	const out = await api<{ groups: UserGroup[] }, 'GET /api/admin/users/{id}/groups'>(
		`/api/admin/users/${userId}/groups`
	);
	return Array.isArray(out?.groups) ? out.groups : [];
}
