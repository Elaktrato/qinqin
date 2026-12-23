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

/** GET the default profile of the server, of a group (admin route) or of a group (manager route), by scope. */
export function getDefaults(scope: DefaultsScope): Promise<DefaultsAnswer> {
	switch (scope.kind) {
		case 'server':
			return api<DefaultsAnswer, 'GET /api/admin/defaults'>('/api/admin/defaults');
		case 'adminGroup':
			return api<DefaultsAnswer, 'GET /api/admin/groups/{id}/defaults'>(
				`/api/admin/groups/${scope.groupId}/defaults`
			);
		case 'group':
			return api<DefaultsAnswer, 'GET /api/groups/{id}/defaults'>(`/api/groups/${scope.groupId}/defaults`);
	}
}

/** PUT the default profile for the scope; returns it as stored. */
export function putDefaults(scope: DefaultsScope, profile: Profile): Promise<DefaultsAnswer> {
	switch (scope.kind) {
		case 'server':
			return api<DefaultsAnswer, 'PUT /api/admin/defaults'>('/api/admin/defaults', {
				method: 'PUT',
				body: { profile }
			});
		case 'adminGroup':
			return api<DefaultsAnswer, 'PUT /api/admin/groups/{id}/defaults'>(
				`/api/admin/groups/${scope.groupId}/defaults`,
				{ method: 'PUT', body: { profile } }
			);
		case 'group':
			return api<DefaultsAnswer, 'PUT /api/groups/{id}/defaults'>(`/api/groups/${scope.groupId}/defaults`, {
				method: 'PUT',
				body: { profile }
			});
	}
}

/**
 * POST .../defaults/apply: applies the chosen fields to existing members, or with `preview` counts who would change.
 */
export function applyDefaults(scope: DefaultsScope, fields: readonly Field[], preview: boolean): Promise<ApplyAnswer> {
	switch (scope.kind) {
		case 'server':
			return api<ApplyAnswer, 'POST /api/admin/defaults/apply'>('/api/admin/defaults/apply', {
				method: 'POST',
				body: { fields, preview }
			});
		case 'adminGroup':
			return api<ApplyAnswer, 'POST /api/admin/groups/{id}/defaults/apply'>(
				`/api/admin/groups/${scope.groupId}/defaults/apply`,
				{ method: 'POST', body: { fields, preview } }
			);
		case 'group':
			return api<ApplyAnswer, 'POST /api/groups/{id}/defaults/apply'>(
				`/api/groups/${scope.groupId}/defaults/apply`,
				{ method: 'POST', body: { fields, preview } }
			);
	}
}

/** GET /api/account/default-decks: the default decks not yet set up for the person. */
export async function pendingDefaultDecks(): Promise<PendingDeck[]> {
	const out = await api<{ decks: PendingDeck[] }, 'GET /api/account/default-decks'>('/api/account/default-decks');
	return Array.isArray(out?.decks) ? out.decks : [];
}

/** POST /api/account/default-decks/done: records that a default deck was handled in a workspace. */
export async function defaultDeckDone(workspaceId: number, key: string): Promise<void> {
	await api<void, 'POST /api/account/default-decks/done'>('/api/account/default-decks/done', {
		method: 'POST',
		body: { workspaceId, key }
	});
}
