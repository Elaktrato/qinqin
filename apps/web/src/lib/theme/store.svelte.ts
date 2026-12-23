// The theme store: the installed themes (GET /api/themes), the person's
// `appearance` row, the device's light/dark preference, and an optional live
// preview (Settings → Appearance). It paints only once both the themes and
// the row are known, so the first paint (app.html: this device's last
// tokens, else the compiled-in qinqin Day/Night) is never overwritten by a guess;
// every real paint is kept as this device's last tokens. Offline without the
// list, what is painted stays and a device switch repaints from the stored
// tokens. A theme that is gone paints the slot default; the row is never
// rewritten for it. Your themes (#311, GET /api/themes/own) join the list
// after the installed ones while someone is signed in; a row that names one
// is painted only once they are known (an offline start keeps the last
// tokens instead of flashing the slot default).

import { getThemes, type ListedTheme, type ThemePack, type ThemesAnswer } from '#lib/api/themes.ts';
import { listOwnThemes, type OwnThemes } from '#lib/api/ownThemes.ts';
import { ApiError } from '#lib/api/client.ts';
import { OWN_PREFIX } from './editor';
import { keyedData } from '#lib/sync/keyed.ts';
import {
	APPEARANCE_KEY,
	highContrast,
	parseAppearance,
	resolveAppearance,
	slotFor,
	writeAppearance,
	type Appearance,
	type AppearanceChange,
	type Resolved,
	type Slot
} from './appearance';
import {
	adjustmentVars,
	animateThemeChange,
	applyLastTokens,
	applySlot,
	lastTokensFor,
	loadLastTokens,
	saveLastTokens,
	slotTokens
} from './apply';
import { accentChoices } from './derive';
import { FALLBACK_THEMES, fallbackTheme } from './fallback';
import type { Theme } from './types';

export interface ThemeStoreDeps {
	fetchThemes(): Promise<ThemesAnswer>;
	/** The stored row, null when there is none. */
	loadRow(): Promise<unknown>;
	saveRow(value: unknown): Promise<void>;
	/** Your themes (GET /api/themes/own); default: the API. */
	fetchOwnThemes?(): Promise<OwnThemes>;
	storage(): Storage | null;
	media(): MediaQueryList | null;
	/** The device's contrast preference (`prefers-contrast: more`, #234). */
	contrastMedia(): MediaQueryList | null;
	root(): HTMLElement | null;
}

export interface ResolvedPair {
	slot: Slot;
	light: Resolved;
	dark: Resolved;
}

function coreData() {
	return keyedData(null);
}

const defaultDeps: ThemeStoreDeps = {
	fetchThemes: getThemes,
	// find() reads through the list route: no row is an empty 200, not a 404.
	loadRow: () => coreData().find(APPEARANCE_KEY),
	saveRow: async (value) => void (await coreData().put(APPEARANCE_KEY, value)),
	fetchOwnThemes: listOwnThemes,
	storage: () => {
		try {
			return typeof localStorage === 'undefined' ? null : localStorage;
		} catch {
			return null;
		}
	},
	media: () => {
		try {
			return typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null;
		} catch {
			return null;
		}
	},
	contrastMedia: () => {
		try {
			return typeof matchMedia === 'function' ? matchMedia('(prefers-contrast: more)') : null;
		} catch {
			return null;
		}
	},
	root: () => (typeof document === 'undefined' ? null : document.documentElement)
};

const COMPILED_IN: ListedTheme[] = FALLBACK_THEMES.map((t) => ({
	...t,
	family: t.family ?? '',
	packId: 'qinqin',
	builtin: true
}));

/**
 * The theme store: installed themes, the appearance row, the device's light or dark preference and a live preview;
 * paints once themes and row are both known.
 */
