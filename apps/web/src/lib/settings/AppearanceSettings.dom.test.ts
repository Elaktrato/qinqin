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
	deps = {
		fetchThemes: vi.fn(async () => ({ themes: [latte, mocha, nord], packs: [] })),
		loadRow: vi.fn(async () => row),
		saveRow: vi.fn(saveRow),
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

	it("Save is the view's one primary action (#106)", async () => {
		await setup();
		const save = screen.getByRole('button', { name: 'Save' });
		expect(primaryActions(document.body)).toEqual([save]);
		expect(save.className).toContain('primary');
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

	it('previews a change live without saving, and reverts when the page closes unsaved', async () => {
		await setup();
		expect(panel()).toBe('#ffffff');
		const dark = screen.getByRole('group', { name: 'Dark theme' });
		await fireEvent.click(within(dark).getByRole('radio', { name: 'Nord' }));
		// The slot being edited is previewed, even on a light device.
		expect(panel()).toBe('#2e3440');
		expect(deps.saveRow).not.toHaveBeenCalled();
		cleanup();
		expect(panel()).toBe('#ffffff');
	});

	it('saves the whole draft to the row (unknown members kept) and announces it', async () => {
		await setup({ version: 1, mode: 'system', future: { x: 1 } });
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Spacing' })).getByRole('radio', { name: 'Compact' })
		);
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Hanzi and kanji font' })).getByRole('radio', { name: 'Kai' })
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		expect(deps.saveRow).toHaveBeenCalledWith(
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
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(deps.saveRow).toHaveBeenCalledTimes(1));
		expect(deps.saveRow).toHaveBeenCalledWith(
			expect.objectContaining({ version: 1, koi: false, waterMotion: false })
		);
	});

	it('a failed save says so and keeps the draft previewed', async () => {
		await setup(null, async () => {
			throw new Error('offline');
		});
		await fireEvent.click(
			within(screen.getByRole('radiogroup', { name: 'Corners' })).getByRole('radio', { name: 'Sharp' })
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(await screen.findByText('Could not save your appearance. Try again.')).toBeTruthy();
		expect(
			within(screen.getByRole('radiogroup', { name: 'Corners' }))
				.getByRole('radio', { name: 'Sharp' })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(root.style.getPropertyValue('--radius')).toBe('4px');
		expect(store.row).toBeNull();
	});

	it('Reset puts the defaults in the draft; Discard returns to the saved choice', async () => {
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
		await fireEvent.click(screen.getByRole('button', { name: 'Discard changes' }));
		expect(
			within(screen.getByRole('radiogroup', { name: 'Corners' }))
				.getByRole('radio', { name: 'Round' })
				.getAttribute('aria-checked')
		).toBe('true');
		expect(deps.saveRow).not.toHaveBeenCalled();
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
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() =>
			expect(deps.saveRow).toHaveBeenCalledWith(
				expect.objectContaining({ version: 1, mode: 'dark', readingRuler: true })
			)
		);
	});
});
