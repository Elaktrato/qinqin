// Defaults for new users and groups (#314, docs/contracts/defaults/): the server profile (server administrator), a
// group's profile (server administrator, or the group's group admins), applying one to existing members, and the
// caller's deck grants.
import { api } from './client';
import type { Field, Profile } from '#lib/groups/defaults/profile.ts';
import type { PendingDeck } from '#lib/groups/defaults/runner.ts';

export interface DefaultsAnswer {
	profile: Profile;
	fields: Field[];
	settingsKeys: string[];
}

export interface ApplyAnswer {
	/** The members the apply changes (or, previewing, would change). */
	users: number;
	applied: boolean;
}

/** Where a profile lives: the server's, a group's as the server administrator sees it, or a group admin's group. */
export type DefaultsScope =
	{ kind: 'server' } | { kind: 'adminGroup'; groupId: number } | { kind: 'group'; groupId: number };

export function defaultsPath(scope: DefaultsScope): string {
	switch (scope.kind) {
		case 'server':
			return '/api/admin/defaults';
		case 'adminGroup':
			return `/api/admin/groups/${scope.groupId}/defaults`;
		case 'group':
			return `/api/groups/${scope.groupId}/defaults`;
	}
}

export function getDefaults(scope: DefaultsScope): Promise<DefaultsAnswer> {
	return api(defaultsPath(scope));
}

export function putDefaults(scope: DefaultsScope, profile: Profile): Promise<DefaultsAnswer> {
	return api(defaultsPath(scope), { method: 'PUT', body: { profile } });
}

export function applyDefaults(scope: DefaultsScope, fields: readonly Field[], preview: boolean): Promise<ApplyAnswer> {
	return api(`${defaultsPath(scope)}/apply`, { method: 'POST', body: { fields, preview } });
}

export async function pendingDefaultDecks(): Promise<PendingDeck[]> {
	const out = await api<{ decks?: unknown }, 'GET /api/account/default-decks'>('/api/account/default-decks');
	return Array.isArray(out?.decks) ? (out.decks as PendingDeck[]) : [];
}

export async function defaultDeckDone(workspaceId: number, key: string): Promise<void> {
	await api<void, 'POST /api/account/default-decks/done'>('/api/account/default-decks/done', {
		method: 'POST',
		body: { workspaceId, key }
	});
}
