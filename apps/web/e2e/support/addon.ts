// The browser add-on in Chromium (#58, #754): the unpacked build (scripts/build-extension.mjs) and a persistent
// context that loads it. Shared by tests/browser-addon.spec.ts and screenshots/addon.spec.ts.

import { chromium, expect, type BrowserContext, type Page } from '@playwright/test';
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { repoRoot } from './build';

/** The id Chromium derives from the public key in apps/extension/manifest.json (and the server's default origin). */
export const ADDON_ID = 'keaehilnhkohflebpfgbkgehngcoecpg';
/** The add-on's update check (#754) asks this; a test that wants an answer routes it. */
export const RELEASES_LATEST = 'https://api.github.com/repos/Elaktrato/qinqin/releases/latest';
/**
 * No test reaches GitHub: the add-on's background asks for the newest release as it starts (#754), and the host
 * resolves to nothing here. A route (BrowserContext.route) still answers it, before any name is looked up. No proxy
 * either: through one (a proxy from the environment, which Chromium on Linux takes up) the proxy looks the name up,
 * not Chromium, and the request went out (#785). The add-on's tests reach only their own local server.
 */
const NO_GITHUB = ['--host-resolver-rules=MAP api.github.com ~NOTFOUND', '--no-proxy-server'];
/** The font flags of the suite's launch options (playwright.config.ts): text drawn the same as in every other shot. */
const FONT_FLAGS = ['--font-render-hinting=none', '--disable-lcd-text', '--force-color-profile=srgb'];

/** buildAddon builds the add-on into `work`/dist and returns the unpacked Chromium folder. */
export function buildAddon(work: string): string {
	execFileSync(process.execPath, [join(repoRoot, 'scripts', 'build-extension.mjs'), '--out', join(work, 'dist')], {
		stdio: 'pipe'
	});
	const unpacked = join(work, 'dist', 'chromium');
	const manifest = JSON.parse(readFileSync(join(unpacked, 'manifest.json'), 'utf8'));
	if (manifest.manifest_version !== 3) throw new Error('the Chromium build is not Manifest V3');
	return unpacked;
}

/** launchAddon starts Chromium (its new headless mode, which loads add-ons) with the unpacked add-on in `profile`. */
export async function launchAddon(
	unpacked: string,
	profile: string,
	opts: { colorScheme?: 'light' | 'dark'; viewport?: { width: number; height: number } } = {}
): Promise<BrowserContext> {
	return chromium.launchPersistentContext(profile, {
		channel: 'chromium',
		headless: true,
		locale: 'en-US',
		timezoneId: 'UTC',
		viewport: opts.viewport ?? { width: 1200, height: 800 },
		deviceScaleFactor: 1,
		colorScheme: opts.colorScheme ?? 'light',
		args: [`--disable-extensions-except=${unpacked}`, `--load-extension=${unpacked}`, ...NO_GITHUB, ...FONT_FLAGS],
		...(process.env.QINQIN_E2E_CHROMIUM ? { executablePath: process.env.QINQIN_E2E_CHROMIUM } : {})
	});
}

type LocalArea = { get(key: string): Promise<Record<string, unknown>>; set(items: object): Promise<void> };
type ExtensionGlobal = { chrome: { storage: { local: LocalArea } } };

/** setLocal writes the add-on's storage.local from one of its own pages. */
export async function setLocal(page: Page, items: Record<string, unknown>): Promise<void> {
	await page.evaluate((o) => (globalThis as unknown as ExtensionGlobal).chrome.storage.local.set(o), items);
}

/**
 * startCheckDone waits until the background stored its start check (#754): the time, written before the request.
 * GitHub is not reached, and a request without an answer writes nothing after it (#785), so a test's own
 * `updateStatus` is not overwritten afterwards.
 */
export async function startCheckDone(page: Page): Promise<void> {
	await expect
		.poll(() =>
			page.evaluate(() =>
				(globalThis as unknown as ExtensionGlobal).chrome.storage.local
					.get('updateStatus')
					.then((o) => 'updateStatus' in o)
			)
		)
		.toBe(true);
}
