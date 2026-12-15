// axe checks on every route (#369): each page of the app, signed in as a learner (and as the administrator for the
// admin area), at phone and desktop width, in qinqin Day; every route again at phone width
// in qinqin Night, and the core screens in the other house themes (Deep, the two high-contrast themes). A serious or
// critical axe violation fails the test. The rules that run are WCAG 2.0/2.1/2.2 A and AA; a rule left out needs a
// written ruling (docs/superpowers/plans/2026-12-05-369-lastpass.md, "Rulings") — none is left out today.
//
// A new route adds its path to ROUTES (or ADMIN_ROUTES); the route manifest (lib/ui/lint/pages.ts) lists them all.

import { writeFileSync } from 'node:fs';
import AxeBuilder from '@axe-core/playwright';
import type { Page, TestInfo } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import type { Learner } from '../support/fixtures';
import { PHONE } from '../support/layout';
import { addBook, addCards } from '../support/study';
import { signInPage, type Api } from '../support/api';
import { ADMIN } from '../support/build';

/** The WCAG levels axe checks. */
const TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'];

const WIDTHS = {
	phone: { viewport: PHONE, isMobile: true, hasTouch: true },
	desktop: { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false }
} as const;

type Scheme = 'light' | 'dark';
interface Theme {
	id: string;
	scheme: Scheme;
}
const DAY: Theme = { id: 'qinqin-day', scheme: 'light' };
const NIGHT: Theme = { id: 'qinqin-night', scheme: 'dark' };
/** The other house themes (server/internal/themes/builtin/qinqin): the core screens only. */
const HOUSE: Theme[] = [
	{ id: 'qinqin-deep', scheme: 'dark' },
	{ id: 'qinqin-contrast-light', scheme: 'light' },
	{ id: 'qinqin-contrast-dark', scheme: 'dark' }
];

/** The ids a route needs, made once per test. */
interface Ids {
	entry: number;
	book: number;
	group: number;
	me: number;
	other: number;
}

/** Every learner route (src/routes), with the sub-views of the catch-all pages and every Settings screen. */
const ROUTES = (ids: Ids): string[] => [
	'/',
	'/setup',
	'/study',
	'/study/advanced',
	'/study/scheduling',
	'/flashcards',
	'/flashcards/cards',
	'/flashcards/ready',
	'/flashcards/shared',
	'/flashcards/anki',
	'/flashcards/deck/general',
	'/flashcards/deck/general/settings',
	'/courses',
	'/courses/e2e-zh-course',
	'/grammar',
	'/grammar/review',
	'/scripts',
	'/practice',
	'/practice/tone-pairs',
	'/practice/translation/new',
	'/notebook',
	'/plan',
	'/reader',
	'/reader/import',
	'/reader/video',
	'/reader/sources',
	`/reader/book/${ids.book}/0`,
	'/journal',
	'/journal/new',
	'/journal/talk',
	'/journal/settings',
	'/shared-journal',
	'/search',
	`/search?q=${encodeURIComponent('学校')}`,
	'/search/draw',
	'/search/photo',
	'/search/parts',
	'/lookups',
	`/entry/${ids.entry}`,
	`/entry/${ids.entry}/stats`,
	'/corrections',
	'/stats',
	'/stats/week',
	'/stats/goals',
	'/stats/milestones',
	'/stats/characters',
	'/stats/forecast',
	'/community',
	'/community?tab=shared',
	'/community/add-friend',
	'/community/sharing',
	'/friends',
	'/groups',
	`/groups/${ids.group}`,
	`/groups/${ids.group}/activity`,
	`/groups/${ids.group}/feed`,
	`/groups/${ids.group}/class`,
	// The learner is the group's admin: its admin pages and tools.
	`/groups/${ids.group}/admin`,
	`/groups/${ids.group}/manage`,
	`/groups/${ids.group}/invites`,
	...['announcements', 'permissions', 'defaults', 'dictionaries', 'reports', 'corrections'].map(
		(t) => `/groups/${ids.group}/admin/${t}`
	),
	'/challenges',
	'/challenges/999999',
	'/assignments',
	'/announcements',
	'/notifications',
	'/profile',
	'/profile/edit',
	'/profile/privacy',
	'/profile/preview?as=friend',
	`/people/${ids.other}`,
	'/sources',
	'/settings',
	...SETTINGS_SCREENS.map((s) => `/settings?tab=${s}`),
	'/settings/themes',
	'/account/two-factor-setup',
	// A route that does not exist: the not-found state.
	'/flashcards/deck/general/word/999999999'
];

