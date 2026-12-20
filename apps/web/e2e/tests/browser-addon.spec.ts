// The browser add-on (#58) in headless Chromium: the unpacked build (scripts/build-extension.mjs) loaded with
// --load-extension, signed in on its options page with a personal access token, then Shift+hover on a page of
// another site opens the reader's popup with the server's entry, and "Add to deck" adds the word with the page
// sentence. Only the hovered sentence reaches the server. Firefox and a real site are a local check
// (docs/wiki/Browser-Add-on.md).

import type { BrowserContext, Frame, Page, Request } from '@playwright/test';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { ADDON_ID, RELEASES_LATEST, buildAddon, launchAddon, setLocal, startCheckDone } from '../support/addon';
import { axeFindings, axeFrameFindings, type AxeFinding } from '../support/axe';
import { expect, test, type Learner } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { centreOf } from '../support/pointer';

const SITE = 'http://addon-site.test/';
const PAGE = `<!doctype html><html lang="ja"><head><meta charset="utf-8"><title>site</title></head>
<body style="font-size: 24px; padding: 40px">
<p id="a">私は学校に行きます。</p>
<p id="b">毎朝、<b>水</b>を飲みます。それから出かけます。</p>
</body></html>`;

let work: string;
let unpacked: string;

// The build hook runs two Vite builds: about 10 s alone, more beside the other worker.
test.describe.configure({ timeout: 180_000 });

test.beforeAll(() => {
	work = mkdtempSync(join(tmpdir(), 'qinqin-addon-'));
	unpacked = buildAddon(work);
});

test.afterAll(() => {
	rmSync(work, { recursive: true, force: true });
});

async function launch(profile = mkdtempSync(join(work, 'profile-'))): Promise<BrowserContext> {
	return launchAddon(unpacked, profile);
}

async function makeToken(learner: Learner): Promise<string> {
	const created = await learner.api.post<{ token: string }>('/api/account/tokens', {
		name: 'browser add-on',
		scope: 'write',
		workspaceId: null,
		expiresInDays: 30,
		currentPassword: learner.password
	});
	return created.token;
}

async function signIn(ctx: BrowserContext, server: string, token: string, workspace = 'Japanese'): Promise<Page> {
	const options = await ctx.newPage();
	await options.goto(`chrome-extension://${ADDON_ID}/options.html`);
	await options.getByLabel('Server address').fill(server);
	await options.getByLabel('Access token').fill(token);
	await options.getByRole('button', { name: 'Check' }).click();
	await expect(options.getByText('Connected.')).toBeVisible();
	await options.getByRole('radiogroup', { name: 'Workspace' }).getByRole('radio', { name: workspace }).click();
	await options.getByRole('button', { name: 'Save' }).click();
	await expect(options.getByText('Saved.')).toBeVisible();
	return options;
}

async function openSite(ctx: BrowserContext, body = PAGE): Promise<Page> {
	const page = await ctx.newPage();
	await page.route(`${SITE}**`, (route) => route.fulfill({ contentType: 'text/html; charset=utf-8', body }));
	await page.goto(SITE);
	return page;
}

async function addonFrame(page: Page): Promise<Frame> {
	await expect
		.poll(() => page.frames().some((f) => f.url().startsWith(`chrome-extension://${ADDON_ID}/frame.html`)))
		.toBe(true);
	return page.frames().find((f) => f.url().startsWith(`chrome-extension://${ADDON_ID}/frame.html`))!;
}

async function hover(page: Page, selector: string, text: string): Promise<void> {
	const { x, y } = await centreOf(page.locator(selector), text);
	await page.mouse.move(x - 30, y);
	await page.mouse.move(x, y, { steps: 4 });
}

