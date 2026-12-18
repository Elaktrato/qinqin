import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { ListedTheme } from '#lib/api/themes.ts';
import { FALLBACK_THEMES } from '#lib/theme/fallback.ts';
import { createThemeStore, type ThemeStore, type ThemeStoreDeps } from '#lib/theme/store.svelte.ts';
import { installedFaces, type InstalledFaces } from '#lib/fonts/hanzi.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import AppearanceSettings from './AppearanceSettings.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const latte: ListedTheme = {
	...FALLBACK_THEMES[0],
	family: FALLBACK_THEMES[0].family ?? '',
	packId: 'qinqin',
	builtin: true
};
const mocha: ListedTheme = {
	...FALLBACK_THEMES[1],
	family: FALLBACK_THEMES[1].family ?? '',
	packId: 'qinqin',
	builtin: true
};
const nord: ListedTheme = {
	...mocha,
	id: 'nord',
	name: 'Nord',
	family: '',
	packId: 'nord',
	colors: { ...mocha.colors, panel: '#2e3440' },
	accents: { frost: '#88c0d0', glacier: '#81a1c1' },
	defaultAccent: 'frost'
};

const root = document.documentElement;
const panel = () => root.style.getPropertyValue('--panel');
let deps: ThemeStoreDeps;
let store: ThemeStore;

async function setup(
	row: unknown = null,
	saveRow: ThemeStoreDeps['saveRow'] = async () => {},
	installed: InstalledFaces = installedFaces([]),
	part: 'look' | 'reading' = 'look'
): Promise<void> {
	let stored = row;
	deps = {
		fetchThemes: vi.fn(async () => ({ themes: [latte, mocha, nord], packs: [] })),
		// The server: a save is read back by the next read (each save reads the row afresh first).
		loadRow: vi.fn(async () => stored),
		saveRow: vi.fn(async (value: unknown) => {
			await saveRow(value);
			stored = value;
		}),
		storage: () => null,
		media: () => null,
		contrastMedia: () => null,
		root: () => root
	};
	store = createThemeStore(deps);
	await store.start();
	await store.setUser(1);
	render(AppearanceSettings, { props: { store, installed, part }, context: ctx.context });
}

beforeEach(() => root.removeAttribute('style'));
afterEach(() => {
	cleanup();
	root.removeAttribute('style');
});

