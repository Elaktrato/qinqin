// The README gallery (owner decision 2026-12-07): the 13 screens of README.md's "## Screenshots" in the house theme,
// qinqin Night with its default accent (cyan), written as PNGs to an output folder with page.screenshot. Nothing is
// compared: the images are the product. The Playwright project `readme` (playwright.config.ts) exists only with
// QINQIN_E2E_README=1, so `npm run e2e` and CI's e2e job never run it; the render-screenshots workflow does
// (docs/wiki/Development.md, "Rendering screenshots in CI").
//
// Stable the way the screenshot baselines are (e2e/screenshots/baselines.spec.ts): one learner per worker with a
// fixed name, the theme set through the appearance row, the page clock started at a fixed instant and every seeded
// date counted back from it, Math.random seeded, reduced motion, no service worker, the web font awaited; at capture
// animations are stopped, the caret hidden and the CJK fallback fonts pinned (screenshots/capture.css).
//
// Demo data only: the fixture packs, a few hand-written demo words with levels (fixtures/readme, CC0), the opening
// of Lu Xun's 故乡 (public domain), a made-up learner and the fake AI's journal review.

import { mkdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { Api, login, sessionState, ulid } from '../support/api';
import { fixtureReadme, webRoot } from '../support/build';
import { test as base, expect, seedRandom, type Learner } from '../support/fixtures';
import { centreOf, pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook, settled } from '../support/study';

/** The instant every page's clock starts at, as in the baselines (a Tuesday morning in UTC, the suite's time zone). */
const NOW = new Date('2026-12-01T09:30:00Z').getTime();
const DAY = 86_400_000;
const SEED = 402;
const THEME = { id: 'qinqin-night', scheme: 'dark' } as const;

/** Where the PNGs go: QINQIN_README_OUT, or e2e/readme-output (git-ignored). */
const OUT = process.env.QINQIN_README_OUT || join(webRoot, 'e2e', 'readme-output');
const CAPTURE_CSS = readFileSync(join(webRoot, 'e2e', 'screenshots', 'capture.css'), 'utf8');

/** The sizes of today's gallery: desktop 1440 and 1024, the 360 px phone. */
const desktop = (width: number, height: number) => ({ viewport: { width, height }, isMobile: false, hasTouch: false });
const phone = (height: number) => ({ viewport: { width: 360, height }, isMobile: true, hasTouch: true });

/** The opening of 故乡 (Lu Xun, 1921; public domain). */
const HOMETOWN = [
	'我冒了严寒，回到相隔二千余里，别了二十余年的故乡去。',
	'时候既然是深冬；渐近故乡时，天气又阴晦了，冷风吹进船舱中，呜呜的响，从篷隙向外一望，苍黄的天底下，远近横着几个萧索的荒村，没有一些活气。我的心禁不住悲凉起来了。',
	'阿！这不是我二十年来时时记得的故乡？',
	'我所记得的故乡全不如此。我的故乡好得多了。但要我记起他的美丽，说出他的佳处来，却又没有影像，没有言辞了。仿佛也就如此。于是我自己解释说：故乡本也如此，——虽然没有进步，也未必有如我所感的悲凉，这只是我自己心情的改变罢了，因为我这次回乡，本没有什么好心绪。',
	'我这次是专为了别他而来的。我们多年聚族而居的老屋，已经公同卖给别姓了，交屋的期限，只在本年，所以必须赶在正月初一以前，永别了熟识的老屋，而且远离了熟识的故乡，搬家到我在谋食的异地去。'
];

/** Words studied for months, and 好, the one new card the session shows. */
const STUDIED = ['你好', '学习', '中国', '鸡', '喝', '严寒', '故乡', '天气', '美丽', '心情', '深冬'];
const NEW_CARD = '好';

/** Three journal entries; the newest is reviewed by the fake AI (one mistake per sentence). */
const JOURNAL = [
	{ daysAgo: 21, title: '第一次做饺子', text: '今天我第一次做饺子。饺子不太好看，可是很好吃。' },
	{ daysAgo: 17, title: '我的新工作', text: '我开始了新的工作。同事们都很友好，我很高兴。' },
	{
		daysAgo: 15,
		title: '周末去爬山',
		text: '上个周末我和朋友们去爬山了。天气很好，但是山很高，我们爬了三个小时才到了山顶。在山顶上我们看见了一个很漂亮的风景。下山的时候，我的朋友把脚扭伤了，所以我们走得很慢。'
	}
];

interface Demo extends Learner {
	bookId: number;
	journalId: string;
}

/** A small deterministic generator: the same history on every run. */
function generator(seed: number): () => number {
	let a = seed >>> 0;
	return () => {
		a = (Math.imul(a, 1664525) + 1013904223) >>> 0;
		return a / 4294967296;
	};
}

/**
 * The demo history, every date counted back from NOW: a dozen words studied over thirteen weeks (each last
 * reviewed one to three days ago, so none is due), 好 as the one new card, reading time on most days, three
 * journal entries and the fake AI's review of the newest.
 */
async function seedDemo(learner: Learner): Promise<Demo> {
	const ws = learner.workspaces.zh;
	const random = generator(SEED);
	const bookId = await addBook(learner, 'zh', '故乡', HOMETOWN);

	const events: unknown[] = [];
	const event = (ts: number, type: string, payload: unknown) =>
		events.push({ id: ulid(ts), workspaceId: ws, device: 'readme', ts: new Date(ts).toISOString(), type, payload });

	const cards = [];
	const stamp = new Date(NOW).toISOString();
	for (const [i, written] of [...STUDIED, NEW_CARD].entries()) {
		const entryId = await learner.entryId('zh', written);
		const id = `c-vocab-${entryId}`;
		const isNew = written === NEW_CARD;
		const start = 90 - i * 3;
		cards.push({
			workspaceId: ws,
			id,
			kind: 'vocab',
			entryId,
			written,
			entryKind: null,
			sentenceId: null,
			skipKinds: [],
			deckIds: ['general'],
			createdAt: new Date(NOW - (isNew ? 2 : start + 1) * DAY + i * 1000).toISOString(),
			extra: {},
			updatedAt: stamp,
			deletedAt: null
		});
		if (isNew) continue;
		// Spaced reviews from the start, then a last one one to three days ago: well learnt, not due today.
		const days = [start, start - 2, start - 6, start - 14, start - 30, start - 55].filter((d) => d > 3);
		days.push(1 + (i % 3));
		for (const [k, d] of days.entries()) {
			const ts = NOW - d * DAY - 3600_000 - Math.floor(random() * 8 * 3600_000);
			event(ts, 'review', { cardId: id, mode: 'vocab', grade: k === days.length - 1 ? 4 : 3 });
		}
	}
	// Reading time on most of the last thirteen weeks' days.
	for (let d = 90; d >= 1; d--) {
		if (random() < 0.3) continue;
		event(NOW - d * DAY + 8 * 3600_000, 'read', { bookId, seconds: 300 + Math.floor(random() * 1500) });
	}
	await learner.api.post('/api/sync/push', { cards, events });
	await settled(learner, ws, cards.map((c) => c.id), false);

	// The fake AI provider (QINQIN_AI_PROVIDER=fake) never calls out; the key is the suite's made-up test key.
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e01' });
	let journalId = '';
	for (const [i, entry] of JOURNAL.entries()) {
		const ts = NOW - entry.daysAgo * DAY + i;
		journalId = ulid(ts);
		const date = new Date(ts).toISOString().slice(0, 10);
		await learner.api.call('PUT', `/api/journal/entries/${journalId}?workspace=${ws}`, { date, title: entry.title, text: entry.text, source: 'typed' });
	}
	await learner.api.post('/api/journal/review', { workspaceId: ws, entryId: journalId });
	return { ...learner, bookId, journalId };
}

/** One learner per worker, always called `mei`, with the demo history; the server also holds fixtures/readme. */
const test = base.extend<{}, { server: RunningServer; demo: Demo }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `readme-w${workerInfo.workerIndex}`, { seed: fixtureReadme });
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	],
	demo: [
		async ({ server, admin }, use) => {
			const username = 'mei';
			const password = 'readme-Passw0rd!';
			await admin.post('/api/auth/register', { username, password });
			const api = new Api(server.url, await login(server.url, username, password));
			const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
			const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
			const entryId = async (language: string, written: string) => {
				const hits = await api.get<{ id: number; written: string }[]>(`/api/search?q=${encodeURIComponent(written)}&lang=${language}`);
				const hit = hits.find((h) => h.written === written);
				if (!hit) throw new Error(`no ${language} entry ${written} in the packs`);
				return hit.id;
			};
			const browserState = await sessionState(server.url, username, password);
			// qinqin Night in the dark slot, accent null: the theme's own default, cyan.
			await api.call('PUT', '/api/rows/appearance', { version: 1, mode: THEME.scheme, [THEME.scheme]: { theme: THEME.id, accent: null } });
			await use(await seedDemo({ username, password, api, workspaces, entryId, browserState }));
		},
		{ scope: 'worker', timeout: 120_000 }
	],
	learner: async ({ demo }, use) => {
		await use(demo);
	}
});

