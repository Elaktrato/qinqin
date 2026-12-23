// The add-on's toolbar panel (#372): what it shows for the stored settings and the server's answer to the token
// check (options.ts checkServer), the trigger hint, and where Search and Help lead. Pure; popupModel.svelte.ts holds
// the state and AddonPopup.svelte draws it.

import type { Workspace } from '#lib/api/types.ts';
import { pickWorkspace, type CheckResult } from './options';
import { readSettings, type AddonSettings, type TriggerKey } from './settings';

/** The wiki page about the add-on (the panel's Help). */
export const HELP_URL = 'https://github.com/Elaktrato/qinqin/wiki/Browser-Add-on';

/** Why the panel says the add-on is not set up: nothing (or no workspace) yet, a refused or a workspace-limited token. */
export type NotSetUpReason = 'missing' | 'token' | 'tokenWorkspace';

export type PopupView =
	| { kind: 'notSetUp'; reason: NotSetUpReason }
	| { kind: 'checking' }
	| { kind: 'ready'; workspaces: Workspace[]; workspaceId: number | null; problem: 'unreachable' | 'other' | null };

/**
 * popupView: the panel for the stored settings and the token check (null while it runs). An unreachable server keeps
 * the switch (it is the add-on's own) but lists no workspaces.
 */
export function popupView(settings: AddonSettings, check: CheckResult | null): PopupView {
	if (settings.server === '' || settings.token === '') return { kind: 'notSetUp', reason: 'missing' };
	if (check === null) return { kind: 'checking' };
	if (!check.ok) {
		switch (check.problem) {
			case 'token':
			case 'server':
			case 'insecure':
				return { kind: 'notSetUp', reason: 'token' };
			case 'tokenWorkspace':
				return { kind: 'notSetUp', reason: 'tokenWorkspace' };
			case 'unreachable':
			case 'other':
				return { kind: 'ready', workspaces: [], workspaceId: settings.workspaceId, problem: check.problem };
		}
	}
	if (check.workspaces.length === 0) return { kind: 'notSetUp', reason: 'missing' };
	return {
		kind: 'ready',
		workspaces: check.workspaces,
		workspaceId: pickWorkspace(check.workspaces, settings.workspaceId),
		problem: null
	};
}

/** The line under the switch: hold the trigger key, plain hover, or lookups are off. */
export type Hint = { kind: 'hold'; trigger: Exclude<TriggerKey, 'none'> } | { kind: 'plain' } | { kind: 'off' };

/** What the toolbar panel's hint says: off, hover to look up, or hold the trigger key. */
export function hintOf(trigger: TriggerKey, enabled: boolean): Hint {
	if (!enabled) return { kind: 'off' };
	return trigger === 'none' ? { kind: 'plain' } : { kind: 'hold', trigger };
}

/** searchUrl: the learner's server's search for a word; null for a blank word or no server. */
export function searchUrl(server: string, query: string): string | null {
	const q = query.trim();
	if (q === '' || server === '') return null;
	return `${server}/search?q=${encodeURIComponent(q)}`;
}

/** serverHost: the stored server's host for the panel's head line ("qinqin.example.org"); '' without a server. */
export function serverHost(server: string): string {
	if (server === '') return '';
	try {
		return new URL(server).host;
	} catch {
		return '';
	}
}

/** withWorkspace: the stored settings with another workspace, everything else kept as it is read. */
export function withWorkspace(raw: unknown, workspaceId: number): AddonSettings {
	return { ...readSettings(raw), workspaceId };
}
