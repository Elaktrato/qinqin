import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ListedTheme, ThemesAnswer } from '#lib/api/themes.ts';
import { LAST_TOKENS_KEY, THEME_ANIM_CLASS, loadLastTokens } from './apply';
import { FALLBACK_THEMES } from './fallback';
import { createThemeStore, type ThemeStoreDeps } from './store.svelte';
import type { Theme } from './types';

function listed(theme: Theme, packId = 'catppuccin'): ListedTheme {
	return { ...theme, family: theme.family ?? '', packId, builtin: true };
}

const latte = listed(FALLBACK_THEMES[0]);
const mocha = listed(FALLBACK_THEMES[1]);
const nord: ListedTheme = {
	...listed(FALLBACK_THEMES[1], 'nord'),
	id: 'nord',
	name: 'Nord',
	family: '',
	colors: { ...FALLBACK_THEMES[1].colors, panel: '#2e3440', chrome: '#242933' },
	accents: { frost: '#88c0d0', glacier: '#81a1c1' },
	defaultAccent: 'frost'
};
const contrastDark: ListedTheme = {
	...listed(FALLBACK_THEMES[1], 'qinqin'),
	id: 'qinqin-contrast-dark',
	name: 'qinqin High contrast dark',
	colors: { ...FALLBACK_THEMES[1].colors, panel: '#000000', chrome: '#0a0a0a' },
	accents: { yellow: '#ffd84d', sky: '#8cc8ff' },
	defaultAccent: 'yellow'
};
const answer: ThemesAnswer = { themes: [latte, mocha, nord, contrastDark], packs: [] };

function memoryStorage(): Storage {
	const m = new Map<string, string>();
	return {
		get length() {
			return m.size;
		},
		clear: () => m.clear(),
		getItem: (k) => (m.has(k) ? (m.get(k) as string) : null),
		key: (i) => [...m.keys()][i] ?? null,
		removeItem: (k) => void m.delete(k),
		setItem: (k, v) => void m.set(k, String(v))
	};
}

function fakeMedia(initial: boolean) {
	let listener: ((e: { matches: boolean }) => void) | null = null;
	const mq = {
		matches: initial,
		addEventListener: (_: string, fn: (e: { matches: boolean }) => void) => (listener = fn),
		removeEventListener: () => (listener = null)
	};
	return {
		mq: mq as unknown as MediaQueryList,
		flip(matches: boolean) {
			mq.matches = matches;
			listener?.({ matches });
		}
	};
}

const root = document.documentElement;
const panel = () => root.style.getPropertyValue('--panel');
const accent = () => root.style.getPropertyValue('--accent');

let storage: Storage;
let media: ReturnType<typeof fakeMedia>;
let contrast: ReturnType<typeof fakeMedia>;
let deps: ThemeStoreDeps;

beforeEach(() => {
	root.removeAttribute('style');
	storage = memoryStorage();
	media = fakeMedia(false);
	contrast = fakeMedia(false);
	deps = {
		fetchThemes: vi.fn(async () => answer),
		loadRow: vi.fn(async () => null),
		saveRow: vi.fn(async () => {}),
		storage: () => storage,
		media: () => media.mq,
		contrastMedia: () => contrast.mq,
		root: () => root
	};
});
afterEach(() => {
	root.removeAttribute('style');
	root.classList.remove(THEME_ANIM_CLASS);
});