// The dark scheme also for the signed-out sign-in page, which follows the device until someone signs in.
test.use({ colorScheme: THEME.scheme, reducedMotion: 'reduce' });

/** The phone's navigation for this shot: the bottom bar (the default), or the side menu for the drawer. */
async function usePhoneNavigation(learner: Learner, mode: 'bar' | 'drawer'): Promise<void> {
	await learner.api.call('PUT', '/api/rows/nav-layout', { version: 1, phone: mode, bar: ['study', 'reader', 'search', 'stats', 'community'] });
}

/** The navigation row, the page's clock, random numbers and workspace (Chinese), before the first navigation. */
async function prepare(page: Page, learner: Learner, mode: 'bar' | 'drawer' = 'bar'): Promise<void> {
	await usePhoneNavigation(learner, mode);
	await page.clock.setSystemTime(new Date(NOW));
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
}

/** Waits for the theme, the network and the fonts, then writes `<name>-qinqin-night.png`. */
async function capture(page: Page, name: string): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', THEME.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	mkdirSync(OUT, { recursive: true });
	await page.screenshot({
		path: join(OUT, `${name}-${THEME.id}.png`),
		animations: 'disabled',
		caret: 'hide',
		scale: 'css',
		style: CAPTURE_CSS
	});
}

const heading = (page: Page) => page.getByRole('heading', { level: 1 }).first();