test('Shift+hover on any page opens the reader popup, and Add to deck keeps the page sentence', async ({
	server,
	learner
}) => {
	const token = await makeToken(learner);
	const ctx = await launch();
	const sent: Request[] = [];
	// Every request the add-on makes (its frame, its options page), wherever it goes; the served page's own
	// request is the only one left out.
	ctx.on('request', (r) => {
		if (!r.url().startsWith(SITE)) sent.push(r);
	});
	try {
		await signIn(ctx, server.url, token);
		const page = await openSite(ctx);

		// Plain hover looks nothing up (the trigger key is Shift): checked below, no lookup window starts at 学.
		await hover(page, '#a', '学');

		await page.keyboard.down('Shift');
		await hover(page, '#b', '水');
		const frame = await addonFrame(page);
		const popup = frame.getByRole('dialog', { name: /水/ });
		await expect(popup).toBeVisible();
		await expect(popup).toContainText('みず');
		await expect(popup).toContainText('water');
		// The word state line is the reader's (no card yet).
		await expect(popup).toContainText('New word');
		await page.keyboard.up('Shift');

		// As a learner does: the pointer travels into the popup (the frame then takes pointer events) and clicks.
		const add = popup.getByRole('button', { name: 'Add to deck: 水' });
		const box = (await add.boundingBox())!;
		await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 8 });
		await add.click();
		await expect(popup.getByRole('button', { name: '水 is in study' })).toBeVisible();

		const entryId = await learner.entryId('ja', '水');
		// A pull round ships rows stamped before its `until` (a whole second, docs/contracts/sync): poll for the card.
		type PulledCard = { kind: string; entryId: number; sentenceId?: number | null };
		const pulledCard = async (): Promise<PulledCard | undefined> => {
			const pulled = await learner.api.get<{ collections: { cards: PulledCard[] } }>(
				`/api/sync/pull?v=2&collections=cards&limit=2000&workspace=${learner.workspaces.ja}`
			);
			return pulled.collections.cards.find((c) => c.kind === 'vocab' && c.entryId === entryId);
		};
		await expect.poll(pulledCard).toBeDefined();
		const card = await pulledCard();
		const entry = await learner.api.get<{
			sentences: { id: number; hanzi: string; userId: number | null; source?: unknown }[];
		}>(`/api/entries/${entryId}`);
		const own = entry.sentences.filter((s) => s.userId !== null);
		expect(own.map((s) => s.hanzi)).toEqual(['毎朝、水を飲みます。']);
		expect(own[0].source ?? null).toBeNull();
		expect(card!.sentenceId).toBe(own[0].id);

		// Escape closes the popup.
		await page.mouse.move(5, 5);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();

		// What reached the server: no other sentence of the page, no page address; every request carried the token.
		const toServer = sent.filter((r) => r.url().startsWith(server.url));
		// The add-on's own update check (#754) may ask GitHub for the newest release, with nothing of the page.
		const github = sent.filter((r) => r.url() === RELEASES_LATEST);
		const elsewhere = sent
			.map((r) => r.url())
			.filter(
				(u) =>
					!u.startsWith(server.url) &&
					!u.startsWith(`chrome-extension://${ADDON_ID}/`) &&
					u !== RELEASES_LATEST
			);
		expect(elsewhere).toEqual([]);
		for (const r of github) {
			expect(r.method()).toBe('GET');
			expect(await r.headerValue('authorization')).toBeNull();
			expect(await r.headerValue('cookie')).toBeNull();
			expect((await r.headerValue('referer')) ?? '').toBe('');
		}
		for (const r of toServer) {
			const payload = `${decodeURIComponent(r.url())} ${r.postData() ?? ''}`;
			expect(payload).not.toContain('私は学校');
			expect(payload).not.toContain('それから');
			expect(payload).not.toContain('addon-site.test');
			expect((await r.headerValue('referer')) ?? '').not.toContain('addon-site.test');
			if (r.method() !== 'OPTIONS') expect(await r.headerValue('authorization')).toBe(`Bearer ${token}`);
		}
		const windows = toServer
			.filter((r) => r.url().includes('/api/lookup?'))
			.map((r) => new URL(r.url()).searchParams.get('text') ?? '');
		expect(windows.length).toBeGreaterThan(0);
		expect(windows.every((w) => w.startsWith('水'))).toBe(true);
	} finally {
		await ctx.close();
	}
});

