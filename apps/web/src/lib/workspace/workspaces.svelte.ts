// The user's workspaces (record 0009): everything the user may switch between
// plus the one in use, a runes class owned by the session. The static SPA has
// no server session, so the chosen workspace is remembered across reloads in
// localStorage (WORKSPACE_KEY); only an explicit sign-out forgets it (workspace
// ids are global: the next user must not inherit it).

import { ApiError } from '#lib/api/client.ts';
import type { Workspace } from '#lib/api/types.ts';
import type { Api } from '#lib/context/deps.ts';
import type { SavedCopies } from '#lib/pwa/savedCopies.ts';
import { forgetWorkspace } from './workspaceDelete';
import { applyWorkspaceOrder, moveWorkspace, moveWorkspaceTo } from './order';

export const WORKSPACE_KEY = 'qinqin.workspace';

/** The remembered current workspace in `storage` (what the next start selects first), or null. */
export function rememberedWorkspace(storage: Storage | null): number | null {
	try {
		const raw = storage?.getItem(WORKSPACE_KEY) ?? null;
		if (raw === null) return null;
		const id = Number(raw);
		return Number.isInteger(id) ? id : null;
	} catch {
		return null;
	}
}

export interface WorkspacesState {
	list: Workspace[];
	current: Workspace | null;
}

export interface WorkspacesDeps {
	api: Api;
	local(): Storage | null;
	session(): Storage | null;
	/** Removes the queued reviews of a deleted workspace from the outbox (IndexedDB). */
	dropReviews?(workspaceId: number): void;
	/** False once the session ended: a late answer then changes nothing outside this object. */
	alive(): boolean;
	/**
	 * The person's workspace order (#398, lib/workspace/order.ts: the keyed row `workspace-order`). Absent: the
	 * server's order, nothing read or written (tests that do not need it).
	 */
	order?: {
		load(): Promise<number[]>;
		save(order: readonly number[]): Promise<number[]>;
		saved?(): Promise<number[]>;
	};
	/**
	 * The worker's saved copies (#485): the first load shows the saved list at once when it holds the workspace this
	 * device selected, and the answer replaces it. Absent: the first load waits for the answer.
	 */
	saved?: Pick<SavedCopies, 'read'> | null;
}

/** The person's workspaces and the one in use, remembered across reloads until sign-out (record 0009). */
export class Workspaces {
	readonly #deps: WorkspacesDeps;
	#state = $state.raw<WorkspacesState>({ list: [], current: null });
	#loaded = $state(false);
	#loading = $state(false);
	#loadError = $state('');
	// The person's order (ids); the list reads in it. A failed read keeps the last one (or the server's order).
	#order = $state.raw<number[]>([]);
	#ordered = $derived(applyWorkspaceOrder(this.#state.list, this.#order));
	// Counts load() calls so only the most recently started one applies.
	#loadSeq = 0;
	// Counts order changes: a read that started before one never overwrites it.
	#orderSeq = 0;
	// Asked before a switch to another workspace (onSwitch): true when the page reloads into it instead.
	#beforeSwitch: ((target: Workspace) => boolean) | null = null;

	constructor(deps: WorkspacesDeps) {
		this.#deps = deps;
	}

	/** The workspaces in the person's order (#398): the stored order, then any other in the server's order. */
	get list(): Workspace[] {
		return this.#ordered;
	}

	/** The stored order (ids, possibly of deleted workspaces); [] for the server's order. */
	get order(): readonly number[] {
		return this.#order;
	}

	get current(): Workspace | null {
		return this.#state.current;
	}

	/** The current workspace's language, or null. */
	get language(): string | null {
		return this.#state.current?.language ?? null;
	}

	/** True once a list arrived, so pages can tell "still loading" from "really none". */
	get loaded(): boolean {
		return this.#loaded;
	}

	/** True while a list load is in flight (the setting of the current workspace is not known yet before the first). */
	get loading(): boolean {
		return this.#loading;
	}

	/** The message of the last failed list load (the shell shows Try again), '' when none. */
	get loadError(): string {
		return this.#loadError;
	}

	set loadError(message: string) {
		this.#loadError = message;
	}

	/** set replaces the list and the selection (`loaded`: whether a list arrived; unchanged when omitted). */
	set(state: WorkspacesState, loaded?: boolean): void {
		this.#state = state;
		if (loaded !== undefined) this.#loaded = loaded;
	}

