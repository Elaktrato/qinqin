// No page scrolls sideways on a phone (#296): every main page, every
// Settings tab and every Admin section at 360 × 740, as a learner with
// cards and a book (and as the administrator for Data and Admin), and the
// Data tab with a pack whose id, attribution and package line are 120
// characters without a space. A planted overflow fails the guard, so the
// guard cannot pass vacuously. A new screen adds its path here
// (docs/wiki/Development.md, "Phone width"). The entry page and Sources with a
// Yomitan dictionary's structured content are checked in yomitan.spec.ts, on
// its own server (#299).

import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { Page } from '@playwright/test';
import { expect, test, type Learner } from '../support/fixtures';
import {
	PHONE,
	expectNoSidewaysScroll,
	expectNoWrappedActions,
	sidewaysOverflow,
	wrappedActions
} from '../support/layout';
import { addBook, addBookChapters, addCards, putRow } from '../support/study';
import { ulid, signInPage } from '../support/api';
import { interfaceLang, msg, msgPattern, startButton } from '../support/messages';
import { fakeVoice } from '../support/voice';
import { ADMIN } from '../support/build';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });
// Many pages per test: a longer hang backstop than the suite's 60 s.
test.describe.configure({ timeout: 120_000 });

/** The learner's Settings screens (lib/settings/tabs.ts SETTINGS_SCREENS; Admin is the administrator's; the dictionary page needs an id). */
const LEARNER_TABS = [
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
/** The admin area's pages (ADMIN_SECTIONS in lib/admin/sections.ts, #367; '' is the home; user needs an id). */
const ADMIN_SECTIONS = [
	'',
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
	'speech'
];

/** A run of 120 characters with no break opportunity. */
const LONG = 'x'.repeat(120);

/** Opens a path and waits until it has its heading and the network is quiet. */
async function open(page: Page, path: string): Promise<void> {
	await page.goto(path);
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	// The chromium-de/-es/-ja/-zh projects (playwright.config.ts) run this spec in a translated interface: the page must be in
	// that language, so a check of an English page cannot pass for it.
	await expect(page.locator('html')).toHaveAttribute('lang', interfaceLang());
	await page.waitForLoadState('networkidle');
}

async function check(page: Page, path: string): Promise<void> {
	await test.step(path, async () => {
		await open(page, path);
		await expectNoSidewaysScroll(page, path);
		// No short action label breaks across lines (#489).
		await expectNoWrappedActions(page, path);
	});
}

type MainIds = { bookId: number; entry: number; verticalBook: number };

/** The cards and books the main pages are checked with (fresh for every group). */
async function seedMainPages(learner: Learner): Promise<MainIds> {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'reverse', written: '学校' },
		{ kind: 'vocab', written: '水' }
	]);
	await addCards(learner, 'zh', [{ kind: 'vocab', written: '你好', reviewedDaysAgo: 2 }]);
	const bookId = await addBook(learner, 'ja', '学校の本', ['私は学校に行きます。', '水を飲みます。']);
	const entry = await learner.entryId('ja', '学校');
	// Japanese vertical text (#150): the column scrolls sideways inside the page, the page never does.
	const verticalBook = await addBookChapters(
		learner,
		'ja',
		'縦の本',
		[Array.from({ length: 20 }, (_, i) => `第${i + 1}章、私は学校に行きます。ABC 2026年。`)],
		{ rtl: true }
	);

	return { bookId, entry, verticalBook };
}

// Every main page, in groups: one test per group, so each group has its own time budget (one test for all of them
// outgrew 120 s on a busy runner). The pages and the checks are the same as when they were one test.
const MAIN_PAGE_GROUPS: [string, (ids: MainIds, learner: Learner) => string[]][] = [
	[
		'home, setup, decks and study',
		(_ids, learner) => [
			'/',
			// Setup (#368): step 1 (the language tiles and the app language), step 4 (the study goals) and step 5 (the
			// look: the theme tiles).
			'/setup',
			`/setup?step=4&ws=${learner.workspaces.zh}`,
			`/setup?step=5&ws=${learner.workspaces.zh}`,
			'/flashcards',
			'/flashcards/cards',
			// Ready-made decks (#360).
			'/flashcards/ready',
			// Shared decks (#142): the browse list, the deck file import and the publish link.
			'/flashcards/shared',
			// The Anki import (#60).
			'/flashcards/anki',
			'/study',
			'/study/scheduling',
			'/study/advanced'
		]
	],
	[
		'Read, search and the dictionary',
		({ bookId, entry, verticalBook }) => [
			'/reader',
			`/reader/book/${bookId}/0`,
			// A saved sentence's link (#280): the reader opened at a word.
			`/reader/book/${bookId}/0?at=1:0-1`,
			`/reader/book/${verticalBook}/0`,
			'/reader/sources',
			'/search',
			`/search?q=${encodeURIComponent('学校')}`,
			// The handwriting lookup (#70): the pad and, without a strokes pack on the e2e server, the no-data note.
			'/search/draw',
			// Look up from a photo (#467): the page before a photo is chosen.
			'/search/photo',
			`/entry/${entry}`,
			// Your dictionary correction suggestions (#333).
			'/corrections',
			'/lookups'
		]
	],
	[
		'journal, grammar, notebook and plan',
		() => ['/journal', '/grammar', '/grammar/review', '/notebook', '/notebook/practise', '/plan']
	],
	[
		'Community, profiles and the inbox',
		() => [
			// The Community place (#356).
			'/community',
			'/groups',
			'/friends',
			// The Community place's tabs and profiles (#364).
			'/community?tab=shared',
			'/community/add-friend',
			'/community/sharing',
			'/profile',
			'/profile/edit',
			'/profile/privacy',
			'/profile/preview?as=friend',
			// The inbox (#365).
			'/notifications',
			'/challenges',
			'/shared-journal',
			'/announcements',
			'/assignments'
		]
	],
	[
		'scripts and practice',
		() => [
			'/scripts',
			'/practice',
			'/practice/conjugation',
			'/practice/measure-words',
			'/practice/counters',
			'/practice/counter-readings',
			'/practice/look-alikes',
			'/practice/translation/new'
		]
	],
	[
		'Progress, courses and sources',
		() => [
			'/stats',
			'/stats/week',
			'/stats/goals',
			'/stats/milestones',
			'/stats/characters',
			'/stats/forecast',
			'/courses',
			'/courses/e2e-zh-course',
			'/courses/play/e2e-zh-course/first/words-1',
			'/courses/play/e2e-zh-course/first/test',
			'/courses/play/e2e-zh-course/section/level-1/exam',
			'/courses/play/e2e-zh-course/section/level-1/placement',
			'/sources'
		]
	],
	[
		'Settings',
		() => [
			'/account/password',
			...LEARNER_TABS.map((tab) => `/settings?tab=${tab}`),
			// The theme editor (#311): the preview on top, the controls below.
			'/settings/themes'
		]
	]
];

for (const [name, pagesOf] of MAIN_PAGE_GROUPS) {
	test(`every main page fits a 360 px phone: ${name}`, async ({ page, learner }) => {
		const ids = await seedMainPages(learner);
		for (const path of pagesOf(ids, learner)) await check(page, path);
	});
}

test('the search in your own texts fits a 360 px phone: a long title, a long snippet, the filter (#308)', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.ja;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	const long = '長い長い長い文章'.repeat(20);
	await learner.api.call('PUT', `/api/journal/entries/p1?workspace=${ws}`, {
		date: '2026-11-30',
		title: `${LONG}題名`,
		text: `${long}学校に行きます。${long}`,
		source: 'typed'
	});
	await addBook(learner, 'ja', `${LONG}の本`, [`${long}学校${long}`]);
	// Your own texts are the Dictionary's My notes tab (#361).
	const path = `/search?q=${encodeURIComponent('学校')}&kind=notes`;
	await check(page, path);
	await expect(page.getByTestId('own-results').locator('mark').first()).toBeVisible();
	await expectNoSidewaysScroll(page, `${path} own results`);
});

