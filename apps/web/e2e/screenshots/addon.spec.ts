// Screenshot baselines of the browser add-on with its update notice (#754): the toolbar panel and the options page
// of the Chromium add-on, "Version 9.0.0 is available.", in qinqin Day and Night (the add-on's pages follow the
// browser's colour scheme: qinqin Day when light, qinqin Night when dark). Compared with
// e2e/screenshots/baselines/<theme>/addon-<screen>.<width>.png like baselines.spec.ts.
//
// The add-on runs in Chromium's new headless mode (support/addon.ts), which loads add-ons; no server is needed: the
// add-on is not set up, and the notice comes from what the background stores after its check (seeded here, no
// request: the stored check is from now).

import { expect, test, type BrowserContext, type Page } from '@playwright/test';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { ADDON_ID, buildAddon, launchAddon, setLocal, startCheckDone } from '../support/addon';
import { PHONE } from '../support/layout';

const THEMES = [
	{ id: 'qinqin-day', scheme: 'light' },
	{ id: 'qinqin-night', scheme: 'dark' }
] as const;

let work: string;
let unpacked: string;

// The build runs two Vite builds: about 10 s alone, more beside the other worker.
test.describe.configure({ timeout: 180_000 });

test.beforeAll(() => {
	work = mkdtempSync(join(tmpdir(), 'qinqin-addon-shots-'));
	unpacked = buildAddon(work);
});

test.afterAll(() => {
	rmSync(work, { recursive: true, force: true });
});

/** Opens an add-on page once the background's start check is stored, then stores a newer release and reloads. */
async function withNotice(
	ctx: BrowserContext,
	path: string,
	viewport: { width: number; height: number }
): Promise<Page> {
	const page = await ctx.newPage();
	await page.setViewportSize(viewport);
	await page.goto(`chrome-extension://${ADDON_ID}/${path}`);
	await startCheckDone(page);
	await setLocal(page, { updateStatus: { checkedAt: Date.now(), latest: '9.0.0' } });
	await page.reload();
	await expect(page.getByText('Version 9.0.0 is available.')).toBeVisible();
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	return page;
}

for (const theme of THEMES) {
	test(`${theme.id}: the toolbar panel and the options page with the update notice`, async () => {
		const ctx = await launchAddon(unpacked, mkdtempSync(join(work, 'profile-')), { colorScheme: theme.scheme });
		try {
			const panel = await withNotice(ctx, 'popup.html', { width: 400, height: 600 });
			await expect(panel.locator('.popup')).toHaveScreenshot([theme.id, 'addon-panel.desktop.png']);
			for (const [width, viewport] of [
				['phone', PHONE],
				['desktop', { width: 1280, height: 800 }]
			] as const) {
				const options = await withNotice(ctx, 'options.html', viewport);
				await expect(options.getByRole('switch', { name: 'Check for add-on updates' })).toBeChecked();
				await expect(options).toHaveScreenshot([theme.id, `addon-options.${width}.png`], { fullPage: true });
				await options.close();
			}
		} finally {
			await ctx.close();
		}
	});
}
