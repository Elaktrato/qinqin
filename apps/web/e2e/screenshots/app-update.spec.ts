// Screenshot baselines of the Android app's own update (#731): the notice under the top bar ("Version X is ready",
// the notes, Update and Later) and the line in Settings → About (the version, Update, the release notes and the switch
// "Check for app updates"), in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/app-update-<screen>.<width>.png like baselines.spec.ts.
//
// The page gets a fake shell (as the bundled suite's fakeShell): the native platform, every plugin answering nothing,
// and QinqinUpdate answering a fixed status with a newer release, as the Android app's updater does. Each screen is
// shot as its own region. Deterministic as baseline.ts (learner `mei`, the clock, the seed, the theme row).

import type { Locator, Page } from '@playwright/test';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { MAIN, NOW, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

const STATUS = {
	active: true,
	enabled: true,
	installed: '0.14.0',
	checkedAt: NOW.getTime(),
	available: {
		version: '0.15.0',
		notes: '## Changed\n\n- **Russian.** A new study language, with a Cyrillic course.\n- The Android app updates itself.',
		page: 'https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0'
	},
	notice: true,
	phase: 'idle',
	progress: 0,
	error: null,
	canInstall: true
};

/** A Capacitor global whose QinqinUpdate answers `status`; every other plugin answers nothing. */
async function fakeUpdater(page: Page, status: typeof STATUS): Promise<void> {
	await page.addInitScript((answer) => {
		const nothing = async () => ({});
		const listener = async () => ({ remove: async () => undefined });
		const updater = {
			status: async () => answer,
			check: async () => answer,
			setEnabled: async () => answer,
			dismiss: async () => answer,
			update: async () => answer,
			allowInstalls: async () => undefined
		};
		const plugin = () =>
			new Proxy(
				{},
				{
					get: (_target, method) => {
						if (method === 'then') return undefined;
						return method === 'addListener' ? listener : nothing;
					}
				}
			);
		const plugins: Record<string, unknown> = { QinqinUpdate: updater };
		(window as unknown as { Capacitor: unknown }).Capacitor = {
			isNativePlatform: () => true,
			getPlatform: () => 'android',
			isPluginAvailable: (name: string) => name === 'QinqinUpdate',
			Plugins: new Proxy(plugins, { get: (all, name: string) => (all[name] ??= plugin()) }),
			registerPlugin: () => plugin()
		};
	}, status);
}

async function prepare(page: Page, learner: { workspaces: Record<string, number> }): Promise<void> {
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await fakeUpdater(page, STATUS);
}

/** Waits for the theme, the network and the web font, then compares `region` with <theme>/app-update-<name>.<width>.png. */
async function capture(page: Page, t: Theme, name: string, width: Width, region: Locator): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(region).toHaveScreenshot([t.id, `app-update-${name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} app update notice`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page, learner);
				await page.goto('/');
				const region = page.getByRole('region', {
					name: msg('banners.appUpdate.heading', { version: '0.15.0' })
				});
				await expect(region.getByRole('button', { name: msg('banners.appUpdate.update') })).toBeVisible();
				await expect(region.getByRole('button', { name: msg('banners.appUpdate.later') })).toBeVisible();
				await capture(page, t, 'notice', width, region);
			});

			test(`${t.id} app update about`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page, learner);
				await page.goto('/settings?tab=about');
				const region = page.getByRole('region', { name: msg('pwa.appUpdate.title') });
				await expect(
					region.getByRole('switch', { name: new RegExp(msg('pwa.appUpdate.switch')) })
				).toBeVisible();
				await capture(page, t, 'about', width, region);
			});
		}
	});
}