test('a character origin fits a 360 px phone: a long gloss and a long word in its text (#230)', async ({
	page,
	learner
}) => {
	const id = await learner.entryId('zh', '好');
	const path = `/entry/${id}`;
	await check(page, path);
	const origin = page.getByTestId('origin');
	await expect(origin).toBeVisible();
	await expect(origin.getByRole('link', { name: 'Wiktionary' })).toHaveAttribute(
		'href',
		'https://en.wiktionary.org/wiki/%E5%A5%BD#Chinese'
	);
	await expectNoSidewaysScroll(page, `${path} origin`);
});

test("the readings table in the entry header fits a 360 px phone: a character's on row and a word's pinyin row", async ({
	page,
	learner
}) => {
	// One row per reading type, the label once in its row header (owner request 2026-12-08).
	const table = () => page.getByRole('table', { name: msg('entry.readings.title'), exact: true });
	const kanji = `/entry/${await learner.entryId('ja', '学')}`;
	await check(page, kanji);
	await expect(table().getByRole('rowheader', { name: msg('entry.reading.on'), exact: true })).toHaveCount(1);
	await expect(table()).toContainText('ガク');
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	const word = `/entry/${await learner.entryId('zh', '你好')}`;
	await check(page, word);
	await expect(table().getByRole('rowheader', { name: msg('entry.reading.pinyin'), exact: true })).toHaveCount(1);
	await expect(table()).toContainText('nǐ hǎo');
});

test('the tone-pair drill fits a 360 px phone (#180)', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	// One answer, so the grid shows a weak pair and the weakest round has an item.
	await learner.api.post('/api/events/batch', {
		events: [
			{
				id: ulid(Date.now()),
				workspaceId: learner.workspaces.zh,
				device: 'web',
				ts: new Date().toISOString(),
				type: 'drill.tone-pairs',
				payload: { item: '3-3', mode: 'mark', grade: 1 }
			}
		]
	});
	for (const path of ['/practice', '/practice/tone-pairs', '/practice/tone-pairs/weakest']) await check(page, path);
});

test('the text import fits a 360 px phone: each tab, the confirm step with a long title, the imported line (#69)', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await open(page, '/reader/import');
	for (const tab of ['reader.import.tab.file', 'reader.import.tab.url', 'reader.import.tab.paste']) {
		await page.getByRole('tab', { name: msg(tab) }).click();
		await expectNoSidewaysScroll(page, `/reader/import ${tab}`);
	}
	const long = 'とても長い題名の最初の行'.repeat(12);
	await page
		.getByLabel(msg('reader.import.textLabel'), { exact: true })
		.fill(`${long}\n第一章\n水を飲みます。\n第二章\n本を読みます。`);
	await page.getByRole('button', { name: msg('reader.import.next') }).click();
	const confirm = page.getByRole('region', { name: msg('reader.import.confirmHeading') });
	await expect(confirm.getByRole('button', { name: msg('reader.import.import') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/reader/import confirm');
	await confirm.getByRole('button', { name: msg('reader.import.import') }).click();
	await expect(page.getByRole('link', { name: msg('reader.import.read') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/reader/import imported');
});

test('Home and the roadmap with a course fit a 360 px phone: the start card, the widget, the graduation guide (#225)', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	// A fresh Chinese workspace: the start card and the widget.
	await check(page, '/');
	await expect(page.getByTestId('start-offer')).toBeVisible();
	await expect(page.getByTestId('course-widget')).toBeVisible();
	// The last exam passed: the course is done, the roadmap shows what comes next and Home says so.
	await learner.api.post('/api/events/batch', {
		events: [
			{
				id: ulid(Date.now()),
				workspaceId: learner.workspaces.zh,
				device: 'web',
				ts: new Date().toISOString(),
				type: 'course',
				payload: {
					kind: 'section-exam',
					course: 'e2e-zh-course',
					section: 'level-2',
					score: 3,
					total: 3,
					passed: true
				}
			}
		]
	});
	await check(page, '/courses');
	await expect(page.getByTestId('course-graduation')).toBeVisible();
	await check(page, '/');
	await expect(page.getByTestId('course-widget').getByText(msg('widgets.course.done'))).toBeVisible();
});

// The activity widget is a Home widget (lib/stats/manifest.ts, surfaces: home); Progress has no heatmap.
test("the activity widget's types are one row that scrolls sideways on Home (#487)", async ({ page, learner }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校', reviewedDaysAgo: 1 }]);
	for (const path of ['/']) {
		await test.step(path, async () => {
			await open(page, path);
			const bar = page.getByRole('toolbar', { name: msg('stats.activity.types') });
			const tabs = bar.getByRole('button');
			await expect(tabs.first()).toBeVisible();
			// Every type the server lists, on one line: all tabs share a top edge.
			const tops = await tabs.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().top)));
			expect(tops.length).toBeGreaterThan(5);
			expect(new Set(tops).size, `${path}: the types wrap onto ${new Set(tops).size} lines`).toBe(1);
			// The row is wider than the phone and scrolls inside itself; the page does not.
			const row = await bar.evaluate((el) => ({
				scroll: el.scrollWidth,
				client: el.clientWidth,
				overflow: getComputedStyle(el).overflowX
			}));
			expect(row.scroll).toBeGreaterThan(row.client);
			expect(row.overflow).toBe('auto');
			await expect(bar).toHaveAttribute('data-more-right', '');
			// The cue: a fade at the right edge only (a mask, from the --space-6 token).
			const fade = () =>
				bar.evaluate((el) => {
					const style = getComputedStyle(el);
					return {
						left: style.getPropertyValue('--fade-left').trim(),
						right: style.getPropertyValue('--fade-right').trim(),
						mask: style.maskImage
					};
				});
			expect(await fade()).toEqual({
				left: '0px',
				right: expect.stringMatching(/rem/),
				mask: expect.stringContaining('linear-gradient')
			});
			await expectNoSidewaysScroll(page, path);
			// One tab stop; End moves to the last type and brings it into view without scrolling the page.
			await tabs.first().focus();
			const pageY = await page.evaluate(() => window.scrollY);
			await page.keyboard.press('End');
			const last = tabs.last();
			await expect(last).toBeFocused();
			await expect
				.poll(() =>
					bar.evaluate((el) => {
						const r = el.getBoundingClientRect();
						const l = (el.lastElementChild as HTMLElement).getBoundingClientRect();
						return l.left >= r.left - 0.5 && l.right <= r.right + 0.5;
					})
				)
				.toBe(true);
			await expect(bar).toHaveAttribute('data-more-left', '');
			await expect(bar).not.toHaveAttribute('data-more-right');
			expect(await fade()).toMatchObject({ left: expect.stringMatching(/rem/), right: '0px' });
			expect(await page.evaluate(() => window.scrollY)).toBe(pageY);
			await expectNoSidewaysScroll(page, `${path} (scrolled to the end)`);
		});
	}
});

test('the mistake notebook with items fits a 360 px phone (#227)', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await addCards(learner, 'zh', [{ kind: 'vocab', written: '你好', reviewedDaysAgo: 2 }]);
	const entry = await learner.entryId('zh', '你好');
	const now = Date.now();
	const event = (n: number, type: string, payload: unknown) => ({
		id: ulid(now - n),
		workspaceId: learner.workspaces.zh,
		device: 'web',
		ts: new Date(now - n).toISOString(),
		type,
		payload
	});
	await learner.api.post('/api/events/batch', {
		events: [
			event(3000, 'review', { cardId: `c-vocab-${entry}`, mode: 'vocab', grade: 1 }),
			event(2000, 'drill.tone-pairs', { item: '2-2', mode: 'mark', grade: 1 }),
			event(1000, 'grammar', { point: `e2e:${LONG}`, mode: 'lesson', score: 1, total: 10 })
		]
	});
	for (const path of ['/notebook', '/notebook/practise']) await check(page, path);
});

