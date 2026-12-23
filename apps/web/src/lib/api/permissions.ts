// Permissions per group (#319, docs/contracts/group-permissions/): the caller's decisions, the server defaults and a
// group's values (server administrator), and a group admin's narrowing. The server enforces every key; the web only
// hides what is not granted.
import { api } from './client';

/** A shipped permission key (keys.json, in display order: lib/groups/permissionKeys.ts). */
export type PermissionKey =
	| 'uploadTexts'
	| 'aiOwnKey'
	| 'aiServerKey'
	| 'changeLanguage'
	| 'changeTheme'
	| 'importDictionaries'
	| 'social'
	| 'directContact'
	| 'shareJournal'
	| 'shareTexts'
	| 'shareNotes'
	| 'publishDecks'
	| 'shareActivity';
export type PermissionValue = 'inherit' | 'allow' | 'deny';
export type PermissionReason = 'default' | 'group' | 'denied' | 'serverAdmin';

export interface PermissionDecision {
	allowed: boolean;
	reason: PermissionReason;
}

export interface AdminPermissions {
	keys: PermissionKey[];
	defaults: Partial<Record<PermissionKey, boolean>>;
}

/** One key of a group as the server administrator and the group admins see it. */
export interface GroupPermission {
	value: PermissionValue;
	narrowed: boolean;
	default: boolean;
	given: boolean;
	effective: boolean;
}

export interface GroupPermissions {
	keys: PermissionKey[];
	permissions: Partial<Record<PermissionKey, GroupPermission>>;
}

/** GET /api/account/permissions: the person's feature permissions; empty when the answer has none. */
export async function myPermissions(): Promise<Partial<Record<PermissionKey, PermissionDecision>>> {
	const out = await api<
		{ permissions: Partial<Record<PermissionKey, PermissionDecision>> },
		'GET /api/account/permissions'
	>('/api/account/permissions');
	return out?.permissions && typeof out.permissions === 'object' ? out.permissions : {};
}

/** GET /api/admin/permissions: the server's permission defaults. */
export function adminPermissions(): Promise<AdminPermissions> {
	return api<AdminPermissions, 'GET /api/admin/permissions'>('/api/admin/permissions');
}

/** PUT /api/admin/permissions: changes the server's permission defaults. */
export function setPermissionDefaults(defaults: Partial<Record<PermissionKey, boolean>>): Promise<AdminPermissions> {
	return api<AdminPermissions, 'PUT /api/admin/permissions'>('/api/admin/permissions', {
		method: 'PUT',
		body: { defaults }
	});
}

/** GET /api/admin/groups/{id}/permissions: a group's permissions, administrator's route. */
export function adminGroupPermissions(groupId: number): Promise<GroupPermissions> {
	return api<GroupPermissions, 'GET /api/admin/groups/{id}/permissions'>(`/api/admin/groups/${groupId}/permissions`);
}

/** The server administrator sets values and may lift a group admin's narrowing (false only). */
export function setAdminGroupPermissions(
	groupId: number,
	change: {
		values?: Partial<Record<PermissionKey, PermissionValue>>;
		narrowed?: Partial<Record<PermissionKey, false>>;
	}
): Promise<GroupPermissions> {
	return api<GroupPermissions, 'PUT /api/admin/groups/{id}/permissions'>(`/api/admin/groups/${groupId}/permissions`, {
		method: 'PUT',
		body: change
	});
}

/** GET /api/groups/{id}/permissions: a group's permissions, group admin's route. */
export function groupPermissions(groupId: number): Promise<GroupPermissions> {
	return api<GroupPermissions, 'GET /api/groups/{id}/permissions'>(`/api/groups/${groupId}/permissions`);
}

/** A group admin narrows (or lifts their narrowing); they never widen. */
export function narrowGroupPermissions(
	groupId: number,
	narrowed: Partial<Record<PermissionKey, boolean>>
): Promise<GroupPermissions> {
	return api<GroupPermissions, 'PUT /api/groups/{id}/permissions'>(`/api/groups/${groupId}/permissions`, {
		method: 'PUT',
		body: { narrowed }
	});
}
