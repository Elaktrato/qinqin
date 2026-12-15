// The add-on's options page logic (#58): check a server address and a personal access token, and pick the lookup
// workspace. The check is GET /api/workspaces with the token, from the add-on's own origin (so it also proves the
// server's CORS lets the add-on in); GET /api/auth/me is session-only for tokens.

import type { Workspace } from '#lib/api/types.ts';
import { normalizeServer, serverProblem } from './settings';

/** Why a check failed: the address, the network or CORS, the token, a workspace-limited token, anything else. */
export type CheckProblem = 'server' | 'insecure' | 'unreachable' | 'token' | 'tokenWorkspace' | 'other';

export type CheckResult = { ok: true; workspaces: Workspace[] } | { ok: false; problem: CheckProblem };

async function errorCode(response: Response): Promise<string> {
	try {
		const body = (await response.json()) as { error?: unknown };
		return typeof body.error === 'string' ? body.error : '';
	} catch {
		return '';
	}
}

/** checkServer asks the server for the token's workspaces. */
export async function checkServer(fetchFn: typeof fetch, server: string, token: string): Promise<CheckResult> {
	const origin = normalizeServer(server);
	if (origin === null) return { ok: false, problem: serverProblem(server) ?? 'server' };
	if (token.trim() === '') return { ok: false, problem: 'token' };
	let response: Response;
	try {
		response = await fetchFn(`${origin}/api/workspaces`, {
			headers: { accept: 'application/json', authorization: `Bearer ${token.trim()}` },
			credentials: 'omit'
		});
	} catch {
		return { ok: false, problem: 'unreachable' };
	}
	if (response.status === 401) return { ok: false, problem: 'token' };
	if (!response.ok)
		return { ok: false, problem: (await errorCode(response)) === 'token_workspace' ? 'tokenWorkspace' : 'other' };
	try {
		const list = (await response.json()) as unknown;
		return Array.isArray(list) ? { ok: true, workspaces: list as Workspace[] } : { ok: false, problem: 'other' };
	} catch {
		return { ok: false, problem: 'other' };
	}
}

/** pickWorkspace: the chosen workspace while the list has it, else the first one; null for an empty list. */
export function pickWorkspace(list: readonly Pick<Workspace, 'id'>[], chosen: number | null): number | null {
	return list.find((w) => w.id === chosen)?.id ?? list[0]?.id ?? null;
}