test('a Read the sentence card and the entry page that makes one fit a 360 px phone (#184)', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 }]);
	const entry = await learner.entryId('ja', '水');
	// A long own sentence with a long translation: the card and the editor wrap, never scroll sideways.
	const own = await learner.api.post<{ id: number }>(`/api/entries/${entry}/sentences`, {
		hanzi: `私は毎朝${'冷たい'.repeat(12)}水を飲みます。`
	});
	await learner.api.call('PUT', `/api/entries/${entry}/sentences/${own.id}/translation`, { translation: LONG });
	const stamp = new Date().toISOString();
	await learner.api.post('/api/sync/push', {
		cards: [
			{
				workspaceId: learner.workspaces.ja,
				id: `c-read-${entry}`,
				kind: 'read',
				entryId: entry,
				written: null,
				entryKind: null,
				sentenceId: own.id,
				skipKinds: [],
				deckIds: ['general'],
				createdAt: stamp,
				extra: {},
				updatedAt: stamp,
				deletedAt: null
			}
		]
	});
	// A pull round ships rows of the second before it: wait until the card is in one (support/study.ts).
	await expect
		.poll(async () => {
			const pulled = await learner.api.get<{ collections: { cards: { id: string }[] } }>(
				`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${learner.workspaces.ja}`
			);
			return pulled.collections.cards.some((c) => c.id === `c-read-${entry}`);
		})
		.toBe(true);
	await check(page, `/entry/${entry}`);
	await test.step('/study/session with a Read the sentence card', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await page.getByRole('button', { name: msg('flashcards.read.showMeaning') }).click();
		await expect(page.getByText(LONG)).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (Read the sentence, back)');
	});
});

test('a listening card without a sound, its answer and the deck switches fit a 360 px phone (#135)', async ({
	page,
	learner
}) => {
	// The test browser has no voice and the server no audio pack: the card shows its longest state, the no-sound note.
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'listening', written: '水' }
		],
		['listening']
	);
	await check(page, '/flashcards/deck/general/settings');
	await test.step('/study/session with a listening card', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await expect(page.getByRole('button', { name: msg('flashcards.listening.skip') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (listening, no sound)');
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await expect(page.getByText('water')).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (listening, answer)');
	});
});

test('a dictation card, its marked answer and its settings fit a 360 px phone (#229)', async ({ page, learner }) => {
	// A stand-in voice, so the card shows its field; a wrong answer shows the longest answer, the character marks.
	await fakeVoice(page, true);
	await addCards(
		learner,
		'ja',
		[
			{ kind: 'vocab', written: '水', reviewedDaysAgo: 3 },
			{ kind: 'dictation', written: '水' }
		],
		['dictation']
	);
	await test.step('/study/session with a dictation card', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		const field = page.getByRole('textbox', { name: msg('flashcards.dictation.field') });
		await expect(field).toBeVisible();
		await expect(page.getByRole('button', { name: msg('flashcards.dictation.slower') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (dictation, front)');
		await field.fill('氷水');
		await field.press('Enter');
		await expect(page.getByTestId('dictation-marks')).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (dictation, marked answer)');
	});
	await test.step('Settings > More study options > Dictation', async () => {
		await open(page, '/settings?tab=studymore');
		await expect(page.getByRole('heading', { name: msg('settings.dictation.title') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/settings studymore (dictation)');
	});
});

test('a suspended word fits a 360 px phone: the entry page, the decks, the card browser, its export dialog and Back in a session (#302, #305, #141)', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '水' },
		{ kind: 'vocab', written: '私' }
	]);
	const entry = await learner.entryId('ja', '学校');
	await open(page, `/entry/${entry}`);
	await page.getByRole('button', { name: msg('entry.study.suspendLabel') }).click();
	await expect(page.getByRole('button', { name: msg('entry.study.unsuspend') })).toBeVisible();
	await expectNoSidewaysScroll(page, `/entry/${entry} (suspended)`);
	for (const path of ['/flashcards', '/flashcards/deck/general', `/flashcards/deck/general/word/${entry}`, '/stats'])
		await check(page, path);
	await test.step('/flashcards/cards: the filter sheet, a selection with its bulk bar, the card panel', async () => {
		await open(page, '/flashcards/cards');
		await page.getByRole('button', { name: msg('flashcards.browse.filters'), exact: true }).click();
		await expect(page.getByRole('dialog', { name: msg('flashcards.browse.filters') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/flashcards/cards (filters)');
		await page.keyboard.press('Escape');
		await page.getByRole('button', { name: msg('flashcards.browse.select'), exact: true }).click();
		await page.getByLabel(msg('flashcards.browse.selectRow', { word: '学校' })).check();
		await expect(page.getByRole('button', { name: msg('entry.cards.unsuspend'), exact: true })).toBeVisible();
		await expectNoSidewaysScroll(page, '/flashcards/cards (selection)');
		await page.getByRole('button', { name: msg('flashcards.browse.endSelection') }).click();
		await page.getByRole('button', { name: '学校' }).click();
		await expect(page.getByRole('dialog', { name: '学校' })).toBeVisible();
		await expectNoSidewaysScroll(page, '/flashcards/cards (card panel)');
		await page.keyboard.press('Escape');
		// The export dialog (#141) with the Anki choice and its notes.
		await page.getByRole('button', { name: msg('flashcards.browse.export.open') }).click();
		const exportDialog = page.getByRole('dialog', { name: msg('flashcards.browse.export.title', { count: 3 }) });
		await exportDialog
			.getByRole('radio', { name: new RegExp(msg('flashcards.browse.export.apkg').replace(/[().]/g, '\\$&')) })
			.click();
		await exportDialog
			.getByRole('switch', { name: new RegExp(msg('flashcards.browse.export.scheduling')) })
			.click();
		await expectNoSidewaysScroll(page, '/flashcards/cards (export dialog)');
		await page.keyboard.press('Escape');
	});
	await test.step('/study/session with the card menu, Suspend and Back on a suspended card', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await page.getByRole('button', { name: msg('study.menu.open') }).click();
		await expectNoSidewaysScroll(page, '/study/session (the card menu)');
		await page.getByRole('button', { name: new RegExp(`^${msg('study.menu.suspend')}`) }).click();
		await expectNoSidewaysScroll(page, '/study/session (after Suspend)');
		await page.getByRole('button', { name: msg('study.session.regrade.backLabel') }).click();
		await expect(page.getByRole('button', { name: msg('study.session.unsuspend') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (Back on a suspended card)');
	});
});

test('a new leech fits a 360 px phone: the note in the session, the summary, the Leeches view and its settings (#66)', async ({
	page,
	learner
}) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水' }]);
	const ws = learner.workspaces.ja;
	const id = `c-vocab-${await learner.entryId('ja', '水')}`;
	// A first review, then 7 Again grades a day apart: the next Again is the eighth lapse.
	const start = Date.now() - 30 * 86_400_000;
	const events = Array.from({ length: 8 }, (_, i) => {
		const ts = start + i * 86_400_000;
		return {
			id: ulid(ts),
			workspaceId: ws,
			device: 'e2e',
			ts: new Date(ts).toISOString(),
			type: 'review',
			payload: { cardId: id, mode: 'vocab', grade: i === 0 ? 3 : 1 }
		};
	});
	await learner.api.post('/api/sync/push', { events });
	await test.step('/study/session: the leech note, then the summary', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.again')}\\s`) }).click();
		await expect(page.locator('[data-leech-note]')).toHaveText(msg('study.session.leech.tagged', { count: 8 }));
		await expectNoSidewaysScroll(page, '/study/session (leech note)');
		// The re-show of the Again, then the summary with the leech line.
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await page.getByRole('button', { name: new RegExp(`^${msg('study.grade.good')}\\s`) }).click();
		await expect(page.locator('[data-new-leeches]')).toContainText(msg('study.done.leeches', { count: 1 }));
		await expectNoSidewaysScroll(page, '/study/session (summary with a new leech)');
	});
	await test.step('/flashcards/cards?leech=1 with the filter sheet', async () => {
		// The card row was rewritten this second: a pull round ships it only once that second is over (support/study.ts).
		await expect
			.poll(async () => {
				const pulled = await learner.api.get<{
					collections: { cards: { id: string; extra: { tags?: string[] } }[] };
				}>(`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${ws}`);
				return pulled.collections.cards.find((c) => c.id === id)?.extra.tags;
			})
			.toEqual(['leech']);
		await open(page, '/flashcards/cards?leech=1');
		await page
			.getByRole('button', { name: msg('flashcards.browse.filtersCount', { count: 1 }), exact: true })
			.click();
		await expect(page.getByRole('switch', { name: msg('flashcards.browse.filter.leech') })).toBeChecked();
		await expectNoSidewaysScroll(page, '/flashcards/cards?leech=1 (filters)');
		await page.keyboard.press('Escape');
	});
	await test.step('/settings?tab=scheduling: the leech settings', async () => {
		await open(page, '/settings?tab=scheduling');
		await expect(page.locator('[data-leech-settings]').getByLabel(msg('settings.leeches.threshold'))).toBeVisible();
		await expectNoSidewaysScroll(page, '/settings?tab=scheduling (leeches)');
	});
});

test('the practice choices and a cram session fit a 360 px phone (#303)', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 1 },
		{ kind: 'vocab', written: '水' }
	]);
	await open(page, '/study');
	const dialog = page.getByRole('dialog', { name: msg('study.start.title') });
	await dialog.getByRole('button', { name: msg('study.practice.open') }).click();
	await dialog.getByRole('radio', { name: msg('study.practice.otherDays') }).check();
	await expect(dialog.getByLabel(msg('study.practice.daysInput'))).toBeVisible();
	await expectNoSidewaysScroll(page, '/study (review ahead choices)');
	await dialog.getByRole('radio', { name: msg('study.practice.cram') }).check();
	await dialog.getByRole('radio', { name: msg('study.practice.sourceFailed') }).check();
	await expectNoSidewaysScroll(page, '/study (cram choices)');
	await dialog.getByRole('radio', { name: msg('study.practice.sourceSetup') }).check();
	await dialog.getByRole('button', { name: msg('study.practice.start') }).click();
	await expect(page.getByText(msg('study.practice.cram'), { exact: true })).toBeVisible();
	await expectNoSidewaysScroll(page, '/study/session (cram)');
});