	/**
	 * load fetches the caller's workspaces. The persisted selection wins when it
	 * still exists, otherwise the first workspace is selected; an empty list
	 * clears the selection. Either way the selection on disk is brought back in
	 * sync. A newer load started since (create() reloading while the shell's
	 * first load was in flight) wins: this answer then changes nothing.
	 */
	async load(): Promise<Workspace[]> {
		const seq = ++this.#loadSeq;
		this.#loading = true;
		if (!this.#loaded) void this.#restore(seq);
		let list: Workspace[];
		try {
			list = await this.#deps.api<Workspace[], 'GET /api/workspaces'>('/api/workspaces');
		} finally {
			if (seq === this.#loadSeq) this.#loading = false;
		}
		if (seq !== this.#loadSeq || !this.#deps.alive()) return list;
		// The person's order (#398) after the list: awaited only when nothing is selected on this device yet (the
		// first of the order is chosen then); otherwise it lands when it arrives and the list follows.
		const persisted = this.#readSelection();
		const order = this.#readOrder();
		if (persisted === null || !list.some((workspace) => workspace.id === persisted)) await order;
		if (seq !== this.#loadSeq || !this.#deps.alive()) return list;
		const current =
			list.find((workspace) => workspace.id === persisted) ?? applyWorkspaceOrder(list, this.#order)[0] ?? null;
		this.#persistSelection(current?.id ?? null);
		this.#state = { list, current };
		this.#loaded = true;
		this.#loadError = '';
		return list;
	}

	/**
	 * create opens a workspace for `language` (the API lowercases and
	 * auto-registers data-only codes) with an optional display name, reloads the
	 * list, and selects it. A blank name is not sent; the API answers 409 when
	 * the (language, name) pair already exists.
	 */
	async create(language: string, name?: string): Promise<Workspace> {
		const trimmed = name?.trim() ?? '';
		const created = await this.#deps.api<Workspace, 'POST /api/workspaces'>('/api/workspaces', {
			method: 'POST',
			body: trimmed ? { language, name: trimmed } : { language }
		});
		await this.load();
		this.select(created.id);
		return created;
	}

	/** rename sets a workspace's display name ('' clears it) and holds the server's copy. */
	async rename(id: number, name: string): Promise<Workspace> {
		return this.#replace(
			await this.#deps.api<Workspace, 'PUT /api/workspaces/{id}'>(`/api/workspaces/${id}`, {
				method: 'PUT',
				body: { name: name.trim() }
			})
		);
	}

