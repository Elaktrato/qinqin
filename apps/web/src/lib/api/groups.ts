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

const g = (id: number) => `/api/groups/${id}`;

export async function myGroups(): Promise<GroupView[]> {
	const out = await api<{ groups: GroupView[] }, 'GET /api/groups'>('/api/groups');
	return Array.isArray(out?.groups) ? out.groups : [];
}

export function checkJoin(invite: string): Promise<{ group: { id: number; name: string; description: string } }> {
	return api<{ group: { id: number; name: string; description: string } }, 'POST /api/groups/join/check'>(
		'/api/groups/join/check',
		{ method: 'POST', body: { invite } }
	);
}

export function joinGroup(invite: string): Promise<{ group: GroupView; joined: boolean }> {
	return api<{ group: GroupView; joined: boolean }, 'POST /api/groups/join'>('/api/groups/join', {
		method: 'POST',
		body: { invite }
	});
}

export function getGroup(id: number): Promise<{ group: GroupView }> {
	return api(g(id));
}

export function acceptGroup(id: number): Promise<{ group: GroupView }> {
	return api(`${g(id)}/accept`, { method: 'POST' });
}

export function leaveGroup(id: number): Promise<void> {
	return api(`${g(id)}/leave`, { method: 'POST' });
}

export function editGroup(
	id: number,
	patch: { description?: string; locked?: boolean }
): Promise<{ group: GroupView }> {
	return api(g(id), { method: 'PATCH', body: patch });
}

export async function groupMembers(id: number): Promise<GroupMember[]> {
	const out = await api<{ members: GroupMember[] }>(`${g(id)}/members`);
	return Array.isArray(out?.members) ? out.members : [];
}

export function askToJoin(id: number, username: string): Promise<{ member: GroupMember }> {
	return api(`${g(id)}/members`, { method: 'POST', body: { username } });
}

export function removeGroupMember(id: number, userId: number): Promise<void> {
	return api(`${g(id)}/members/${userId}`, { method: 'DELETE' });
}

export async function groupInvites(id: number): Promise<InviteDto[]> {
	const out = await api<{ invites: InviteDto[] }>(`${g(id)}/invites`);
	return Array.isArray(out?.invites) ? out.invites : [];
}

export function createGroupInvite(
	id: number,
	body: { maxUses: number; expiresInDays: number; note: string }
): Promise<GroupInviteCreated> {
	return api(`${g(id)}/invites`, { method: 'POST', body });
}

export function revokeGroupInvite(id: number, inviteId: number): Promise<void> {
	return api(`${g(id)}/invites/${inviteId}`, { method: 'DELETE' });
}

// ---- server administrator ----

const a = (id: number) => `/api/admin/groups/${id}`;

export async function adminGroups(): Promise<AdminGroup[]> {
	const out = await api<{ groups: AdminGroup[] }, 'GET /api/admin/groups'>('/api/admin/groups');
	return Array.isArray(out?.groups) ? out.groups : [];
}

export function adminCreateGroup(name: string, description: string): Promise<{ group: AdminGroup }> {
	return api<{ group: AdminGroup }, 'POST /api/admin/groups'>('/api/admin/groups', {
		method: 'POST',
		body: { name, description }
	});
}

export function adminGetGroup(id: number): Promise<{ group: AdminGroup; members: GroupMember[] }> {
	return api(a(id));
}

export interface AdminGroupPatch {
	name?: string;
	description?: string;
	locked?: boolean;
	allowNewAccounts?: boolean;
}

export function adminPatchGroup(id: number, patch: AdminGroupPatch & Partial<Reauth>): Promise<{ group: AdminGroup }> {
	return api(a(id), { method: 'PATCH', body: patch });
}

export function adminDeleteGroup(id: number, confirm: string, reauth: Reauth): Promise<void> {
	return api(a(id), { method: 'DELETE', body: { confirm, ...reauth } });
}

export function adminSetMember(
	id: number,
	userId: number,
	role: GroupRole,
	reauth?: Reauth
): Promise<{ member: GroupMember }> {
	return api(`${a(id)}/members/${userId}`, { method: 'PUT', body: { role, ...reauth } });
}

/** Takes someone out of a group; re-authenticated (#367, contract 146). */
export function adminRemoveMember(id: number, userId: number, reauth: Reauth): Promise<void> {
	return api(`${a(id)}/members/${userId}`, { method: 'DELETE', body: { ...reauth } });
}

export async function adminUserGroups(userId: number): Promise<UserGroup[]> {
	const out = await api<{ groups: UserGroup[] }, 'GET /api/admin/users/{id}/groups'>(
		`/api/admin/users/${userId}/groups`
	);
	return Array.isArray(out?.groups) ? out.groups : [];
}