test('a page that embeds the add-on’s frame itself, with a key it chose, gets no session', async ({
	server,
	learner
}) => {
	const token = await makeToken(learner);
	const ctx = await launch();
	const sent: string[] = [];
	ctx.on('request', (r) => {
		if (r.url().startsWith(server.url)) sent.push(r.url());
	});
	try {
		await signIn(ctx, server.url, token);
		sent.length = 0;
		// The hostile page: frame.html at the add-on's published id, then the connect message as the frame's parent.
		const page = await openSite(
			ctx,
			`<!doctype html><html><body><p id="c" lang="ja">学校に行きます。</p><iframe id="f" src="chrome-extension://${ADDON_ID}/frame.html#k"></iframe><script>
			window.answers = [];
			const f = document.getElementById('f');
			f.addEventListener('load', () => {
				const c = new MessageChannel();
				c.port1.onmessage = (e) => window.answers.push(e.data);
				f.contentWindow.postMessage({ qinqin: 1, type: 'connect', key: 'k' }, '*', [c.port2]);
				c.port1.postMessage({ qinqin: 1, type: 'point', sentence: '水を飲みます。', offset: 0, anchor: { x: 1, y: 1, w: 1, h: 1 } });
				window.connected = true;
			});
			</script></body></html>`
		);
		// Two walls, each enough alone (checked once by removing the other): Chromium refuses a page's load of the
		// static URL of a use_dynamic_url resource (the iframe still fires load, empty), and a frame that does load
		// (Firefox has no dynamic URL) waits for the background, which never heard of key k.
		await expect
			.poll(() => page.evaluate(() => (window as unknown as { connected?: boolean }).connected === true))
			.toBe(true);
		// A control instead of a fixed wait: the real add-on looks up a word on the same page. Once that lookup reached
		// the server, the hostile frame had every chance to send its own; none of its sentence may have left.
		await page.keyboard.down('Shift');
		await hover(page, '#c', '学');
		await expect.poll(() => sent.some((u) => decodeURIComponent(u).includes('学校'))).toBe(true);
		expect(await page.evaluate(() => (window as unknown as { answers: unknown[] }).answers)).toEqual([]);
		expect(sent.filter((u) => decodeURIComponent(u).includes('水を飲'))).toEqual([]);
	} finally {
		await ctx.close();
	}
});

test('the options page fits a phone and says when the server refuses the token', async ({ server, learner }) => {
	const token = await makeToken(learner);
	const ctx = await launch();
	try {
		const options = await signIn(ctx, server.url, token);
		await options.setViewportSize(PHONE);
		await expectNoSidewaysScroll(options, 'the add-on options page');
		await expect(options.getByText(`chrome-extension://${ADDON_ID}`)).toBeVisible();

		await learner.api.call('DELETE', '/api/account/tokens');
		await options.getByRole('button', { name: 'Check' }).click();
		await expect(
			options.getByText('The server did not accept this token. Check it, or make a new one.')
		).toBeVisible();
	} finally {
		await ctx.close();
	}
});

test('the popup follows the workspace’s hidden romanisation', async ({ server, learner }) => {
	const token = await makeToken(learner);
	const ctx = await launch();
	try {
		await signIn(ctx, server.url, token, 'Chinese');
		const page = await openSite(
			ctx,
			'<!doctype html><html lang="zh"><head><meta charset="utf-8"></head><body style="font-size: 24px; padding: 40px"><p id="z">你好，中国。</p></body></html>'
		);
		const lookUp = async () => {
			await page.keyboard.down('Shift');
			await hover(page, '#z', '你');
			const popup = (await addonFrame(page)).getByRole('dialog', { name: /你好/ });
			await expect(popup).toContainText('hello');
			await page.keyboard.up('Shift');
			return popup;
		};
		// Shown by default, as in the reader.
		await expect(await lookUp()).toContainText('nǐ hǎo');

		// Settings → Study → Romanisation: Show pinyin and Show bopomofo on Never (settings/romanisation.json); a page
		// loaded afterwards has a new frame, which reads the workspace again.
		await learner.api.call('PUT', `/api/workspaces/${learner.workspaces.zh}`, {
			settings: { romanisation: { pinyin: 'never', bopomofo: 'never' } }
		});
		await page.reload();
		const text = await (await lookUp()).innerText();
		expect(text).not.toMatch(/[āáǎàēéěèīíǐìōóǒòūúǔùǖǘǚǜ]/);
		expect(text).not.toMatch(/[\u3100-\u312f]/);
	} finally {
		await ctx.close();
	}
});