test('the focus choices, a focus session and the entry on Home fit a 360 px phone (#76)', async ({ page, learner }) => {
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 1 },
		{ kind: 'vocab', written: '水' }
	]);
	await open(page, '/');
	await expect(page.getByRole('button', { name: msg('flashcards.widget.focus') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/ (focus entry)');
	await page.getByRole('button', { name: msg('flashcards.widget.focus') }).click();
	const dialog = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(dialog.locator('[data-focus-count]')).toContainText(msg('study.focus.weakCount', { count: 2 }));
	await expectNoSidewaysScroll(page, '/ (focus choices, weakest characters)');
	await dialog.getByRole('radio', { name: msg('study.focus.sourceLeeches') }).check();
	await expect(dialog.getByRole('radio', { name: msg('study.practice.sizeAll') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/ (focus choices, leeches)');
	await dialog.getByRole('radio', { name: msg('study.focus.sourceWeak') }).check();
	await dialog.getByRole('button', { name: msg('study.focus.start') }).click();
	await expect(page.getByText(msg('study.focus.tag'), { exact: true })).toBeVisible();
	await expectNoSidewaysScroll(page, '/study/session (focus)');
});

test('the review forecast fits a 360 px phone: 90 days, a long deck name and the table open (#304)', async ({
	page,
	learner
}) => {
	// A deck whose name has no break opportunity, pushed first: the cards' pull wait below covers it too.
	const stamp = new Date().toISOString();
	const deckName = 'x'.repeat(60);
	await learner.api.post('/api/sync/push', {
		decks: [
			{
				workspaceId: learner.workspaces.ja,
				id: ulid(Date.now()),
				name: deckName,
				createdAt: stamp,
				source: null,
				extra: {},
				updatedAt: stamp,
				deletedAt: null
			}
		]
	});
	await addCards(learner, 'ja', [
		{ kind: 'vocab', written: '学校', reviewedDaysAgo: 3 },
		{ kind: 'vocab', written: '本', reviewedDaysAgo: 20 },
		{ kind: 'vocab', written: '水' }
	]);
	await open(page, '/stats/forecast');
	const widget = page.getByRole('region', { name: msg('stats.tabs.forecast') });
	await expect(widget.getByTestId('forecast-summary')).toBeVisible();
	await expect(
		widget.getByRole('combobox', { name: msg('stats.forecast.deck') }).locator('option', { hasText: deckName })
	).toBeAttached();
	await widget.getByRole('radio', { name: msg('stats.forecast.rangeDays', { count: 90 }) }).check();
	await expect(widget.locator('.column')).toHaveCount(90);
	await widget.getByText(msg('stats.forecast.showTable')).click();
	await expect(widget.getByRole('table', { name: msg('stats.forecast.caption') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/stats/forecast (90 days, table open)');
});

test('a reviewed journal entry and a conversation with follow-up questions fit a 360 px phone (#298)', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await learner.api.call('PUT', '/api/ai/keys/anthropic', { key: 'sk-fake-good-key-e2e01' });
	const ws = learner.workspaces.ja;
	const id = ulid(Date.now());
	await learner.api.call('PUT', `/api/journal/entries/${id}?workspace=${ws}`, {
		date: '2026-11-28',
		title: '',
		text: `私は${LONG}学校に行きました。`,
		source: 'typed'
	});
	await learner.api.post('/api/journal/review', { workspaceId: ws, entryId: id });
	// A long question and the whole-review thread: the threads wrap, never scroll sideways.
	await learner.api.post(`/api/journal/entries/${id}/followups/ask?workspace=${ws}`, {
		annotationId: 'a1',
		text: `Why? ${LONG}`,
		turnId: 'pw1'
	});
	await learner.api.post(`/api/journal/entries/${id}/followups/ask?workspace=${ws}`, {
		annotationId: '',
		text: LONG,
		turnId: 'pw2'
	});
	const c = await learner.api.post<{ id: string }>(`/api/journal/conversations?workspace=${ws}`, {
		topic: '学校',
		level: 'beginner'
	});
	await learner.api.post(`/api/journal/conversations/${c.id}/turn?workspace=${ws}`, { text: '', turnId: 'pw3' });
	await learner.api.post(`/api/journal/conversations/${c.id}/turn?workspace=${ws}`, {
		text: '私は学校に行きました。',
		turnId: 'pw4'
	});
	await learner.api.post(`/api/journal/conversations/${c.id}/followups/ask?workspace=${ws}`, {
		annotationId: 'm2a1',
		text: LONG,
		turnId: 'pw5'
	});
	await test.step(`/journal/e/${id} with follow-ups`, async () => {
		await page.goto(`/journal/e/${id}`);
		await expect(page.getByRole('group', { name: msg('journal.followup.reviewHeading') })).toBeVisible();
		await expectNoSidewaysScroll(page, `/journal/e/${id}`);
		await page.getByRole('button', { name: msgPattern('journal.sheet.open') }).click();
		await expect(page.getByRole('dialog', { name: msgPattern('journal.sheet.position') })).toContainText(LONG);
		await expectNoSidewaysScroll(page, `/journal/e/${id} (correction sheet)`);
	});
	await check(page, `/journal/talk/${c.id}`);
});

test('the journal photo import with the vertical Japanese choice fits a 360 px phone (#152)', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The e2e server may or may not find a Tesseract with jpn_vert: the choice is stubbed as installed.
	await page.route(/\/api\/journal\/capabilities\?/, async (route) => {
		const response = await route.fetch();
		const caps = (await response.json()) as { ocr: Record<string, unknown> };
		await route.fulfill({
			response,
			json: { ...caps, ocr: { ...caps.ocr, available: true, languageReady: true, verticalReady: true } }
		});
	});
	await open(page, '/journal/photo');
	const photo = readFileSync(
		join(dirname(fileURLToPath(import.meta.url)), '../../../../server/internal/journal/testdata/vertical-ja.jpg')
	);
	await page
		.getByLabel(msg('journal.photo.choose'))
		.setInputFiles({ name: 'page.jpg', mimeType: 'image/jpeg', buffer: photo });
	await page.getByRole('radio', { name: msg('journal.photo.engineOffline') }).click();
	await expect(page.getByRole('switch', { name: msg('journal.photo.vertical') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/journal/photo (vertical Japanese choice)');
	// Leave nothing behind for the next test: discard the uploaded draft.
	page.once('dialog', (d) => void d.accept());
	await page.getByRole('button', { name: msg('journal.photo.discardPhoto') }).click();
});

test.describe('signed out', () => {
	test.use({ signedIn: false });
	test('the sign-in and registration pages fit a 360 px phone', async ({ page }) => {
		for (const path of ['/login', '/register', '/reset', '/email-change#t=example']) await check(page, path);
	});
});

test('Server admin → Packs with a long pack, and every Admin section, fit a 360 px phone', async ({ page, admin }) => {
	// The administrator's session instead of the learner's, before the first page loads.
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	// One more pack in the server's real answers, 120 characters without a space in its id,
	// attribution and package line: installing it would change the worker's shared server.
	const packId = `e2e-${LONG}`;
	await page.route(/\/api\/admin\/packs$/, async (route) => {
		const response = await route.fetch();
		const packs = (await response.json()) as Record<string, unknown>[];
		packs.push({
			...packs[0],
			type: 'dictionary',
			packId,
			name: `Long ${LONG}`,
			license: `CC-BY-4.0 ${LONG}`,
			attribution: `https://example.org/${LONG}`
		});
		await route.fulfill({ response, json: packs });
	});
	await page.route(/\/api\/packages\?languages=all$/, async (route) => {
		const response = await route.fetch();
		const catalogue = (await response.json()) as { packages: Record<string, unknown>[] };
		const ready = catalogue.packages.find((p) => p.state === 'ready' && p.type === 'lexicon');
		expect(ready, 'the fixture builds a lexicon').toBeTruthy();
		const id = `lexicon.zh-${'x'.repeat(109)}`;
		catalogue.packages.push({
			...ready,
			id,
			url: `/api/packages/${id}/${ready!.revision}`,
			sources: [
				{
					type: 'dictionary',
					packId,
					name: 'Long',
					version: '1',
					license: 'CC-BY-4.0',
					attribution: '',
					notice: ''
				}
			]
		});
		await route.fulfill({ response, json: catalogue });
	});

	await test.step('/settings?tab=admin&section=packs', async () => {
		await open(page, '/settings?tab=admin&section=packs');
		await expect(page.getByText(packId)).toBeVisible();
		await expect(page.getByText(`lexicon.zh-${'x'.repeat(109)}`)).toBeVisible();
		await expectNoSidewaysScroll(page, 'Server admin → Packs');
	});
	for (const section of ADMIN_SECTIONS)
		await check(page, section ? `/settings?tab=admin&section=${section}` : '/settings?tab=admin');
	await check(page, `/settings?tab=admin&section=user&id=${(await admin.get<{ id: number }>('/api/auth/me')).id}`);
	// #316: the bulk dialog (counts, options, re-authentication) at phone width; nothing is applied.
	await test.step('the sign-everyone-out dialog', async () => {
		await open(page, '/settings?tab=admin&section=security');
		await page.getByRole('button', { name: new RegExp(`^${msg('admin.bulk.everyone.open')}`) }).click();
		const dialog = page.getByRole('dialog', { name: msg('admin.bulk.dialog.titleAll') });
		await expect(
			dialog.getByRole('switch', { name: new RegExp(`^${msg('admin.bulk.option.requireChange')}`) })
		).toBeVisible();
		await expectNoSidewaysScroll(page, 'the sign-everyone-out dialog');
		await dialog.getByRole('button', { name: msg('common.action.cancel') }).click();
	});
});

test('the group pages fit a 360 px phone: a long name and description (#313)', async ({ page, admin, learner }) => {
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: `${'x'.repeat(70)}${Date.now().toString(36)}`.slice(0, 80),
		description: LONG
	});
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	await check(page, '/groups');
	await check(page, `/groups/${group.id}`);
	// #364 part 2: the group's own pages.
	for (const sub of [
		'admin',
		'manage',
		'invites',
		'activity',
		'feed',
		'class',
		'admin/announcements',
		'admin/reports'
	])
		await check(page, `/groups/${group.id}/${sub}`);
});

test('the Sign-ups section and its approve dialog fit a 360 px phone: a long name, address and group (#321)', async ({
	page,
	admin
}) => {
	// The administrator's session instead of the learner's, before the first page loads.
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	const groupName = `${'g'.repeat(70)}${Date.now().toString(36)}`.slice(0, 80);
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: groupName,
		description: ''
	});
	const username = 'u'.repeat(32);
	// The queue answer is stubbed: real sign-ups from one address are throttled to 3 an hour.
	await page.route('**/api/admin/registrations', (route) =>
		route.fulfill({
			json: {
				requests: [
					{
						id: 1,
						username,
						email: `${'e'.repeat(60)}@${'d'.repeat(60)}.example.org`,
						createdAt: '2026-12-02T12:00:00Z',
						expiresAt: '2027-01-01T12:00:00Z',
						group: { id: group.id, name: groupName }
					}
				],
				max: 200
			}
		})
	);
	await check(page, '/settings?tab=admin&section=signups');
	await page.getByRole('button', { name: msg('admin.signups.approveNamed', { username }) }).click();
	await expect(page.getByRole('dialog')).toBeVisible();
	await expectNoSidewaysScroll(page, 'Sign-ups → Approve');
	await page.getByRole('button', { name: msg('common.action.cancel') }).click();
	await admin.call('DELETE', `/api/admin/groups/${group.id}`, {
		confirm: groupName,
		currentPassword: ADMIN.password
	});
});

test('an announcement banner with a long title and address fits a 360 px phone (#320)', async ({ page, admin }) => {
	const { announcement } = await admin.post<{ announcement: { id: number } }>('/api/admin/announcements', {
		audience: 'all',
		severity: 'important',
		lang: 'en',
		title: 'x'.repeat(120),
		body: `${LONG} https://example.org/${'a'.repeat(300)}`
	});
	try {
		await check(page, '/');
		await expect(page.getByRole('region', { name: 'x'.repeat(120) })).toHaveCount(1);
		await check(page, '/announcements');
	} finally {
		await admin.call('DELETE', `/api/admin/announcements/${announcement.id}`);
	}
});

test('a planted overflow fails the guard', async ({ page }) => {
	await open(page, '/');
	expect((await sidewaysOverflow(page)).offenders, 'Home fits before anything is planted').toEqual([]);

	// A long unbroken string in a paragraph that opts out of the body's overflow-wrap: its box fits, its text does not.
	await page.evaluate((long) => {
		const p = document.createElement('p');
		p.className = 'planted-text';
		p.style.overflowWrap = 'normal';
		p.textContent = long;
		document.querySelector('main')!.append(p);
	}, LONG.repeat(3));
	let report = await sidewaysOverflow(page);
	expect(report.offenders.join('\n')).toContain('planted');
	expect(report.scrollWidth).toBeGreaterThan(report.screenWidth);
	await expect(expectNoSidewaysScroll(page, 'planted text')).rejects.toThrow(/sticking out/);

	// A wide box under a root that hides sideways overflow: no page scroll, but the box sticks out.
	await page.evaluate(() => {
		document.querySelector('.planted-text')!.remove();
		document.documentElement.style.overflowX = 'hidden';
		document.body.style.overflowX = 'hidden';
		const box = document.createElement('div');
		box.className = 'planted-box';
		box.style.width = '600px';
		box.style.height = '10px';
		document.querySelector('main')!.append(box);
	});
	report = await sidewaysOverflow(page);
	expect(report.offenders.join('\n')).toContain('planted-box');

	// The same box in its own sideways-scrolling wrapper is allowed (a wide table's wrapper).
	await page.evaluate(() => {
		document.documentElement.style.overflowX = '';
		document.body.style.overflowX = '';
		const wrap = document.createElement('div');
		wrap.style.overflowX = 'auto';
		const box = document.querySelector('.planted-box')!;
		box.replaceWith(wrap);
		wrap.append(box);
	});
	await expectNoSidewaysScroll(page, 'a wide box in a scrolling wrapper');

	// An absolutely positioned label at the far end of that box escapes an unpositioned wrapper.
	await page.evaluate(() => {
		const box = document.querySelector<HTMLElement>('.planted-box')!;
		const label = document.createElement('span');
		label.className = 'planted-label';
		label.textContent = 'actions';
		label.style.cssText = 'position: absolute; width: 1px; height: 1px; overflow: hidden; margin-left: 590px';
		box.append(label);
	});
	report = await sidewaysOverflow(page);
	expect(report.offenders.join('\n')).toContain('planted-label');
	// A positioned wrapper is its containing block and bounds it.
	await page.evaluate(() => {
		document.querySelector<HTMLElement>('.planted-box')!.parentElement!.style.position = 'relative';
	});
	await expectNoSidewaysScroll(page, 'a label in a positioned scrolling wrapper');
});

test('a planted wrapped action fails the wrapped-action guard (#489)', async ({ page }) => {
	await open(page, '/');
	expect(await wrappedActions(page), 'Home has no wrapped action before anything is planted').toEqual([]);
	// A short label beside a long title in a flex row: the title takes the room and the label breaks between its
	// characters (変 / 更).
	await page.evaluate(() => {
		const row = document.createElement('div');
		row.style.cssText = 'display: flex; gap: 8px; width: 300px';
		const title = document.createElement('h2');
		title.style.margin = '0';
		title.textContent = 'HSK 3.0（漢字）· 3,106字中7字が定着以上'.repeat(2);
		const button = document.createElement('button');
		button.className = 'planted-action';
		button.textContent = '変更';
		row.append(title, button);
		document.querySelector('main')!.append(row);
	});
	expect((await wrappedActions(page)).join('\n')).toContain('planted-action');
	await expect(expectNoWrappedActions(page, 'planted action')).rejects.toThrow(/broken across lines/);
	// Visually hidden text (clipped to a pixel) wraps by design and is not reported.
	await page.evaluate(() => {
		const button = document.querySelector<HTMLElement>('.planted-action')!;
		button.style.flexShrink = '0';
		const hidden = document.createElement('span');
		hidden.textContent = '閉じる';
		hidden.style.cssText = 'position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%)';
		button.textContent = '';
		button.append(hidden);
	});
	await expectNoWrappedActions(page, 'a visually hidden label');

	// A word split between two letters in a box narrower than the word ("Gramma / tik") fails; hyphenated it passes,
	// and a word wider than the phone's column may break anywhere (the last resort against sideways scrolling).
	await page.evaluate(() => {
		const link = document.createElement('a');
		link.href = '#';
		link.className = 'planted-word';
		link.style.cssText = 'display: inline-block; width: 3em; overflow-wrap: anywhere';
		link.lang = 'de';
		link.textContent = 'Neue Grammatik';
		document.querySelector('main')!.append(link);
	});
	expect((await wrappedActions(page)).join('\n')).toMatch(/planted-word .*word split/);
	await page.evaluate(() => {
		document.querySelector<HTMLElement>('.planted-word')!.style.hyphens = 'auto';
	});
	await expectNoWrappedActions(page, 'a hyphenated word');
	await page.evaluate((long) => {
		const link = document.querySelector<HTMLElement>('.planted-word')!;
		link.style.hyphens = '';
		link.style.width = '';
		link.textContent = long;
	}, LONG);
	await expectNoWrappedActions(page, 'a word wider than the screen');
});

test("a short action beside a long heading stays on one line: the character map's Change (#489)", async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	// The fixture's level list has a long name, so the map's heading fills its line (in Japanese: … · 1字中0字が定着以上).
	await learner.api.call('PUT', `/api/workspaces/${learner.workspaces.zh}`, {
		settings: { masteryMap: { grading: 'pack:e2e-zh-levels' } }
	});
	await check(page, '/stats/characters');
	await expect(page.getByRole('button', { name: msg('stats.map.change') })).toBeVisible();
	await expect(page.getByRole('heading', { level: 2, name: /Chinese end-to-end test levels/ })).toBeVisible();
	await expectNoWrappedActions(page, '/stats/characters with a long grading name');
});

test("the course path's step names break only between words, under each step (#489)", async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await check(page, '/courses/e2e-zh-course');
	const steps = page.locator('.stream-step');
	await expect(steps.last().locator('.label')).toHaveText(msg('courses.stream.test'));
	// The fixture's unit has no grammar lesson: every step name in turn on the step at the path's right edge (its
	// third), where the room beside the step is smallest ("Gramma / tik" in German, from an owner's phone).
	const names = ['grammar', 'listening', 'speaking', 'practice', 'reading', 'script'].map((kind) =>
		msg(`courses.lesson.${kind}`)
	);
	names.push(
		msg('courses.lesson.words', { n: 12 }),
		msg('courses.lesson.catchUp', { n: 12 }),
		msg('courses.stream.test')
	);
	const right = steps.nth(2);
	for (const name of names) {
		await right.locator('.label').evaluate((el, text) => (el.textContent = text), name);
		await expectNoWrappedActions(page, `the course path with "${name}" on the right`);
		await expectNoSidewaysScroll(page, `the course path with "${name}" on the right`);
		// The name is centred under its step.
		const dot = (await right.locator('.dot').boundingBox())!;
		const label = (await right.locator('.label').boundingBox())!;
		expect(
			Math.abs(dot.x + dot.width / 2 - (label.x + label.width / 2)),
			`"${name}" centred under its step`
		).toBeLessThan(1);
	}
});

test('a grammar diagram and a word map fit a 360 px phone, light and dark (#276)', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The suite installs no grammar pack: a planted lesson whose example carries a diagram.
	const pack = {
		packId: 'e2e-grammar',
		name: 'E2E grammar',
		version: '1',
		language: 'ja',
		license: 'CC BY 4.0',
		attribution: 'qinqin tests',
		notice: '',
		levels: [{ id: 'n5', name: 'N5', schemeLevels: [] }]
	};
	const lesson = {
		id: 'wa',
		level: 'n5',
		title: 'The topic particle は',
		summary: 'X は Y です',
		pattern: ['X は Y です'],
		body: ['は marks the topic.'],
		examples: [
			{
				id: 'e1',
				text: 'この図書館では本を十冊借りることができます。',
				reading: '',
				translation: 'At this library you can borrow ten books.',
				focus: 'できます',
				distractors: ['あります', 'います'],
				diagram: [
					['この', 'modifier'],
					['図書館', 'adverbial'],
					['で', 'particle'],
					['は', 'particle'],
					['本', 'object'],
					['を', 'particle'],
					['十冊', 'adverbial'],
					['借りる', 'predicate'],
					['こと', 'object'],
					['が', 'particle'],
					['できます', 'predicate']
				].map(([text, role]) => ({ text, role }))
			}
		]
	};
	await page.route(/\/api\/grammar\/e2e-grammar\/wa$/, (route) =>
		route.fulfill({ json: { pack, lesson, prev: '', next: '' } })
	);
	const entry = await learner.entryId('ja', '学校');
	for (const scheme of ['light', 'dark'] as const) {
		await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' });
		await check(page, '/grammar/e2e-grammar/wa');
		const diagram = page.getByRole('list', { name: msg('study.aids.diagram.title') });
		await expect(diagram.getByRole('listitem')).toHaveCount(11);
		await page.getByRole('button', { name: msg('study.aids.diagram.showText') }).click();
		await expect(
			page.getByText(
				`この — ${msg('study.aids.diagram.role.modifier')} · 図書館 — ${msg('study.aids.diagram.role.adverbial')}`,
				{ exact: false }
			)
		).toBeVisible();
		await expectNoSidewaysScroll(page, `/grammar/e2e-grammar/wa (${scheme}, as text)`);

		// The word map of 学校: the compounds route answers 学生 for 学 (the fixture dictionary).
		await check(page, `/entry/${entry}`);
		const map = page.getByTestId('word-map');
		await expect(map.getByRole('link', { name: /学生/ })).toBeVisible();
		await map.getByRole('button', { name: msg('study.aids.wordMap.showText') }).click();
		await expect(
			map.getByText(new RegExp('^' + msg('study.aids.wordMap.text.compounds', { char: '学', words: '学生' })))
		).toBeVisible();
		await expectNoSidewaysScroll(page, `/entry/${entry} (${scheme}, word map as text)`);
	}
});

test("two grammar packs as one list per level, the topic filter and a lesson's topics fit a 360 px phone (OpenJLPT plan, Task B; #373)", async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The suite installs no grammar pack: qinqin's own lessons and a second pack whose points name them (sameAs).
	const credits = { version: '1', language: 'ja', notice: '' };
	const levels = [
		{ id: 'n5', name: 'Level N5 · First sentences', schemeLevels: [] },
		{ id: 'n4', name: 'Level N4 · Everyday Japanese', schemeLevels: [] }
	];
	const ownLessons = [
		{
			id: 'n5-mashou',
			level: 'n5',
			title: 'ませんか, ましょう, ましょうか: inviting and offering',
			summary: 'V-ます stem + ましょう',
			examples: 6,
			tags: ['suggestion', 'invitation', 'politeness']
		},
		{
			id: 'n4-deshou',
			level: 'n4',
			title: 'でしょう / だろう: probably, right?',
			summary: 'plain form + でしょう',
			examples: 6,
			tags: ['conjecture']
		}
	];
	const ownPack = {
		...credits,
		packId: 'e2e-own',
		name: 'Japanese grammar (≈ JLPT levels)',
		license: 'CC-BY-4.0',
		attribution: 'qinqin tests',
		levels
	};
	const points = {
		...credits,
		packId: 'e2e-points',
		name: 'Japanese grammar points (OpenJLPT)',
		license: 'CC-BY-SA-4.0',
		attribution: `OpenJLPT contributors, CC BY-SA 4.0 ${LONG}`,
		levels,
		lessons: [
			{
				id: 'mashou',
				level: 'n5',
				title: '〜ましょう',
				summary: "let's (do)",
				examples: 3,
				sameAs: ['e2e-own:n5-mashou']
			},
			{
				id: 'mashou-ka',
				level: 'n5',
				title: '〜ましょうか',
				summary: 'shall I ...?',
				examples: 3,
				sameAs: ['e2e-own:n5-mashou']
			},
			{
				id: 'masen-ka',
				level: 'n5',
				title: '〜ませんか',
				summary: "won't you ...?",
				examples: 3,
				sameAs: ['e2e-own:n5-mashou']
			},
			{
				id: 'deshou',
				level: 'n5',
				title: '〜でしょう',
				summary: 'probably; I think; ..., right?',
				examples: 3,
				sameAs: ['e2e-own:n4-deshou']
			},
			{
				id: 'nakereba-naranai-nakute-wa-ikenai',
				level: 'n5',
				title: '〜なければならない / 〜なくてはいけない',
				summary: 'must; have to',
				examples: 3,
				tags: ['obligation', 'necessity']
			}
		]
	};
	await page.route(/\/api\/grammar(\?.*)?$/, (route) =>
		route.fulfill({ json: [{ ...ownPack, lessons: ownLessons }, points] })
	);
	const lesson = {
		id: 'n5-mashou',
		level: 'n5',
		title: ownLessons[0].title,
		summary: ownLessons[0].summary,
		pattern: ['V-ます stem + ませんか', 'V-ます stem + ましょう'],
		body: ['ましょう invites.'],
		examples: [
			{
				id: 'e1',
				text: '一緒に行きましょう。',
				reading: 'いっしょにいきましょう。',
				translation: "Let's go together.",
				focus: 'ましょう',
				distractors: ['ます', 'でしょう']
			}
		]
	};
	const related = points.lessons
		.slice(0, 3)
		.map((l) => ({ pack: points.packId, packName: points.name, lesson: l.id, level: 'n5', title: l.title }));
	await page.route(/\/api\/grammar\/e2e-own\/n5-mashou$/, (route) =>
		route.fulfill({
			json: { pack: ownPack, lesson, prev: '', next: 'n4-deshou', related, tags: ownLessons[0].tags }
		})
	);

	// A finished run of 〜でしょう (#491): its row shows the check; the others keep the slot empty.
	const now = Date.now();
	await learner.api.post('/api/events/batch', {
		events: [
			{
				id: ulid(now),
				workspaceId: learner.workspaces.ja,
				device: 'web',
				ts: new Date(now).toISOString(),
				type: 'grammar',
				payload: { point: 'e2e-points:deshou', mode: 'lesson', score: 3, total: 3 }
			}
		]
	});

	await check(page, '/grammar');
	await expect(page.getByRole('heading', { name: points.name })).toBeVisible();
	const deshou = page.getByRole('link', { name: /〜でしょう/ });
	await expect(deshou).toBeVisible();
	await expect(
		page.getByText(msg('grammar.browse.sameAs', { title: ownLessons[1].title, level: levels[1].name }))
	).toBeVisible();
	// Stacked rows (#491): every pattern starts at the same left edge, the meaning under it; the check only where done.
	await expect(deshou.getByRole('img', { name: msg('grammar.browse.lessonDone') })).toBeVisible();
	await expect(page.getByRole('img', { name: msg('grammar.browse.lessonDone') })).toHaveCount(1);
	const lefts = await page
		.locator('.point-row .pattern')
		.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().left)));
	expect(lefts.length).toBeGreaterThan(2);
	expect(new Set(lefts).size).toBe(1);
	const [pattern, meaning] = await Promise.all([
		deshou.locator('.pattern').boundingBox(),
		deshou.locator('.meaning').boundingBox()
	]);
	expect(meaning!.y).toBeGreaterThanOrEqual(pattern!.y + pattern!.height - 1);
	const slots = await page
		.locator('.point-row .slot')
		.evaluateAll((els) => els.map((el) => Math.round(el.getBoundingClientRect().right)));
	expect(new Set(slots).size).toBe(1);

	// The topic filter (#373): one topic keeps its rows and fits the phone.
	await page.getByRole('combobox', { name: msg('grammar.browse.topic') }).selectOption('obligation');
	await expect(page.getByRole('link', { name: /〜なければならない/ })).toBeVisible();
	await expect(page.getByRole('link', { name: /〜でしょう/ })).toHaveCount(0);
	await expectNoSidewaysScroll(page, '/grammar (topic filter)');

	await check(page, '/grammar/e2e-own/n5-mashou');
	await expect(page.getByRole('heading', { name: msg('grammar.lesson.related') })).toBeVisible();
	await expect(page.getByRole('link', { name: '〜ましょうか' })).toBeVisible();
	// Level first, at most three tags (#360): the level, the first topic and +2.
	await expect(page.getByText(msg('grammar.tag.suggestion'))).toBeVisible();
});