export function createThemeStore(overrides: Partial<ThemeStoreDeps> = {}) {
	const deps: ThemeStoreDeps = { ...defaultDeps, ...overrides };

	let themes = $state.raw<ListedTheme[]>(COMPILED_IN);
	let packs = $state.raw<ThemePack[]>([]);
	let themesLoaded = $state(false);
	let row = $state.raw<unknown>(null);
	let rowLoaded = $state(false);
	let userId = $state<number | null>(null);
	let preview = $state.raw<Appearance | null>(null);
	// The appearance being saved (Settings saves each change as it is made): a page opened meanwhile starts from it.
	let pending = $state.raw<Appearance | null>(null);
	let queued: { change: (saved: Appearance) => AppearanceChange } | null = null;
	let running: Promise<void> | null = null;
	let own = $state.raw<ListedTheme[]>([]);
	let ownLimit = $state(0);
	let ownLoaded = $state(false);
	// The installed themes, then your themes (an id an installed theme already has is left out).
	const allThemes = $derived.by(() => {
		const ids = new Set(themes.map((t) => t.id));
		return own.length === 0 ? themes : [...themes, ...own.filter((t) => !ids.has(t.id))];
	});
	let prefersDark = $state(false);
	let prefersMore = $state(false);
	const appearance = $derived(parseAppearance(row));

	let media: MediaQueryList | null = null;
	const onMedia = (e: { matches: boolean }) => {
		prefersDark = e.matches;
		if (!paint(true)) {
			const last = loadLastTokens(deps.storage());
			const root = deps.root();
			if (last !== null && root !== null) applyLastTokens(last, prefersDark, root);
		}
	};

	let contrastMedia: MediaQueryList | null = null;
	const onContrast = (e: { matches: boolean }) => {
		prefersMore = e.matches;
		paint(true);
	};

	function themeOf(id: string): ListedTheme | undefined {
		return allThemes.find((t) => t.id === id);
	}

	function resolvable() {
		return allThemes.map((t) => ({
			id: t.id,
			scheme: t.scheme,
			defaultAccent: t.defaultAccent,
			accentChoices: accentChoices(t)
		}));
	}

	function resolveFor(a: Appearance): ResolvedPair {
		const list = resolvable();
		return {
			slot: slotFor(a.mode, prefersDark),
			light: resolveAppearance({ ...a, mode: 'light' }, list, prefersDark, prefersMore),
			dark: resolveAppearance({ ...a, mode: 'dark' }, list, prefersDark, prefersMore)
		};
	}

	function painted(r: Resolved): Theme {
		return themeOf(r.theme) ?? fallbackTheme(r.slot);
	}

	/**
	 * paint: true when it painted (the themes and the row, or a preview, are known).
	 * animate: a person-initiated switch cross-fades the colours; the first
	 * paint and a row/theme-list load do not.
	 */
	function paint(animate = false): boolean {
		const root = deps.root();
		if (root === null || !themesLoaded || (!rowLoaded && preview === null)) return false;
		const a = preview ?? appearance;
		// A personal theme is painted only once your themes are known; high
		// contrast (#234) replaces every slot theme, so it never waits for them.
		const namesOwn = a.light.theme.startsWith(OWN_PREFIX) || a.dark.theme.startsWith(OWN_PREFIX);
		if (!ownLoaded && namesOwn && !highContrast(a, prefersMore)) return false;
		const pair = resolveFor(a);
		const current = pair[pair.slot];
		if (animate) animateThemeChange(root);
		applySlot(slotTokens(painted(current), current.accent), adjustmentVars(a), root);
		// This device's last look is the saved row's, also while a preview shows (Settings saves each change as it is
		// made and may stay open, so the next start paints the saved choice even if the page never closed).
		const savedOwn = appearance.light.theme.startsWith(OWN_PREFIX) || appearance.dark.theme.startsWith(OWN_PREFIX);
		if (rowLoaded && (ownLoaded || !savedOwn || highContrast(appearance, prefersMore))) {
			const saved = preview === null ? pair : resolveFor(appearance);
			const last = lastTokensFor(
				appearance,
				painted(saved.light),
				saved.light.accent,
				painted(saved.dark),
				saved.dark.accent
			);
			saveLastTokens(last, deps.storage());
		}
		return true;
	}

	async function refreshThemes(): Promise<void> {
		try {
			const answer = await deps.fetchThemes();
			themes = answer.themes.length > 0 ? answer.themes : COMPILED_IN;
			packs = answer.packs;
			themesLoaded = true;
			paint();
		} catch {
			// Offline without a cached answer: keep what is painted.
		}
	}

	/** loadOwn: your themes for user `id`; an old server without the route (404) has none. */
	async function loadOwn(id: number): Promise<void> {
		const fetchOwn = deps.fetchOwnThemes ?? listOwnThemes;
		try {
			const answer = await fetchOwn();
			if (userId !== id) return;
			own = answer.themes;
			ownLimit = answer.limit;
		} catch (err) {
			if (userId !== id || !(err instanceof ApiError && err.status === 404)) return;
			own = [];
			ownLimit = 0;
		}
		ownLoaded = true;
		paint();
	}

	/**
	 * save writes a change to the row (unknown members kept) and paints it.
	 * The change is merged into a fresh read of the row, so a tab loaded
	 * earlier never writes back another device's change to the members it
	 * did not touch; the known row is the base only when the read fails.
	 * Rejects when the write fails.
	 */
	async function saveChange(change: AppearanceChange): Promise<void> {
		const id = userId;
		let base = row;
		try {
			const fresh = await deps.loadRow();
			if (userId !== id) return;
			base = fresh ?? null;
		} catch {
			// Offline or a server error: the row loaded at sign-in is the base.
		}
		const next = writeAppearance(base, change);
		await deps.saveRow(next);
		row = next;
		rowLoaded = true;
		paint(true);
	}

	return {
		/** Every theme a slot may name: the installed ones, then your themes. */
		get themes() {
			return allThemes;
		},
		/** Your themes (#311), oldest first; empty when signed out. */
		get ownThemes() {
			return own;
		},
		get ownLoaded() {
			return ownLoaded;
		},
		/** How many themes you may keep (the server's answer; 0 until known). */
		get ownLimit() {
			return ownLimit;
		},
		/** refreshOwn reloads your themes (after the editor saved or deleted one) and repaints. */
		async refreshOwn(): Promise<void> {
			if (userId !== null) await loadOwn(userId);
		},
		get packs() {
			return packs;
		},
		get themesLoaded() {
			return themesLoaded;
		},
		get row() {
			return row;
		},
		get rowLoaded() {
			return rowLoaded;
		},
		get appearance() {
			return appearance;
		},
		get preview() {
			return preview;
		},
		get prefersDark() {
			return prefersDark;
		},
		/** The device prefers more contrast (`contrast: system` then paints the high-contrast theme). */
		get prefersMore() {
			return prefersMore;
		},
		/** The slot, theme and accent painted now (the preview's while there is one). */
		get current(): Resolved {
			const pair = resolveFor(preview ?? appearance);
			return pair[pair.slot];
		},
		themeOf,
		resolveFor,
		accentChoicesOf(id: string): string[] {
			const t = themeOf(id);
			return t ? accentChoices(t) : [];
		},
		refreshThemes,

		/** start: listen to the device's light/dark switch and load the theme list. */
		async start(): Promise<void> {
			media = deps.media();
			prefersDark = media?.matches ?? false;
			media?.addEventListener('change', onMedia);
			contrastMedia = deps.contrastMedia();
			prefersMore = contrastMedia?.matches ?? false;
			contrastMedia?.addEventListener('change', onContrast);
			await refreshThemes();
		},
		stop(): void {
			media?.removeEventListener('change', onMedia);
			media = null;
			contrastMedia?.removeEventListener('change', onContrast);
			contrastMedia = null;
		},

		/** setUser: load the person's row (null: signed out — forget it, keep what is painted). */
		async setUser(id: number | null): Promise<void> {
			userId = id;
			row = null;
			rowLoaded = false;
			preview = null;
			own = [];
			ownLimit = 0;
			ownLoaded = false;
			if (id === null) return;
			const ownDone = loadOwn(id);
			try {
				const value = await deps.loadRow();
				if (userId !== id) return;
				row = value ?? null;
				rowLoaded = true;
				paint();
			} catch {
				// Offline or a server error: the last tokens stay painted.
			}
			await ownDone;
		},

		/** setPreview paints a choice without saving it; null returns to the saved one. */
		setPreview(a: Appearance | null): void {
			preview = a;
			if (!paint(true) && a === null) {
				const last = loadLastTokens(deps.storage());
				const root = deps.root();
				if (last !== null && root !== null) applyLastTokens(last, prefersDark, root);
			}
		},

		save: saveChange,

		/** The appearance a queued save is writing (null when none runs). */
		get pending() {
			return pending;
		},

		/**
		 * enqueue saves `target` after any save under way, one write at a time and always of the newest target: a target
		 * queued while one runs replaces any other waiting one. `change` gives the members to write against the row as
		 * saved then. Resolves once the queue has run dry; rejects when a write fails (the queue is dropped).
		 */
		enqueue(target: Appearance, change: (saved: Appearance) => AppearanceChange): Promise<void> {
			pending = target;
			queued = { change };
			if (running !== null) return running;
			// The run yields before its first change, so `running` is set before its finally can clear it (a run with
			// nothing to write would otherwise finish first and leave `running` set for good).
			let run: Promise<void> | null = null;
			run = (async () => {
				await Promise.resolve();
				try {
					while (queued !== null) {
						const next = queued;
						queued = null;
						const c = next.change(appearance);
						if (Object.keys(c).length > 0) await saveChange(c);
					}
				} finally {
					queued = null;
					pending = null;
					if (running === run) running = null;
				}
			})();
			running = run;
			return running;
		}
	};
}

export type ThemeStore = ReturnType<typeof createThemeStore>;