test('the toolbar panel: not set up, then its switch stops lookups on open pages and stays off after a restart (#372)', async ({
	server,
	learner
}) => {
	const token = await makeToken(learner);
	const profile = mkdtempSync(join(work, 'profile-'));
	let ctx = await launch(profile);
	const lookups: string[] = [];
	const watch = (c: BrowserContext) =>
		c.on('request', (r) => {
			if (r.url().startsWith(`${server.url}/api/lookup?`))
				lookups.push(new URL(r.url()).searchParams.get('text') ?? '');
		});
	watch(ctx);
	const panelUrl = `chrome-extension://${ADDON_ID}/popup.html`;
	try {
		// Before set-up: the panel says so and offers the settings (the browser opens the options page in a tab).
		let panel = await ctx.newPage();
		await panel.goto(panelUrl);
		await expect(panel.getByRole('heading', { name: 'Not set up yet' })).toBeVisible();
		const opened = ctx.waitForEvent('page');
		await panel.getByRole('button', { name: 'Open settings' }).click();
		expect((await opened).url()).toBe(`chrome-extension://${ADDON_ID}/options.html`);

		await signIn(ctx, server.url, token);
		await panel.reload();
		await expect(
			panel.getByRole('radiogroup', { name: 'Workspace' }).getByRole('radio', { checked: true })
		).toContainText('Japanese');
		const toggle = panel.getByRole('switch', { name: 'Look up words' });
		await expect(toggle).toBeChecked();
		await expect(panel.getByText('Hold Shift and point at a word to look it up.')).toBeVisible();
		expect(await panel.content()).not.toContain(token);

		// On: a lookup opens on the page.
		const page = await openSite(ctx);
		await page.keyboard.down('Shift');
		await hover(page, '#b', '水');
		const popup = (await addonFrame(page)).getByRole('dialog', { name: /水/ });
		await expect(popup).toBeVisible();
		await page.keyboard.up('Shift');

		// Off in the panel: the open popup closes (the page heard the switch) and nothing more is looked up.
		await toggle.click();
		await expect(toggle).not.toBeChecked();
		await expect(panel.getByText('Lookups are off on every page.')).toBeVisible();
		await expect(popup).toBeHidden();
		const whileOff = lookups.length;
		await page.keyboard.down('Shift');
		await hover(page, '#a', '学');
		await page.keyboard.up('Shift');

		// Still off after a browser restart.
		await ctx.close();
		ctx = await launch(profile);
		watch(ctx);
		panel = await ctx.newPage();
		await panel.goto(panelUrl);
		const again = panel.getByRole('switch', { name: 'Look up words' });
		await expect(again).not.toBeChecked();

		// On again: a page looks up. Its lookup reaching the server is the control: the hover while off sent none.
		await again.click();
		await expect(again).toBeChecked();
		const later = await openSite(ctx);
		await later.keyboard.down('Shift');
		await hover(later, '#b', '飲');
		await expect.poll(() => lookups.some((w) => w.startsWith('飲'))).toBe(true);
		// The hover while off went over は and 学 (#a); the control's only over #b.
		expect(lookups.slice(whileOff).filter((w) => /^[私は学]/.test(w))).toEqual([]);

		// Search opens the word on the server in a new tab.
		await panel.getByLabel('Word to look up').fill('水');
		const results = ctx.waitForEvent('page');
		await panel.getByLabel('Word to look up').press('Enter');
		const tab = await results;
		await tab.waitForURL((u) => u.pathname === '/search');
		expect(new URL(tab.url()).searchParams.get('q')).toBe('水');
		expect(tab.url().startsWith(server.url)).toBe(true);
	} finally {
		await ctx.close();
	}
});