test('the watch-out line from your own journal corrections fits a 360 px phone, light and dark (#375)', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The suite installs no grammar pack and its AI is not real: a planted lesson and a planted answer
	// with an unbreakable long quote and a long entry title.
	const pack = {
		packId: 'e2e-watch',
		name: 'E2E grammar',
		version: '1',
		language: 'ja',
		license: 'CC BY 4.0',
		attribution: 'qinqin tests',
		notice: '',
		levels: [{ id: 'n4', name: 'N4', schemeLevels: [] }]
	};
	const lesson = {
		id: 'tame-ni',
		level: 'n4',
		title: '〜ために',
		summary: 'in order to',
		pattern: ['V-dictionary + ために'],
		body: ['ために names a purpose.'],
		examples: []
	};
	await page.route(/\/api\/grammar\/e2e-watch\/tame-ni$/, (route) =>
		route.fulfill({ json: { pack, lesson, prev: '', next: '', related: [], tags: [] } })
	);
	const item = (entryId: string) => ({
		entryId,
		date: '2026-11-30',
		title: `夏休みの日記${LONG}`,
		annotationId: 'a1',
		quote: `日本語を勉強するの${'の'.repeat(80)}`,
		correction: '日本語を勉強するために'
	});
	await page.route(/\/api\/journal\/watch-out\/e2e-watch\/tame-ni\?/, (route) =>
		route.fulfill({ json: { point: 'e2e-watch:tame-ni', items: [item('E1'), item('E2')], more: 4 } })
	);
	for (const scheme of ['light', 'dark'] as const) {
		await page.emulateMedia({ colorScheme: scheme, reducedMotion: 'reduce' });
		await check(page, '/grammar/e2e-watch/tame-ni');
		const box = page.getByRole('region', { name: msg('grammar.watchOut.title') });
		await expect(box).toBeVisible();
		await expect(box.getByRole('link')).toHaveCount(2);
		await expect(box.getByText(msg('grammar.watchOut.more', { count: 4 }))).toBeVisible();
		await expectNoSidewaysScroll(page, `/grammar/e2e-watch/tame-ni (${scheme}, watch out)`);
	}
});

