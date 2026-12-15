import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ListedTheme } from '#lib/api/themes.ts';
import { FALLBACK_THEMES } from '#lib/theme/fallback.ts';
import { createThemeStore, type ThemeStore } from '#lib/theme/store.svelte.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';

const api = vi.hoisted(() => ({
	saveOwnTheme: vi.fn(async () => {}),
	deleteOwnTheme: vi.fn(async () => {}),
	importThemeFile: vi.fn(),
	exportOwnTheme: vi.fn(async () => new Blob(['[]']))
}));
vi.mock('#lib/api/ownThemes.ts', async (orig) => ({
	...(await orig<typeof import('#lib/api/ownThemes.ts')>()),
	...api
}));
const files = vi.hoisted(() => ({ saveFile: vi.fn(async () => 'saved' as const) }));
vi.mock('#lib/native/files.ts', async (orig) => ({
	...(await orig<typeof import('#lib/native/files.ts')>()),
	...files
}));

import ThemeEditor from './ThemeEditor.svelte';

const day: ListedTheme = {
	...FALLBACK_THEMES[0],
	family: FALLBACK_THEMES[0].family ?? '',
	packId: 'qinqin',
	builtin: true
};
const night: ListedTheme = {
	...FALLBACK_THEMES[1],
	family: FALLBACK_THEMES[1].family ?? '',
	packId: 'qinqin',
	builtin: true
};
const sunset: ListedTheme = {
	...night,
	id: 'own-sunset',
	name: 'Sunset',
	family: '',
	packId: '',
	builtin: false,
	own: true
};

let store: ThemeStore;
let own: ListedTheme[];

async function setup(row: unknown = null): Promise<void> {
	store = createThemeStore({
		fetchThemes: vi.fn(async () => ({ themes: [day, night], packs: [] })),
		loadRow: vi.fn(async () => row),
		saveRow: vi.fn(async () => {}),
		fetchOwnThemes: vi.fn(async () => ({ themes: own, limit: 32 })),
		storage: () => null,
		media: () => null,
		root: () => null
	});
	await store.start();
	await store.setUser(1);
	render(ThemeEditor, { props: { store }, context: testContext().context });
}

const hexField = (name: string) => screen.getByRole('textbox', { name }) as HTMLInputElement;
async function type(name: string, value: string): Promise<void> {
	const field = hexField(name);
	await fireEvent.input(field, { target: { value } });
	await fireEvent.change(field);
}

beforeEach(() => {
	own = [];
	for (const f of Object.values(api)) f.mockClear();
	files.saveFile.mockClear();
});
afterEach(cleanup);

describe('the theme editor (#311)', () => {
	it('starts from the painted theme as a new copy with a live, scoped preview', async () => {
		await setup();
		expect(screen.getByRole('heading', { level: 1, name: 'Theme editor' })).toBeTruthy();
		expect(screen.getByRole('textbox', { name: 'Name' })).toHaveProperty('value', 'qinqin Day (my copy)');
		const preview = screen.getByRole('figure', { name: 'Preview of the theme' });
		const paint = preview.querySelector('[inert]') as HTMLElement;
		expect(paint.getAttribute('style')).toContain(`--panel: ${day.colors.panel}`);
		await type('Page', '#FFFFF0');
		expect(paint.getAttribute('style')).toContain('--panel: #fffff0');
		// The page itself is not repainted.
		expect(document.documentElement.style.getPropertyValue('--panel')).toBe('');
	});

	it('a failing text check blocks saving; fixing it allows it again', async () => {
		await setup();
		const save = screen.getByRole('button', { name: 'Save theme' });
		expect(primaryActions(document.body).filter((el) => !el.closest('[inert]'))).toEqual([save]);
		await type('Text', day.colors.panel);
		expect((save as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByRole('note').textContent).toContain('too faint');
		const row = document.querySelector('[data-pair="text/panel"]') as HTMLElement;
		expect(within(row).getByText('Too low, blocks saving')).toBeTruthy();
		await fireEvent.click(save);
		expect(api.saveOwnTheme).not.toHaveBeenCalled();
		await type('Text', day.colors.text);
		expect((save as HTMLButtonElement).disabled).toBe(false);
	});

	it('refuses what is not a colour and never paints it', async () => {
		await setup();
		const paint = document.querySelector('[inert]') as HTMLElement;
		await type('Page', 'url(https://tracker.example/x)');
		expect(screen.getByText(/six hex digits/)).toBeTruthy();
		expect(paint.getAttribute('style')).not.toContain('url');
		expect(paint.getAttribute('style')).toContain(`--panel: ${day.colors.panel}`);
	});

	it('saves a new theme under a free personal id and lists it', async () => {
		own = [sunset];
		await setup();
		await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Sunset' } });
		const saved = { ...sunset, id: 'own-sunset-2' };
		api.saveOwnTheme.mockImplementationOnce(async () => {
			own = [sunset, saved];
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Save theme' }));
		await waitFor(() => expect(api.saveOwnTheme).toHaveBeenCalled());
		expect((api.saveOwnTheme.mock.calls[0] as unknown[])[0]).toMatchObject({ id: 'own-sunset-2', name: 'Sunset' });
		await waitFor(() => expect(screen.getByRole('status').textContent).toContain('“Sunset” is saved'));
		expect(store.ownThemes.map((t) => t.id)).toEqual(['own-sunset', 'own-sunset-2']);
		expect(screen.getByRole('button', { name: 'Save changes' })).toBeTruthy();
	});

	it('edits your own theme in place, exports it and deletes it after asking', async () => {
		own = [sunset];
		await setup({ version: 1, mode: 'dark', dark: { theme: 'own-sunset', accent: null } });
		expect(screen.getByRole('textbox', { name: 'Name' })).toHaveProperty('value', 'Sunset');
		await fireEvent.click(screen.getByRole('button', { name: 'Download theme file' }));
		await waitFor(() =>
			expect(files.saveFile).toHaveBeenCalledWith('sunset.json', 'application/json', expect.any(Blob))
		);
		expect(api.exportOwnTheme).toHaveBeenCalledWith('own-sunset', 'file');
		await fireEvent.click(screen.getByRole('button', { name: 'Delete theme' }));
		const dialog = await screen.findByRole('dialog');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Delete theme' }));
		await waitFor(() => expect(api.deleteOwnTheme).toHaveBeenCalledWith('own-sunset'));
	});

	it('opens an imported theme as a new draft', async () => {
		await setup();
		api.importThemeFile.mockResolvedValueOnce([
			{ theme: { ...sunset, id: 'own-dusk', name: 'Dusk' }, checks: [], blocking: [] }
		]);
		const input = screen.getByLabelText('Import a theme file (.json)') as HTMLInputElement;
		const file = new File(['[]'], 'themes.json', { type: 'application/json' });
		Object.defineProperty(input, 'files', { value: [file], configurable: true });
		await fireEvent.change(input);
		await waitFor(() => expect(screen.getByRole('textbox', { name: 'Name' })).toHaveProperty('value', 'Dusk'));
		expect(screen.getByRole('status').textContent).toContain('Imported “Dusk”');
		expect(screen.getByRole('button', { name: 'Save theme' })).toBeTruthy();
	});
});