test('the add-on’s pages pass the accessibility audit (axe, as axe.spec.ts audits the app)', async ({
	server,
	learner
}) => {
	const token = await makeToken(learner);
	const ctx = await launch();
	const found: AxeFinding[] = [];
	try {
		const panel = await ctx.newPage();
		await panel.goto(`chrome-extension://${ADDON_ID}/popup.html`);
		await expect(panel.getByRole('heading', { name: 'Not set up yet' })).toBeVisible();
		found.push(...(await axeFindings(panel, 'toolbar panel, not set up')));

		const options = await ctx.newPage();
		await options.goto(`chrome-extension://${ADDON_ID}/options.html`);
		await expect(options.getByLabel('Server address')).toBeVisible();
		found.push(...(await axeFindings(options, 'options page, empty')));
		await options.close();
		const connected = await signIn(ctx, server.url, token);
		found.push(...(await axeFindings(connected, 'options page, connected')));

		await panel.reload();
		await expect(panel.getByRole('switch', { name: 'Look up words' })).toBeChecked();
		found.push(...(await axeFindings(panel, 'toolbar panel, set up')));

		const page = await openSite(ctx);
		await page.keyboard.down('Shift');
		await hover(page, '#b', '水');
		const frame = await addonFrame(page);
		await expect(frame.getByRole('dialog', { name: /水/ })).toContainText('water');
		await page.keyboard.up('Shift');
		// The lookup frame on its own: the test page around it is not the add-on's.
		found.push(...(await axeFrameFindings(frame, 'lookup popup')));
	} finally {
		await ctx.close();
	}
	expect(found, 'axe violations').toEqual([]);
});

test('the update notice: a day after its last check a page wakes the background, which asks GitHub once (#754)', async () => {
	// A first start turns the check off, so the second start's own check sends nothing and this test decides when the
	// next one runs. GitHub's answer is routed (no test reaches GitHub, support/addon.ts): a newer release than any
	// build's version, with a link the add-on must not use.
	const profile = mkdtempSync(join(work, 'profile-'));
	let ctx = await launch(profile);
	const first = await ctx.newPage();
	await first.goto(`chrome-extension://${ADDON_ID}/options.html`);
	await startCheckDone(first);
	await setLocal(first, { updateCheck: false });
	await ctx.close();
	ctx = await launch(profile);
	const asked: string[] = [];
	try {
		await ctx.route(RELEASES_LATEST, async (route) => {
			asked.push(route.request().url());
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				headers: { 'access-control-allow-origin': '*' },
				body: JSON.stringify({
					tag_name: 'v99.0.0',
					draft: false,
					prerelease: false,
					html_url: 'https://evil.example/'
				})
			});
		});
		// The release page opens in a tab; it is not fetched from GitHub either.
		await ctx.route('https://github.com/**', (route) =>
			route.fulfill({ contentType: 'text/html', body: '<!doctype html>' })
		);
		const options = await ctx.newPage();
		await options.goto(`chrome-extension://${ADDON_ID}/options.html`);
		const updates = options.getByRole('region', { name: 'Updates' });
		const toggle = updates.getByRole('switch', { name: 'Check for add-on updates' });
		await expect(toggle).not.toBeChecked();
		// Off, a page sends nothing.
		await openSite(ctx);
		// On again, with the last check a day old.
		await setLocal(options, { updateStatus: { checkedAt: 0, latest: null } });
		await toggle.click();
		await expect(toggle).toBeChecked();
		expect(asked).toEqual([]);

		// A page asks the background for its settings: the check runs, once, however many pages open.
		await openSite(ctx);
		await openSite(ctx);
		await expect(options.getByRole('region', { name: 'Version 99.0.0 is available.' })).toBeVisible();
		expect(asked).toEqual([RELEASES_LATEST]);

		const panel = await ctx.newPage();
		await panel.goto(`chrome-extension://${ADDON_ID}/popup.html`);
		const notice = panel.getByRole('region', { name: 'Version 99.0.0 is available.' });
		await expect(notice).toBeVisible();
		const found = await axeFindings(panel, 'toolbar panel, update notice');
		found.push(...(await axeFindings(options, 'options page, update notice')));
		expect(found, 'axe violations').toEqual([]);

		// The release page is built from the tag, never the answer's link.
		const opened = ctx.waitForEvent('page');
		await notice.getByRole('button', { name: 'Release page' }).click();
		const tab = await opened;
		await expect.poll(() => tab.url()).toBe('https://github.com/Elaktrato/qinqin/releases/tag/v99.0.0');
		await tab.close();

		// Later hides it on both pages until a newer version.
		await notice.getByRole('button', { name: 'Later' }).click();
		await expect(notice).toBeHidden();
		await expect(options.getByText('Version 99.0.0 is available.')).toBeHidden();
		expect(asked).toHaveLength(1);
	} finally {
		await ctx.close();
	}
});