test('five daily goals fit a 360 px phone: the list on Home, the forms in Settings → Study, the lines in Stats → Week (#162)', async ({
	page,
	learner
}) => {
	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	const slot = (id: string, metric: string, target: number) => ({
		id,
		history: [{ from: '2026-01-01', metric, target }]
	});
	await putRow(learner, ws, 'goals:workspace', {
		version: 1,
		showStreak: true,
		history: [{ from: '2026-01-01', metric: 'activity:review', target: 9999 }],
		others: [
			slot('b', 'flashcards:new', 9999),
			slot('c', 'flashcards:studyTime', 1440),
			slot('d', 'activity:read', 1440),
			slot('e', 'activity:journal', 9999)
		]
	});
	await check(page, '/');
	await expect(page.getByRole('list', { name: msg('widgets.goal.others') }).getByRole('listitem')).toHaveCount(4);
	await check(page, '/stats/goals');
	await expect(page.getByText(msg('settings.goal.full', { max: 5 }))).toBeVisible();
	await check(page, '/stats/week');
});

test('the largest reading settings fit a 360 px phone: 150 % interface, 200 % study text, the widest spacing (#234)', async ({
	page,
	learner
}) => {
	// The account's appearance row (user-global) with every reading setting at its largest, the dyslexic font (from the
	// device or the fallback: this server has no font pack), high contrast and the reading ruler.
	await learner.api.call('PUT', '/api/rows/appearance', {
		version: 1,
		uiSize: 150,
		studySize: 200,
		lineSpacing: 'loose',
		letterSpacing: 'wider',
		wordSpacing: 'wider',
		latinFont: 'dyslexic',
		contrast: 'high',
		readingRuler: true
	});
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// A new card, so the session has one to show.
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '学校' }]);
	const bookId = await addBook(learner, 'ja', '学校の本', ['私は学校に行きます。', '水を飲みます。']);
	const entry = await learner.entryId('ja', '学校');
	await page.goto('/');
	await expect.poll(() => page.evaluate(() => getComputedStyle(document.documentElement).fontSize)).toBe('24px');
	// Every path is measured before the test fails, so one run names every screen that does not fit.
	for (const path of [
		'/',
		'/settings?tab=appearance',
		`/reader/book/${bookId}/0`,
		`/entry/${entry}`,
		'/flashcards',
		'/search',
		'/stats',
		'/practice',
		'/sources'
	]) {
		await open(page, path);
		const report = await sidewaysOverflow(page);
		expect.soft(report.offenders, `${path}: elements sticking out of the screen`).toEqual([]);
		expect.soft(report.scrollWidth, `${path}: the page scrolls sideways`).toBeLessThanOrEqual(report.screenWidth);
	}
	expect(test.info().errors).toEqual([]);
	await test.step('/study/session at the largest sizes', async () => {
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: msg('study.start.title') })
			.getByRole('button', { name: startButton() })
			.click();
		await expect(page.getByRole('button', { name: msg('flashcards.card.showAnswer') })).toBeVisible();
		await expectNoSidewaysScroll(page, '/study/session (largest reading settings)');
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		await expectNoSidewaysScroll(page, '/study/session answer (largest reading settings)');
	});
});