test.describe('1440', () => {
	test.use(desktop(1440, 1000));

	test('home: the garden heatmap, activity by type, the daily goal and the week', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'home-1440');
	});

	test('session: a flashcard after the answer, with the four grades and their intervals', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/study');
		await page.getByRole('dialog', { name: 'Study' }).getByRole('button', { name: /^Start · / }).click();
		await expect(page).toHaveURL(/\/study\/session$/);
		await expect(page.getByRole('article', { name: /^Recognise card$/ })).toContainText(NEW_CARD);
		await page.getByRole('button', { name: 'Show answer' }).click();
		await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
		await capture(page, 'session-1440');
	});

	test('reader: a word of 故乡 with its lookup popup', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/reader/book/${(learner as Demo).bookId}/0`);
		const paragraph = page.getByText(HOMETOWN[0]);
		await expect(paragraph).toBeVisible();
		await pointAt(page, paragraph, '严');
		await expect(page.getByRole('dialog', { name: /严寒/ })).toContainText('severe cold');
		await capture(page, 'reader-1440');
	});

	test('journal: an entry reviewed, the corrections in the right margin', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/journal/e/${(learner as Demo).journalId}`);
		await expect(page.getByRole('complementary')).toContainText(/\d+ mistakes?/);
		await capture(page, 'journal-1440');
	});

	test('search: the results with the selected entry beside them', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/search?q=${encodeURIComponent('学习')}`);
		await expect(page.getByRole('list', { name: 'Words' }).getByRole('link', { name: /学习/ })).toBeVisible();
		await expect(page.getByRole('heading', { level: 2, name: '学习' })).toBeVisible();
		await capture(page, 'search-entry-1440');
	});

	test('stats overview: the numbers and the activity widgets', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-overview-1440');
	});
});

test.describe('1024 × 1000', () => {
	test.use(desktop(1024, 1000));

	test('stats characters: the mastery map with the level filter', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats/characters');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-characters-1024');
	});
});

test.describe('1024 × 900', () => {
	test.use(desktop(1024, 900));

	test('decks: the overall numbers and the deck list', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/flashcards');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'decks-1024');
	});
});

test.describe('360 × 900', () => {
	test.use(phone(900));

	test('reader sheet: the lookup as a phone bottom sheet', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/reader/book/${(learner as Demo).bookId}/0`);
		const paragraph = page.getByText(HOMETOWN[0]);
		await expect(paragraph).toBeVisible();
		const word = await centreOf(paragraph, '严');
		const box = await paragraph.boundingBox();
		expect(box, 'the paragraph is rendered').not.toBeNull();
		await paragraph.tap({ position: { x: word.x - box!.x, y: word.y - box!.y } });
		await expect(page.getByRole('dialog', { name: /严寒/ })).toContainText('severe cold');
		await capture(page, 'reader-sheet-360');
	});

	test('drawer: the side menu open', async ({ page, learner }) => {
		await prepare(page, learner, 'drawer');
		await page.goto('/');
		await expect(heading(page)).toBeAttached();
		await page.getByRole('button', { name: 'Open menu' }).click();
		await expect(page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Home' })).toBeVisible();
		await capture(page, 'drawer-360');
	});

	test('settings: Appearance on a phone, the qinqin themes first', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/settings?tab=appearance');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'settings-appearance-360');
	});

	test.describe('signed out', () => {
		test.use({ signedIn: false });

		test('sign in: the sign-in page', async ({ page, learner }) => {
			await prepare(page, learner);
			await page.goto('/login');
			await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
			await capture(page, 'sign-in-360');
		});
	});
});

test.describe('360 × 1200', () => {
	test.use(phone(1200));

	test('stats week: four numbers and the paired daily bars', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats/week');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-week-360');
	});
});