/** The learner's Settings screens (lib/settings/tabs.ts). */
const SETTINGS_SCREENS = [
	'account',
	'password',
	'twostep',
	'tokens',
	'signin',
	'files',
	'yourdata',
	'privacy',
	'study',
	'known',
	'timeoff',
	'scheduling',
	'studymore',
	'display',
	'aids',
	'sound',
	'features',
	'ai',
	'appearance',
	'access',
	'layout',
	'notifications',
	'keyboard',
	'workspaces',
	'data',
	'dictionary-add',
	'about'
];

/** The admin area (lib/admin/sections.ts), as the administrator. */
const ADMIN_ROUTES = (ids: Ids): string[] => [
	'/settings?tab=admin',
	...[
		'dashboard',
		'audit',
		'users',
		'user-new',
		'overview',
		'roles',
		'groups',
		'signups',
		'security',
		'signin',
		'email',
		'backup',
		'updates',
		'health',
		'defaults',
		'storage',
		'reports',
		'announcements',
		'inactivity',
		'languages',
		'ai',
		'speech',
		'packs'
	].map((s) => `/settings?tab=admin&section=${s}`),
	`/settings?tab=admin&section=user&id=${ids.me}`
];

/** The pages a signed-out visitor sees. */
const PUBLIC_ROUTES = ['/login', '/register', '/reset', '/email-change'];

/** The core screens checked in the other house themes. */
const CORE = (ids: Ids): string[] => [
	'/',
	'/study',
	'/flashcards',
	'/reader',
	`/search?q=${encodeURIComponent('学校')}`,
	`/entry/${ids.entry}`,
	'/journal',
	'/stats',
	'/community',
	'/settings?tab=appearance',
	'/login'
];

async function useTheme(api: Api, t: Theme): Promise<void> {
	await api.call('PUT', '/api/rows/appearance', {
		version: 1,
		mode: t.scheme,
		[t.scheme]: { theme: t.id, accent: null }
	});
}

/** One line per serious or critical violation: the rule, the route and the first nodes. */
type Finding = string;

async function audit(page: Page, path: string, scheme: Scheme | null): Promise<Finding[]> {
	await page.goto(path);
	await expect(page.locator('#main-content, main').first()).toBeVisible();
	if (scheme) await expect(page.locator('html')).toHaveAttribute('data-scheme', scheme);
	await page.waitForLoadState('networkidle');
	// The loading lines leave once the content is there (a page that never settles fails here).
	await expect(page.locator('.skeleton[aria-busy="true"]')).toHaveCount(0);
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	const found: Finding[] = [];
	// Every page, whatever state it is in, has one visible title the outline starts at (WCAG 1.3.1, 2.4.6).
	if ((await page.locator('h1:visible').count()) === 0) found.push(`${path} [serious] page-has-h1: no visible h1`);
	// Bars fixed or sticky over the page (the phone's bottom bar, a screen's action bar at the bottom): a target the page
	// has scrolled under one is not a small target (Ruling 5 of the plan). For the check they sit in the flow; their own
	// targets are checked there. Dialogs and sheets stay as they are.
	await page.evaluate(() => {
		for (const el of document.querySelectorAll<HTMLElement>('body *')) {
			if (el.closest('dialog, [role="dialog"]')) continue;
			if (['fixed', 'sticky'].includes(getComputedStyle(el).position)) el.style.position = 'static';
		}
	});
	const result = await new AxeBuilder({ page }).withTags(TAGS).analyze();
	return found.concat(
		result.violations
			.filter((v) => v.impact === 'serious' || v.impact === 'critical')
			.map(
				(v) =>
					`${path} [${v.impact}] ${v.id}: ${v.nodes
						.slice(0, 4)
						.map((n) => n.target.join(' '))
						.join(' | ')}${v.nodes.length > 4 ? ` (+${v.nodes.length - 4})` : ''}`
			)
	);
}