describe('Settings → Appearance', () => {
	it('shows every group as a labelled radio group with the saved choice checked', async () => {
		await setup({ version: 1, mode: 'dark', dark: { theme: 'nord', accent: 'glacier' }, corners: 'round' });
		// One heading: the screen's own (PageHead), not a second "Appearance" inside (#366).
		expect(screen.queryByRole('heading', { name: 'Appearance' })).toBeNull();
		const mode = screen.getByRole('radiogroup', { name: 'Mode' });
		expect(within(mode).getByRole('radio', { name: 'Dark' }).getAttribute('aria-checked')).toBe('true');
		const dark = screen.getByRole('group', { name: 'Dark theme' });
		expect((within(dark).getByRole('radio', { name: 'Nord' }) as HTMLInputElement).checked).toBe(true);
		const darkAccent = screen.getByRole('group', { name: 'Dark theme accent' });
		expect((within(darkAccent).getByRole('radio', { name: 'Accent glacier' }) as HTMLInputElement).checked).toBe(
			true
		);
		const corners = screen.getByRole('radiogroup', { name: 'Corners' });
		expect(within(corners).getByRole('radio', { name: 'Round' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByRole('radiogroup', { name: 'Spacing' })).toBeTruthy();
		expect(screen.getByRole('radiogroup', { name: 'Hanzi and kanji font' })).toBeTruthy();
		// Applied now (#97): no "from a coming update" hint any more.
		expect(screen.queryByText(/coming update/)).toBeNull();
	});

	it('has no Save button: each change saves itself; Reset is quiet text (#106)', async () => {
		await setup();
		expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Discard changes' })).toBeNull();
		expect(primaryActions(document.body)).toEqual([]);
		expect(screen.getByRole('button', { name: 'Reset to defaults' }).className).toContain('plain');
	});

	it('the preview shows hanzi and kanji in each script, tagged with its study lang', async () => {
		await setup();
		const preview = screen.getByRole('region', { name: 'Preview' });
		const samples = [...preview.querySelectorAll('.hanzi [lang]')].map((e) => [
			e.getAttribute('lang'),
			e.textContent
		]);
		expect(samples).toEqual([
			['zh-Hans', '汉字'],
			['zh-Hant', '漢字'],
			['ja', 'かな漢字']
		]);
	});

	it('says when the chosen face has no font pack, describing the group by it', async () => {
		await setup();
		expect(screen.getByRole('radiogroup', { name: 'Hanzi and kanji font' })).toBeTruthy();
		expect(screen.getByText("Uses your device's fonts; an administrator can install a font pack.")).toBeTruthy();
	});

	it('names no hint when a pack provides the chosen face', async () => {
		await setup(null, async () => {}, installedFaces([{ face: 'sans', script: 'Jpan' }]));
		const hanzi = screen.getByRole('radiogroup', { name: 'Hanzi and kanji font' });
		expect(screen.queryByText(/font pack/)).toBeNull();
		await fireEvent.click(within(hanzi).getByRole('radio', { name: 'Kai' }));
		expect(screen.getByText(/font pack/)).toBeTruthy();
	});

	it('offers only accents at 3:1 on panel, each named with a tooltip', async () => {
		await setup();
		const accents = screen.getByRole('group', { name: 'Light theme accent' });
		const names = within(accents)
			.getAllByRole('radio')
			.map((r) => r.getAttribute('aria-label'));
		expect(names).toEqual([
			'Accent azure',
			'Accent blue',
			'Accent navy',
			'Accent teal',
			'Accent violet',
			'Accent pink'
		]);
		for (const radio of within(accents).getAllByRole('radio')) {
			expect(radio.closest('label')?.getAttribute('title')).toBeTruthy();
		}
	});

	it('a picked theme is saved at once, so leaving right after (Back) keeps it', async () => {
		await setup({ version: 1, mode: 'dark' });
		const dark = screen.getByRole('group', { name: 'Dark theme' });
		await fireEvent.click(within(dark).getByRole('radio', { name: 'Nord' }));
		expect(panel()).toBe('#2e3440');
		// Leaving before the save has landed: the new theme stays painted, and stays once it is saved.
		cleanup();
		expect(panel()).toBe('#2e3440');
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		expect(deps.saveRow).toHaveBeenCalledWith(expect.objectContaining({ dark: { theme: 'nord', accent: null } }));
		await waitFor(() => expect(store.preview).toBeNull());
		expect(panel()).toBe('#2e3440');
	});

	it('the slot being edited is previewed, even on a light device; leaving paints the mode in use', async () => {
		await setup();
		expect(panel()).toBe('#ffffff');
		const dark = screen.getByRole('group', { name: 'Dark theme' });
		await fireEvent.click(within(dark).getByRole('radio', { name: 'Nord' }));
		expect(panel()).toBe('#2e3440');
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		cleanup();
		await waitFor(() => expect(store.preview).toBeNull());
		expect(panel()).toBe('#ffffff');
		expect(store.appearance.dark.theme).toBe('nord');
	});

	it('a page opened while the last one still saves starts from that save and never writes the old theme back', async () => {
		let release: () => void = () => {};
		const writes: Record<string, unknown>[] = [];
		await setup({ version: 1, mode: 'dark' }, async (value) => {
			writes.push(value as Record<string, unknown>);
			if (writes.length === 1) await new Promise<void>((resolve) => (release = resolve));
		});
		await fireEvent.click(
			within(screen.getByRole('group', { name: 'Dark theme' })).getByRole('radio', { name: 'Nord' })
		);
		await waitFor(() => expect(writes).toHaveLength(1));
		cleanup();
		// Back in (or on to Easier reading) before the save has landed.
		render(AppearanceSettings, { props: { store, installed: installedFaces([]) }, context: ctx.context });
		const nord = within(screen.getByRole('group', { name: 'Dark theme' })).getByRole('radio', { name: 'Nord' });
		expect((nord as HTMLInputElement).checked).toBe(true);
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Corners' })).getByRole('radio', { name: 'Sharp' })
		);
		expect(panel()).toBe('#2e3440');
		release();
		await waitFor(() => expect(store.appearance.corners).toBe('sharp'));
		expect(store.appearance.dark.theme).toBe('nord');
		expect(writes.at(-1)).toEqual(
			expect.objectContaining({ corners: 'sharp', dark: { theme: 'nord', accent: null } })
		);
		expect(panel()).toBe('#2e3440');
	});

	it('a change tried out before the saved row loaded is saved on top of it once it arrives', async () => {
		let answer: (row: unknown) => void = () => {};
		let stored: unknown = null;
		deps = {
			fetchThemes: vi.fn(async () => ({ themes: [latte, mocha, nord], packs: [] })),
			loadRow: vi.fn(() =>
				stored === null ? new Promise<unknown>((resolve) => (answer = resolve)) : Promise.resolve(stored)
			),
			saveRow: vi.fn(async (value: unknown) => void (stored = value)),
			storage: () => null,
			media: () => null,
			contrastMedia: () => null,
			root: () => root
		};
		store = createThemeStore(deps);
		await store.start();
		const signedIn = store.setUser(1);
		render(AppearanceSettings, { props: { store, installed: installedFaces([]) }, context: ctx.context });
		expect(screen.getByText(/has not loaded yet/)).toBeTruthy();
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Corners' })).getByRole('radio', { name: 'Sharp' })
		);
		expect(deps.saveRow).not.toHaveBeenCalled();
		const saved = { version: 1, mode: 'dark', dark: { theme: 'nord', accent: 'glacier' }, spacing: 'compact' };
		stored = saved;
		answer(saved);
		await signedIn;
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		// Only the corners changed: the saved theme, mode and spacing stay (not the defaults the page started from).
		expect(deps.saveRow).toHaveBeenCalledWith(
			expect.objectContaining({
				mode: 'dark',
				dark: { theme: 'nord', accent: 'glacier' },
				spacing: 'compact',
				corners: 'sharp'
			})
		);
		expect(
			within(screen.getByRole('radiogroup', { name: 'Mode' }))
				.getByRole('radio', { name: 'Dark' })
				.getAttribute('aria-checked')
		).toBe('true');
	});

	it('a save with nothing to write (Reset when already at the defaults) leaves later changes saved', async () => {
		await setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Reset to defaults' }));
		expect(await screen.findByText('Appearance saved.')).toBeTruthy();
		expect(deps.saveRow).not.toHaveBeenCalled();
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Corners' })).getByRole('radio', { name: 'Sharp' })
		);
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledWith(expect.objectContaining({ corners: 'sharp' })));
		expect(store.pending).toBeNull();
	});

	it('quick changes are saved one at a time, the newest last', async () => {
		let release: () => void = () => {};
		const writes: unknown[] = [];
		await setup(null, async (value) => {
			writes.push(value);
			if (writes.length === 1) await new Promise<void>((resolve) => (release = resolve));
		});
		const corners = screen.getByRole('radiogroup', { name: 'Corners' });
		await fireEvent.click(within(corners).getByRole('radio', { name: 'Sharp' }));
		await waitFor(() => expect(writes).toHaveLength(1));
		await fireEvent.click(within(corners).getByRole('radio', { name: 'Round' }));
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Spacing' })).getByRole('radio', { name: 'Compact' })
		);
		// The second and third change wait for the first write.
		expect(writes).toHaveLength(1);
		release();
		await waitFor(() => expect(writes).toHaveLength(2));
		expect(writes[1]).toEqual(expect.objectContaining({ corners: 'round', spacing: 'compact' }));
		expect(await screen.findByText('Appearance saved.')).toBeTruthy();
	});

	it('saves the whole draft to the row (unknown members kept) and announces it', async () => {
		await setup({ version: 1, mode: 'system', future: { x: 1 } });
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Spacing' })).getByRole('radio', { name: 'Compact' })
		);
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Hanzi and kanji font' })).getByRole('radio', { name: 'Kai' })
		);
		await waitFor(() =>
			expect(deps.saveRow).toHaveBeenLastCalledWith(expect.objectContaining({ hanziFont: 'kai' }))
		);
		expect(deps.saveRow).toHaveBeenLastCalledWith(
			expect.objectContaining({ version: 1, spacing: 'compact', hanziFont: 'kai', future: { x: 1 } })
		);
		expect(await screen.findByText('Appearance saved.')).toBeTruthy();
		expect(root.style.getPropertyValue('--space')).toBe('0.75');
	});

	it('the Water switches: koi and movement, on by default, saved with the rest (#357)', async () => {
		await setup({ version: 1, waterMotion: false });
		const koi = screen.getByRole('switch', { name: /Koi in the background/ });
		const motion = screen.getByRole('switch', { name: /Ripples and movement/ });
		expect(koi.getAttribute('aria-checked')).toBe('true');
		expect(motion.getAttribute('aria-checked')).toBe('false');
		await fireEvent.click(koi);
		expect(koi.getAttribute('aria-checked')).toBe('false');
		// The draft is previewed at once: the koi leave the screens behind the page.
		expect(store.preview?.koi).toBe(false);
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		expect(deps.saveRow).toHaveBeenCalledWith(
			expect.objectContaining({ version: 1, koi: false, waterMotion: false })
		);
	});

	it('a failed save says so, keeps the draft previewed and offers Try again', async () => {
		let fail = true;
		await setup(null, async () => {
			if (fail) throw new Error('offline');
		});
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Corners' })).getByRole('radio', { name: 'Sharp' })
		);
		expect(await screen.findByText('Could not save your appearance. Try again.')).toBeTruthy();
		expect(
			within(screen.getByRole('radiogroup', { name: 'Corners' }))
				.getByRole('radio', { name: 'Sharp' })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(root.style.getPropertyValue('--radius')).toBe('4px');
		expect(store.row).toBeNull();
		fail = false;
		await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
		expect(await screen.findByText('Appearance saved.')).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull();
		expect(store.appearance.corners).toBe('sharp');
	});

	it('Reset puts the defaults back and saves them', async () => {
		await setup({ version: 1, mode: 'dark', corners: 'round' });
		await fireEvent.click(screen.getByRole('button', { name: 'Reset to defaults' }));
		expect(
			within(screen.getByRole('radiogroup', { name: 'Mode' }))
				.getByRole('radio', { name: 'System' })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(
			within(screen.getByRole('radiogroup', { name: 'Corners' }))
				.getByRole('radio', { name: 'Soft' })
				.getAttribute('aria-checked')
		).toBe('true');
		await waitFor(() =>
			expect(deps.saveRow).toHaveBeenCalledWith(expect.objectContaining({ mode: 'system', corners: 'soft' }))
		);
		// Undo puts back what Reset replaced, and saves it.
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		await waitFor(() =>
			expect(deps.saveRow).toHaveBeenLastCalledWith(expect.objectContaining({ mode: 'dark', corners: 'round' }))
		);
		expect(screen.queryByRole('button', { name: 'Undo' })).toBeNull();
	});

	it('shows a live preview sample with the grades and the reader marks', async () => {
		await setup();
		const preview = screen.getByRole('region', { name: 'Preview' });
		for (const grade of ['Again', 'Hard', 'Good', 'Easy']) expect(within(preview).getByText(grade)).toBeTruthy();
		expect(preview.querySelector('.w-new')).not.toBeNull();
		expect(preview.querySelector('.w-learning')).not.toBeNull();
	});

	it('Appearance rows to your own theme, editing the home page and Easier reading (#366, #493)', async () => {
		await setup();
		const hrefs = screen.getAllByRole('link').map((a) => a.getAttribute('href'));
		expect(hrefs).toEqual(expect.arrayContaining(['/settings/themes', '/?edit', '/settings?tab=access']));
		expect(hrefs).not.toContain('/settings?tab=layout');
		expect(screen.queryByRole('switch', { name: /Reading ruler/ })).toBeNull();
	});
});

describe('Settings → Easier reading (#366, SettingsAccess)', () => {
	it('the reading choices and the ruler switch, saved with the whole row', async () => {
		await setup({ version: 1, mode: 'dark' }, async () => {}, installedFaces([]), 'reading');
		expect(screen.queryByRole('radiogroup', { name: 'Mode' })).toBeNull();
		expect(screen.getByRole('radiogroup', { name: 'Line spacing' })).toBeTruthy();
		await fireEvent.click(screen.getByRole('switch', { name: /Reading ruler/ }));
		await waitFor(() =>
			expect(deps.saveRow).toHaveBeenCalledWith(
				expect.objectContaining({ version: 1, mode: 'dark', readingRuler: true })
			)
		);
	});
});
