// The person's order of their workspaces (#398; docs/contracts/settings/workspace-order.json): the user-global
// keyed row `workspace-order` `{version: 1, order: [workspaceId…]}`, synced like every keyed row (push, pull, last
// write wins). The switcher sheet, the desktop menu, the side menu and Settings → Workspaces show the workspaces in
// it: the stored ids that still exist, in order, then every other workspace in the server's order (a new one goes
// last). Moving one rewrites the whole order of the workspaces shown, so deleted ids fall out on the next move.
// Pure, apart from the two store calls at the end; Workspaces (workspaces.svelte.ts) holds the order in a session.

import { keyedData } from '#lib/sync/keyed.ts';
import type { Api } from '#lib/context/deps.ts';

export const WORKSPACE_ORDER_KEY = 'workspace-order';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function validVersion(value: unknown): value is number {
	return typeof value === 'number' && Number.isInteger(value) && value >= 1;
}

/** The ids that count: positive safe integers, each once (the first wins). */
function cleanIds(list: readonly unknown[]): number[] {
	return [
		...new Set(list.filter((id): id is number => typeof id === 'number' && Number.isSafeInteger(id) && id > 0))
	];
}

/** parseWorkspaceOrder reads a stored row: the order, or [] (no row, a malformed row, no list). */
export function parseWorkspaceOrder(value: unknown): number[] {
	if (!isRecord(value) || !validVersion(value.version) || !Array.isArray(value.order)) return [];
	return cleanIds(value.order);
}

/** withWorkspaceOrder is the row to write: the stored object with `order` replaced, other keys and a newer version kept. */
export function withWorkspaceOrder(stored: unknown, order: readonly number[]): Record<string, unknown> {
	const base = isRecord(stored) ? stored : {};
	return { ...base, version: validVersion(base.version) ? base.version : 1, order: cleanIds(order) };
}

/** applyWorkspaceOrder: the workspaces in the person's order (the same objects; a new one last). */
export function applyWorkspaceOrder<T extends { id: number }>(workspaces: readonly T[], order: readonly number[]): T[] {
	const byId = new Map(workspaces.map((w) => [w.id, w]));
	const first = cleanIds(order).flatMap((id) => byId.get(id) ?? []);
	return [...first, ...workspaces.filter((w) => !first.includes(w))];
}

/** moveWorkspaceTo: the new order with `id` at `index` (clamped) among the workspaces shown; unknown ids change nothing. */
export function moveWorkspaceTo(
	workspaces: readonly { id: number }[],
	order: readonly number[],
	id: number,
	index: number
): number[] {
	const ids = applyWorkspaceOrder(workspaces, order).map((w) => w.id);
	const from = ids.indexOf(id);
	if (from < 0) return applyWorkspaceOrder(workspaces, order).map((w) => w.id);
	ids.splice(from, 1);
	ids.splice(Math.max(0, Math.min(ids.length, index)), 0, id);
	return ids;
}

/** moveWorkspace: the new order with `id` one place up (-1) or down (1); a no-op at the ends. */
export function moveWorkspace(
	workspaces: readonly { id: number }[],
	order: readonly number[],
	id: number,
	direction: -1 | 1
): number[] {
	const from = applyWorkspaceOrder(workspaces, order).findIndex((w) => w.id === id);
	return moveWorkspaceTo(workspaces, order, id, from < 0 ? from : from + direction);
}

/** loadWorkspaceOrder reads the row (find: no 404 for a never-saved row). Errors reject. */
export async function loadWorkspaceOrder(api: Api): Promise<number[]> {
	return parseWorkspaceOrder(await keyedData(null, api).find(WORKSPACE_ORDER_KEY));
}

/** saveWorkspaceOrder re-reads the row, writes the order (other keys kept) and returns what now reads. */
export async function saveWorkspaceOrder(api: Api, order: readonly number[]): Promise<number[]> {
	const data = keyedData(null, api);
	const next = withWorkspaceOrder(await data.find(WORKSPACE_ORDER_KEY), order);
	await data.put(WORKSPACE_ORDER_KEY, next);
	return parseWorkspaceOrder(next);
}