	/** setSettings merges a settings patch into a workspace (PUT merges server-side) and holds the server's copy. */
	async setSettings(id: number, patch: Record<string, unknown>): Promise<Workspace> {
		return this.#replace(
			await this.#deps.api<Workspace, 'PUT /api/workspaces/{id}'>(`/api/workspaces/${id}`, {
				method: 'PUT',
				body: { settings: patch }
			})
		);
	}

	/** reloadOrder re-reads the person's order (the app came back to the front: another device may have changed it). */
	async reloadOrder(): Promise<void> {
		await this.#readOrder();
	}

	/**
	 * move moves a workspace one place up (-1) or down (1) in the person's order and saves the whole order. The
	 * list follows at once; a failed save puts the order back and rejects (the caller says so).
	 */
	move(id: number, direction: -1 | 1): Promise<void> {
		return this.setOrder(moveWorkspace(this.#state.list, this.#order, id, direction));
	}

	/** moveTo puts a workspace at `index` (0-based, clamped): the drag of Settings → Workspaces (#366). */
	moveTo(id: number, index: number): Promise<void> {
		return this.setOrder(moveWorkspaceTo(this.#state.list, this.#order, id, index));
	}

	/** setOrder shows `order` at once and saves it; a failed save puts the previous order back and rejects. */
	async setOrder(order: readonly number[]): Promise<void> {
		const before = this.#order;
		const seq = ++this.#orderSeq;
		this.#order = [...order];
		if (this.#deps.order === undefined) return;
		try {
			const saved = await this.#deps.order.save(order);
			if (seq === this.#orderSeq && this.#deps.alive()) this.#order = saved;
		} catch (err) {
			if (seq === this.#orderSeq && this.#deps.alive()) this.#order = before;
			throw err;
		}
	}

	/**
	 * #restore shows the saved list of a first load while its answer is on its way (#485): only with the selection
	 * this device remembers in it (the first of a list is chosen with the person's order, which the answer brings),
	 * and never over an answer that came first.
	 */
	async #restore(seq: number): Promise<void> {
		const saved = this.#deps.saved;
		const persisted = this.#readSelection();
		if (saved == null || persisted === null) return;
		const orderSeq = this.#orderSeq;
		const [list, order] = await Promise.all([
			saved.read<unknown>('/api/workspaces'),
			this.#deps.order?.saved?.().catch(() => undefined)
		]);
		if (seq !== this.#loadSeq || this.#loaded || !this.#deps.alive() || !Array.isArray(list)) return;
		const workspaces = list.filter(
			(w): w is Workspace => typeof w === 'object' && w !== null && Number.isInteger((w as Workspace).id)
		);
		const current = workspaces.find((workspace) => workspace.id === persisted) ?? null;
		if (current === null) return;
		if (order !== undefined && orderSeq === this.#orderSeq) this.#order = order;
		this.#state = { list: workspaces, current };
		this.#loaded = true;
	}

	async #readOrder(): Promise<void> {
		const store = this.#deps.order;
		if (store === undefined) return;
		const seq = this.#orderSeq;
		try {
			const order = await store.load();
			if (seq === this.#orderSeq && this.#deps.alive()) this.#order = order;
		} catch {
			// Offline or a failed read: the last order (or the server's) stays.
		}
	}

	/**
	 * select switches the current workspace and persists the choice. When the switch hook says the page reloads for
	 * it (the workspace's interface language has another catalogue), only the choice is persisted: the page keeps
	 * showing the workspace it leaves until the reload replaces it, rather than drawing the new workspace in the old
	 * language for a moment first.
	 */
	select(id: number): void {
		const current = this.#state.list.find((workspace) => workspace.id === id) ?? null;
		if (current) this.#persistSelection(current.id);
		if (current !== null && current.id !== this.#state.current?.id && this.#beforeSwitch?.(current) === true)
			return;
		this.#state = { ...this.#state, current };
	}

	/**
	 * onSwitch installs the hook select asks before it switches to another workspace: true means the page reloads
	 * into that workspace (the shell's interface-language follow). Returns what removes it.
	 */
	onSwitch(hook: (target: Workspace) => boolean): () => void {
		this.#beforeSwitch = hook;
		return () => {
			if (this.#beforeSwitch === hook) this.#beforeSwitch = null;
		};
	}

	/**
	 * delete deletes a workspace and everything in it on the server, drops it
	 * from the list (the selection falls back to the first workspace left when
	 * it was the current one) and forgets what this browser kept for it. A
	 * workspace already gone (404, deleted from another device) counts as
	 * deleted and the list is reloaded; any other refusal, such as the 409 for
	 * the last workspace, is thrown and changes nothing. With `ifEmpty` the
	 * server deletes it only when it holds nothing and answers 409 otherwise.
	 */
	async delete(id: number, opts: { ifEmpty?: boolean } = {}): Promise<void> {
		let gone = false;
		try {
			await this.#deps.api<void, 'DELETE /api/workspaces/{id}'>(
				`/api/workspaces/${id}${opts.ifEmpty ? '?ifEmpty=1' : ''}`,
				{ method: 'DELETE' }
			);
		} catch (err) {
			if (!(err instanceof ApiError && err.status === 404)) throw err;
			gone = true;
		}
		forgetWorkspace(id, this.#deps.local());
		this.#deps.dropReviews?.(id);
		if (gone) {
			await this.load();
			return;
		}
		const { list: all, current: was } = this.#state;
		const list = all.filter((workspace) => workspace.id !== id);
		const current = was?.id === id ? (applyWorkspaceOrder(list, this.#order)[0] ?? null) : was;
		if (was?.id === id) this.#persistSelection(current?.id ?? null);
		this.#state = { list, current };
	}

	/** dispose: the session ended; a sign-out also forgets the device's choice. */
	dispose(reason: 'signOut' | 'expired' | 'switched'): void {
		this.#loadSeq++;
		if (reason === 'signOut') this.#persistSelection(null);
	}

	#replace(updated: Workspace): Workspace {
		const { list, current } = this.#state;
		this.#state = {
			list: list.map((workspace) => (workspace.id === updated.id ? updated : workspace)),
			current: current?.id === updated.id ? updated : current
		};
		return updated;
	}

	#readSelection(): number | null {
		return rememberedWorkspace(this.#deps.local());
	}

	#persistSelection(id: number | null): void {
		try {
			const storage = this.#deps.local();
			if (id === null) storage?.removeItem(WORKSPACE_KEY);
			else storage?.setItem(WORKSPACE_KEY, String(id));
		} catch {
			// Storage unavailable (private mode): the selection lasts this session.
		}
	}
}
