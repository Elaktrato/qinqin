// Screenshot baselines per theme (#402): the core screens in qinqin Day and Night, and Home in the other bundled
// themes, at phone and desktop width, so a v0.11.0 screen PR shows exactly which screens it changes. A difference
// fails the `screenshots` project (playwright.config.ts); a PR that changes a screen on purpose updates its
// baselines with `npm run e2e:baselines` and commits the PNGs (docs/wiki/Development.md, "Screenshot baselines").
//
// Deterministic: one learner per worker with a fixed name, the theme set through the appearance row, the page's
// clock started at a fixed instant, Math.random seeded, reduced motion, no service worker, the web font awaited;
// at capture animations are stopped, the caret hidden and the CJK fallback fonts pinned (capture.css).

import type { Locator, Page } from '@playwright/test';
import { signInPage, type Api } from '../support/api';
import { ADMIN } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { msg } from '../support/messages';
import { MAIN, NOW, PACKS, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

interface Screen {
	name: string;
	path: (learner: Learner) => Promise<string>;
	/** Taken as the server's administrator instead of the learner (#425: the admin screens). */
	admin?: boolean;
	/** The workspace the screen opens in; Japanese unless named (the fixture course is Chinese). */
	workspace?: 'zh' | 'ja';
	/** Parts that change from run to run and are left out of the comparison. */
	mask?: (page: Page) => Locator[];
	/** Runs before the page opens, e.g. to hold an answer that moves from run to run to one value. */
	before?: (page: Page) => Promise<void>;
}

/** The core screens: the main routes of the five places and Settings. */
const SCREENS: Screen[] = [
	{ name: 'home', path: async () => '/' },
	{ name: 'study', path: async () => '/study' },
	{ name: 'cards', path: async () => '/flashcards' },
	{ name: 'read', path: async () => '/reader' },
	{ name: 'search', path: async () => `/search?q=${encodeURIComponent('学校')}` },
	{ name: 'entry', path: async (l) => `/entry/${await l.entryId('ja', '学校')}` },
	{ name: 'journal', path: async () => '/journal' },
	{ name: 'progress', path: async () => '/stats' },
	{ name: 'community', path: async () => '/community' },
	{ name: 'progress-characters', path: async () => '/stats/characters' },
	{ name: 'progress-forecast', path: async () => '/stats/forecast' },
	{ name: 'progress-goals', path: async () => '/stats/goals' },
	{ name: 'settings', path: async () => '/settings?tab=appearance' },
	{ name: 'courses', path: async () => '/courses/e2e-zh-course', workspace: 'zh' },
	{ name: 'grammar', path: async () => '/grammar' },
	{ name: 'practice', path: async () => '/practice' },
	{ name: 'groups', path: async () => '/groups' },
	{ name: 'setup', path: async () => '/setup' },
	// #425: the rest of the main screens, the members of the places and the person's own pages.
	{ name: 'courses-overview', path: async () => '/courses', workspace: 'zh' },
	{ name: 'notebook', path: async () => '/notebook' },
	{ name: 'scripts', path: async () => '/scripts' },
	{ name: 'sayings', path: async () => '/sayings', workspace: 'zh' },
	{ name: 'lookups', path: async () => '/lookups' },
	{ name: 'progress-milestones', path: async () => '/stats/milestones' },
	{ name: 'progress-week', path: async () => '/stats/week' },
	{ name: 'progress-year', path: async () => '/stats/year' },
	{ name: 'plan', path: async () => '/plan' },
	{ name: 'friends', path: async () => '/friends' },
	{ name: 'profile', path: async () => '/profile' },
	{ name: 'notifications', path: async () => '/notifications' },
	{ name: 'sources', path: async () => '/sources' },
	{
		name: 'admin',
		path: async () => '/settings?tab=admin',
		admin: true,
		// The database's size on disk moves with the run's writes.
		mask: (page) => [page.getByRole('region', { name: msg('admin.home.totals') })],
		// A mask hides the storage total but not its size: it is "–" until the server's first storage report and then
		// a size such as "2.3 MB", which wraps in its phone tile and makes the totals taller. Which one a run sees
		// depends on when that report comes, so the answer is held at "no report yet".
		before: async (page) => {
			await page.route('**/api/admin/dashboard?*', async (route) => {
				const response = await route.fetch();
				await route.fulfill({ response, json: { ...(await response.json()), storage: null } });
			});
		}
	}
];

/** Paints `t` through the administrator's appearance row, as useTheme does for the learner. */
async function useAdminTheme(admin: Api, t: Theme): Promise<void> {
	await admin.call('PUT', '/api/rows/appearance', {
		version: 1,
		mode: t.scheme,
		[t.scheme]: { theme: t.id, accent: null }
	});
}

async function shoot(page: Page, learner: Learner, admin: Api, t: Theme, screen: Screen, width: Width): Promise<void> {
	if (screen.admin) {
		await useAdminTheme(admin, t);
		await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	} else {
		await useTheme(learner, t);
		await page.addInitScript(
			(id) => localStorage.setItem('qinqin.workspace', String(id)),
			learner.workspaces[screen.workspace ?? 'ja']
		);
	}
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await screen.before?.(page);
	await page.goto(await screen.path(learner));
	await capture(page, t, screen.name, width, screen.mask?.(page));
}

/** Waits for the page to settle in `t`'s scheme and compares it with its baseline. */
async function capture(page: Page, t: Theme, name: string, width: Width, mask?: Locator[]): Promise<void> {
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, `${name}.${width}.png`], { mask });
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} ${screen.name}`, async ({ page, learner, admin }) =>
					shoot(page, learner, admin, t, screen, width));
			}
		}
		for (const t of PACKS) {
			test(`${t.id} home`, async ({ page, learner, admin }) => shoot(page, learner, admin, t, SCREENS[0], width));
		}
		// Signed out, the page follows the device's scheme: qinqin Day in light, qinqin Night in dark.
		test.describe('signed out', () => {
			test.use({ signedIn: false });
			for (const t of MAIN) {
				test(`${t.id} sign-in`, async ({ page }) => {
					await page.emulateMedia({ colorScheme: t.scheme });
					await page.clock.setSystemTime(NOW);
					await seedRandom(page, SEED);
					await page.goto('/login');
					await capture(page, t, 'sign-in', width);
				});
			}
		});
	});
}