test('the video page fits a 360 px phone: before a choice, the player with its subtitle bar (#470) and its tools (#554)', async ({
	page,
	learner
}) => {
	const fixture = (name: string): string => fileURLToPath(new URL(`../fixtures/video/${name}`, import.meta.url));
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await check(page, '/reader/video');
	await page.getByLabel(msg('reader.video.chooseVideo')).setInputFiles(fixture('ep.webm'));
	await expect(page.getByText(msg('reader.video.chosenVideo', { name: 'ep.webm', length: '0:08' }))).toBeVisible();
	await page.getByLabel(msg('reader.video.chooseSubtitles')).setInputFiles(fixture('ep.ja.ass'));
	await expectNoSidewaysScroll(page, '/reader/video with a video and subtitles');
	await page.getByRole('button', { name: msg('reader.video.start') }).click();
	await expect(page).toHaveURL(/\/reader\/video\/\d+$/);
	await page.locator('video').evaluate(
		(v: HTMLVideoElement) =>
			new Promise<void>((resolve) => {
				v.addEventListener('seeked', () => resolve(), { once: true });
				v.currentTime = 1;
			})
	);
	await expect(page.getByRole('group', { name: msg('reader.video.subtitles') })).toHaveText('私は学生です。');
	await expectNoSidewaysScroll(page, '/reader/video/<id> the player');
	// The study tools (#554): a loop shown in the status line, then the sheet with every tool.
	await page.keyboard.press('l');
	await page.keyboard.press('l');
	await expect(page.getByText(msg('reader.video.loopingLine', { n: 1 }))).toBeVisible();
	await expectNoSidewaysScroll(page, '/reader/video/<id> the player with a loop');
	await page.getByRole('button', { name: msg('reader.video.tools') }).click();
	await expect(page.getByRole('dialog', { name: msg('reader.video.tools') })).toBeVisible();
	await expectNoSidewaysScroll(page, '/reader/video/<id> the study tools');
});
