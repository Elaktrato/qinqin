// The shortcut store (#306): one per tab, in the app context (record 0009). It holds the signed-in
// learner's `shortcuts` row (loaded once per user, like the appearance row), the keys every shortcut has
// now, the scopes the mounted screen entered (the `?` overlay lists them first), and the overlay's open
// state. Handlers ask `matches(id, event)`; nothing else compares keys.

import { untrack } from 'svelte';
import { existingApp } from '#lib/context/context.ts';
import { keyedData } from '#lib/sync/keyed.ts';
import {
	checkRemap,
	matchShortcut,
	resolveBindings,
	writeReset,
	SHORTCUTS_KEY,
	type Bindings,
	type RemapResult
} from './bindings';
import { takesText, type KeyEventLike } from './keys';
import { SCOPES, type ScopeId } from './registry';

export interface ShortcutStoreDeps {
	/** The stored row, null when there is none. */
	loadRow(): Promise<unknown>;
	saveRow(value: unknown): Promise<void>;
}

const defaultDeps: ShortcutStoreDeps = {
	// find() reads through the list route: no row is an empty 200, not a 404.
	loadRow: () => keyedData(null).find(SHORTCUTS_KEY),
	saveRow: async (value) => void (await keyedData(null).put(SHORTCUTS_KEY, value))
};

/** The tab's keyboard shortcuts (#306): the learner's keys, the mounted screen's scopes and the overlay. */
export class ShortcutStore {
	readonly #deps: ShortcutStoreDeps;
	#row = $state.raw<unknown>(null);
	#userId: number | null = null;
	#scopes = $state.raw<Readonly<Record<string, number>>>({});
	/** The keys of every shortcut now (the defaults until the row is loaded). */
	readonly bindings: Bindings = $derived(resolveBindings(this.#row));
	/** The `?` overlay is open. */
	overlayOpen = $state(false);
	/** A key was pressed outside a text field in this tab: a hardware keyboard is likely. */
	keyboardSeen = $state(false);

	constructor(deps: Partial<ShortcutStoreDeps> = {}) {
		this.#deps = { ...defaultDeps, ...deps };
	}

	/** The stored row (null: none, or not loaded). */
	get row(): unknown {
		return this.#row;
	}

	/** keysOf: the keys a shortcut has now (written form; may be empty). */
	keysOf(id: string): readonly string[] {
		return this.bindings[id] ?? [];
	}

	/**
	 * matches: the key press is the shortcut `id` with the learner's keys (docs/contracts/shortcuts/README.md
	 * "Matching"). inField overrides the text-field test (a card's own input counts as a field for the hint).
	 */
	matches(id: string, e: KeyEventLike, inField?: boolean): boolean {
		// The overlay is a modal sheet: the screen under it takes no shortcut.
		if (this.overlayOpen && id !== 'global.help') return false;
		return matchShortcut(this.bindings, id, e, inField ?? takesText(e.target));
	}

	/** noteKey: a key press reached the window; one outside a text field marks a hardware keyboard. */
	noteKey(e: KeyEventLike): void {
		if (!this.keyboardSeen && !takesText(e.target) && e.key !== 'Unidentified' && e.key !== 'Process')
			this.keyboardSeen = true;
	}

	/** enter: the mounted screen uses a scope until the returned leave runs. */
	enter(scope: ScopeId): () => void {
		// Called from effects: reading the counts must not make the effect depend on them.
		untrack(() => (this.#scopes = { ...this.#scopes, [scope]: (this.#scopes[scope] ?? 0) + 1 }));
		let left = false;
		return () => {
			if (left) return;
			left = true;
			untrack(() => {
				const n = (this.#scopes[scope] ?? 1) - 1;
				const next = { ...this.#scopes };
				if (n > 0) next[scope] = n;
				else delete next[scope];
				this.#scopes = next;
			});
		};
	}

	/** The scopes entered now, in registry order, without global. */
	get activeScopes(): ScopeId[] {
		return SCOPES.map((s) => s.id).filter((id) => id !== 'global' && (this.#scopes[id] ?? 0) > 0);
	}

	/** setUser: load the learner's row (null: signed out — the defaults). */
	async setUser(id: number | null): Promise<void> {
		this.#userId = id;
		this.#row = null;
		if (id === null) return;
		try {
			const value = await this.#deps.loadRow();
			if (this.#userId === id) this.#row = value ?? null;
		} catch {
			// Offline or a server error: the defaults until the next sign-in.
		}
	}

	/** The row to change: a fresh read (another device's change kept), else the one loaded. */
	async #base(): Promise<{ id: number | null; base: unknown } | null> {
		const id = this.#userId;
		try {
			const fresh = await this.#deps.loadRow();
			if (this.#userId !== id) return null;
			return { id, base: fresh ?? null };
		} catch {
			return { id, base: this.#row };
		}
	}

	/** remap: check and save a new key; a refusal is returned, a failed write rejects. */
	async remap(shortcut: string, key: string): Promise<RemapResult> {
		const at = await this.#base();
		if (at === null) return { ok: false, reason: 'unknown' };
		const result = checkRemap(at.base, shortcut, key);
		if (!result.ok) return result;
		await this.#deps.saveRow(result.write);
		if (this.#userId === at.id) this.#row = result.write;
		return result;
	}

	/** reset: one shortcut (or, null, every one) back to its defaults; a failed write rejects. */
	async reset(shortcut: string | null): Promise<void> {
		const at = await this.#base();
		if (at === null) return;
		const next = writeReset(at.base, shortcut);
		await this.#deps.saveRow(next);
		if (this.#userId === at.id) this.#row = next;
	}
}

/** useShortcuts: the app's shortcut store; outside an app context (a component test) one with the defaults. */
export function useShortcuts(): ShortcutStore {
	return existingApp()?.shortcuts ?? new ShortcutStore({ loadRow: async () => null, saveRow: async () => {} });
}

/** useShortcutScope: the calling component's screen uses `scope` while it is mounted. */
export function useShortcutScope(scope: ScopeId, store: ShortcutStore = useShortcuts()): ShortcutStore {
	$effect(() => store.enter(scope));
	return store;
}