async function auditAll(page: Page, paths: string[], scheme: Scheme | null, info: TestInfo): Promise<void> {
	const all: Finding[] = [];
	for (const path of paths) {
		await test.step(path, async () => {
			all.push(...(await audit(page, path, scheme)));
		});
	}
	// The whole list as a file (the failure message shortens long arrays).
	const file = info.outputPath('axe.txt');
	writeFileSync(file, `${all.join('\n')}\n`);
	await info.attach('axe', { path: file, contentType: 'text/plain' });
	expect(all, 'serious or critical axe violations').toEqual([]);
}

/** The data the routes show: cards, a book, a group the learner is in (as a group admin), a second person. */
async function seed(learner: Learner, admin: Api): Promise<Ids> {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'reverse', written: '学校' },
		{ kind: 'vocab', written: '水' }
	]);
	const book = await addBook(learner, 'ja', '学校の本', ['私は学校に行きます。', '水を飲みます。']);
	const entry = await learner.entryId('ja', '学校');
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: `axe ${learner.username}`,
		description: 'A group for the axe checks.'
	});
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	const adminMe = await admin.get<{ id: number }>('/api/auth/me');
	return { entry, book, group: group.id, me: adminMe.id, other: adminMe.id };
}

test.describe.configure({ mode: 'parallel', timeout: 600_000 });
test.use({ reducedMotion: 'reduce' });

for (const width of ['phone', 'desktop'] as const) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);

		test(`every learner route in qinqin Day (${width})`, async ({ page, learner, admin }, info) => {
			const ids = await seed(learner, admin);
			await page.addInitScript(
				(id) => localStorage.setItem('qinqin.workspace', String(id)),
				learner.workspaces.ja
			);
			await useTheme(learner.api, DAY);
			await auditAll(page, ROUTES(ids), 'light', info);
		});

		test(`the admin area in qinqin Day (${width})`, async ({ page, learner, admin }, info) => {
			const ids = await seed(learner, admin);
			await useTheme(admin, DAY);
			await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
			await auditAll(page, ADMIN_ROUTES(ids), 'light', info);
		});
	});
}

test.describe('phone, other themes', () => {
	test.use(WIDTHS.phone);

	test('every learner route in qinqin Night', async ({ page, learner, admin }, info) => {
		const ids = await seed(learner, admin);
		await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
		await useTheme(learner.api, NIGHT);
		await auditAll(page, ROUTES(ids), 'dark', info);
	});

	test('the admin area in qinqin Night', async ({ page, learner, admin }, info) => {
		const ids = await seed(learner, admin);
		await useTheme(admin, NIGHT);
		await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
		await auditAll(page, ADMIN_ROUTES(ids), 'dark', info);
		await useTheme(admin, DAY);
	});

	for (const t of HOUSE) {
		test(`the core screens in ${t.id}`, async ({ page, learner, admin }, info) => {
			const ids = await seed(learner, admin);
			await page.addInitScript(
				(id) => localStorage.setItem('qinqin.workspace', String(id)),
				learner.workspaces.ja
			);
			await useTheme(learner.api, t);
			await auditAll(
				page,
				CORE(ids).filter((p) => p !== '/login'),
				t.scheme,
				info
			);
		});
	}
});

test.describe('signed out', () => {
	test.use({ signedIn: false });
	for (const width of ['phone', 'desktop'] as const) {
		test(`the sign-in pages (${width})`, async ({ page }, info) => {
			await page.setViewportSize(WIDTHS[width].viewport);
			await auditAll(page, PUBLIC_ROUTES, null, info);
		});
	}
});