describe('theme store', () => {
	it('contrast system follows the device: more contrast paints the high-contrast theme of the slot (#234)', async () => {
		deps.loadRow = vi.fn(async () => ({ version: 1, mode: 'dark', dark: { theme: 'nord', accent: 'glacier' } }));
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#2e3440');
		contrast.flip(true);
		expect(store.prefersMore).toBe(true);
		expect(panel()).toBe('#000000');
		expect(store.current).toEqual({ slot: 'dark', theme: 'qinqin-contrast-dark', accent: 'yellow' });
		await store.save({ contrast: 'standard' });
		expect(panel()).toBe('#2e3440');
		await store.save({ contrast: 'high' });
		contrast.flip(false);
		expect(panel()).toBe('#000000');
		store.stop();
	});

	it('paints nothing over the first paint until both the themes and the row are known', async () => {
		root.style.setProperty('--panel', '#123456');
		const store = createThemeStore(deps);
		await store.start();
		expect(panel()).toBe('#123456');
		await store.setUser(1);
		expect(panel()).toBe('#ffffff'); // no row: qinqin Day on a light device
	});

	it('animates a preview, a save and a system switch, not the first paint', async () => {
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(root.classList.contains(THEME_ANIM_CLASS)).toBe(false);

		store.setPreview({ ...store.appearance, mode: 'dark' });
		expect(root.classList.contains(THEME_ANIM_CLASS)).toBe(true);

		root.classList.remove(THEME_ANIM_CLASS);
		await store.save({ mode: 'dark' });
		expect(root.classList.contains(THEME_ANIM_CLASS)).toBe(true);

		root.classList.remove(THEME_ANIM_CLASS);
		media.flip(true);
		expect(root.classList.contains(THEME_ANIM_CLASS)).toBe(true);
	});

	it('follows the device in system mode and keeps the last tokens of both slots', async () => {
		deps.loadRow = vi.fn(async () => ({ version: 1, mode: 'system', dark: { theme: 'nord', accent: 'glacier' } }));
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#ffffff');
		media.flip(true);
		expect(panel()).toBe('#2e3440');
		expect(accent()).toBe('#81a1c1');
		expect(root.style.colorScheme).toBe('dark');
		const last = loadLastTokens(storage)!;
		expect(last.mode).toBe('system');
		expect(last.light.vars['--panel']).toBe('#ffffff');
		expect(last.dark.vars['--panel']).toBe('#2e3440');
	});

	it('a removed theme paints the slot default and leaves the row unchanged', async () => {
		const row = { version: 1, mode: 'dark', dark: { theme: 'gone-theme', accent: 'pink' } };
		deps.loadRow = vi.fn(async () => row);
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#201533');
		expect(accent()).toBe('#ff7ab8');
		expect(deps.saveRow).not.toHaveBeenCalled();
		expect(store.row).toEqual(row);
	});

	it('offline: keeps the painted tokens; the picker lists the compiled-in themes', async () => {
		deps.fetchThemes = vi.fn(async () => {
			throw new TypeError('offline');
		});
		root.style.setProperty('--panel', '#123456');
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#123456');
		expect(store.themesLoaded).toBe(false);
		expect(store.themes.map((t) => t.id)).toEqual(['qinqin-day', 'qinqin-night']);
	});

	it('offline with stored tokens: a device switch repaints from them', async () => {
		deps.fetchThemes = vi.fn(async () => {
			throw new TypeError('offline');
		});
		const online = createThemeStore({ ...deps, fetchThemes: vi.fn(async () => answer) });
		await online.start();
		await online.setUser(1);
		online.stop();
		root.removeAttribute('style');
		const store = createThemeStore(deps);
		await store.start();
		media.flip(true);
		expect(panel()).toBe('#201533');
	});

	it('a row that fails to load keeps what is painted', async () => {
		deps.loadRow = vi.fn(async () => {
			throw new Error('500');
		});
		root.style.setProperty('--panel', '#123456');
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#123456');
	});

	it('save writes the row with unknown members kept and repaints', async () => {
		deps.loadRow = vi.fn(async () => ({ version: 1, mode: 'light', future: 1 }));
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		await store.save({ light: { theme: 'nord', accent: 'glacier' } });
		expect(deps.saveRow).toHaveBeenCalledWith(
			expect.objectContaining({
				version: 1,
				mode: 'light',
				future: 1,
				light: { theme: 'nord', accent: 'glacier' }
			})
		);
		expect(panel()).toBe('#2e3440');
		expect(store.appearance.light.theme).toBe('nord');
	});

	it('save merges the change into a fresh read: a stale tab keeps another device’s other-slot change', async () => {
		let server: unknown = { version: 1, mode: 'light' };
		const shared = {
			loadRow: vi.fn(async () => (server === null ? null : JSON.parse(JSON.stringify(server)))),
			saveRow: vi.fn(async (value: unknown) => {
				server = JSON.parse(JSON.stringify(value));
			})
		};
		const tabA = createThemeStore({ ...deps, ...shared });
		const tabB = createThemeStore({ ...deps, ...shared });
		for (const tab of [tabA, tabB]) {
			await tab.start();
			await tab.setUser(1);
		}
		await tabB.save({ dark: { theme: 'nord', accent: 'glacier' } });
		// Tab A loaded the row before tab B's save and changes the other slot.
		await tabA.save({ light: { theme: 'catppuccin-latte', accent: 'blue' } });
		expect(server).toEqual(
			expect.objectContaining({
				mode: 'light',
				light: { theme: 'catppuccin-latte', accent: 'blue' },
				dark: { theme: 'nord', accent: 'glacier' }
			})
		);
		expect(tabA.appearance.dark.theme).toBe('nord');
	});

	it('save falls back to the known row when the fresh read fails', async () => {
		deps.loadRow = vi
			.fn()
			.mockResolvedValueOnce({ version: 1, mode: 'dark', future: 1 })
			.mockRejectedValue(new Error('offline'));
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		await store.save({ corners: 'round' });
		expect(deps.saveRow).toHaveBeenCalledWith(
			expect.objectContaining({ version: 1, mode: 'dark', future: 1, corners: 'round' })
		);
	});

	it('a failed save keeps the row and the painted theme, and rejects', async () => {
		deps.saveRow = vi.fn(async () => {
			throw new Error('offline');
		});
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		await expect(store.save({ light: { theme: 'nord' } })).rejects.toBeTruthy();
		expect(panel()).toBe('#ffffff');
		expect(store.row).toBeNull();
	});

	it('a preview paints without saving the last tokens; clearing it repaints the saved choice', async () => {
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		const before = storage.getItem(LAST_TOKENS_KEY);
		store.setPreview({ ...store.appearance, light: { theme: 'nord', accent: null } });
		expect(panel()).toBe('#2e3440');
		expect(storage.getItem(LAST_TOKENS_KEY)).toBe(before);
		store.setPreview(null);
		expect(panel()).toBe('#ffffff');
	});

	it('a save while a preview shows keeps the saved choice as the last tokens (the next start paints it)', async () => {
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		const choice = { ...store.appearance, light: { theme: 'nord', accent: null } };
		store.setPreview(choice);
		await store.save({ light: { theme: 'nord', accent: null } });
		expect(store.preview).not.toBeNull();
		expect(storage.getItem(LAST_TOKENS_KEY)).toContain('#2e3440');
	});

	it('signing out forgets the row and the preview but keeps the painted theme', async () => {
		deps.loadRow = vi.fn(async () => ({ version: 1, mode: 'dark', dark: { theme: 'nord' } }));
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		expect(panel()).toBe('#2e3440');
		await store.setUser(null);
		expect(store.row).toBeNull();
		expect(panel()).toBe('#2e3440');
	});

	it('a late row of a previous user is ignored', async () => {
		let release: (v: unknown) => void = () => {};
		deps.loadRow = vi.fn(() => new Promise((r) => (release = r)));
		const store = createThemeStore(deps);
		await store.start();
		const first = store.setUser(1);
		await store.setUser(null);
		release({ version: 1, mode: 'dark' });
		await first;
		expect(store.row).toBeNull();
	});

	it('resolves both slots for the settings page', async () => {
		const store = createThemeStore(deps);
		await store.start();
		await store.setUser(1);
		const r = store.resolveFor({ ...store.appearance, mode: 'dark', dark: { theme: 'nord', accent: 'bogus' } });
		expect(r.slot).toBe('dark');
		expect(r.dark).toMatchObject({ theme: 'nord', accent: 'frost' });
		expect(r.light).toMatchObject({ theme: 'qinqin-day', accent: 'azure' });
		expect(store.accentChoicesOf('qinqin-day')).toContain('azure');
		expect(store.accentChoicesOf('qinqin-day')).not.toContain('yellow');
	});

	describe('your themes (#311)', () => {
		const sunset: ListedTheme = {
			...listed(FALLBACK_THEMES[1], ''),
			id: 'own-sunset',
			name: 'Sunset',
			family: '',
			builtin: false,
			own: true,
			colors: { ...FALLBACK_THEMES[1].colors, panel: '#202030' }
		};
		const row = { version: 1, mode: 'dark', dark: { theme: 'own-sunset', accent: null } };

		it('lists them after the installed themes and paints the one the row names', async () => {
			deps.loadRow = vi.fn(async () => row);
			deps.fetchOwnThemes = vi.fn(async () => ({ themes: [sunset], limit: 32 }));
			const store = createThemeStore(deps);
			await store.start();
			await store.setUser(1);
			expect(store.themes.map((t) => t.id)).toEqual([
				'qinqin-day',
				'qinqin-night',
				'nord',
				'qinqin-contrast-dark',
				'own-sunset'
			]);
			expect(store.ownThemes.map((t) => t.id)).toEqual(['own-sunset']);
			expect(panel()).toBe('#202030');
			expect(loadLastTokens(storage)!.dark.vars['--panel']).toBe('#202030');
		});

		it('holds the paint while they are unknown, instead of painting the slot default', async () => {
			root.style.setProperty('--panel', '#123456');
			deps.loadRow = vi.fn(async () => row);
			const fetchOwn = vi.fn(async (): Promise<{ themes: ListedTheme[]; limit: number }> => {
				throw new TypeError('offline');
			});
			deps.fetchOwnThemes = fetchOwn;
			const store = createThemeStore(deps);
			await store.start();
			await store.setUser(1);
			expect(panel()).toBe('#123456');
			expect(loadLastTokens(storage)).toBeNull();
			// Back online: refreshing them paints.
			fetchOwn.mockImplementation(async () => ({ themes: [sunset], limit: 32 }));
			await store.refreshOwn();
			expect(panel()).toBe('#202030');
		});

		it('a row without a personal theme paints without waiting for them', async () => {
			deps.fetchOwnThemes = vi.fn(() => new Promise<never>(() => {}));
			const store = createThemeStore(deps);
			await store.start();
			void store.setUser(1);
			await vi.waitFor(() => expect(panel()).toBe('#ffffff'));
		});

		// #234 with #311: high contrast replaces any slot theme, a personal one too, so it never waits for them.
		it('high contrast paints at once while your themes are still unknown', async () => {
			deps.loadRow = vi.fn(async () => ({ ...row, contrast: 'high' }));
			deps.fetchOwnThemes = vi.fn(() => new Promise<never>(() => {}));
			const store = createThemeStore(deps);
			await store.start();
			void store.setUser(1);
			await vi.waitFor(() => expect(panel()).toBe('#000000'));
			expect(store.current.theme).toBe('qinqin-contrast-dark');
		});

		it('contrast system: the device asking for more contrast swaps your theme for the high-contrast one and back', async () => {
			deps.loadRow = vi.fn(async () => ({ ...row, contrast: 'system' }));
			deps.fetchOwnThemes = vi.fn(async () => ({ themes: [sunset], limit: 32 }));
			const store = createThemeStore(deps);
			await store.start();
			await store.setUser(1);
			expect(panel()).toBe('#202030');
			contrast.flip(true);
			expect(panel()).toBe('#000000');
			contrast.flip(false);
			expect(panel()).toBe('#202030');
			expect(store.row).toMatchObject({ dark: { theme: 'own-sunset' } });
			store.stop();
		});

		it('are forgotten at sign-out', async () => {
			deps.fetchOwnThemes = vi.fn(async () => ({ themes: [sunset], limit: 32 }));
			const store = createThemeStore(deps);
			await store.start();
			await store.setUser(1);
			await store.setUser(null);
			expect(store.ownThemes).toEqual([]);
			expect(store.themes.some((t) => t.id === 'own-sunset')).toBe(false);
		});
	});
});
