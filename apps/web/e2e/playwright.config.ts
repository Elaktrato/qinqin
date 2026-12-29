// Browser end-to-end tests (#157): the real binary with the built SPA, a
// throw-away data directory and a free port per worker. Chromium only.
// Run: `npm run e2e` in apps/web (docs/wiki/Development.md).

import { fileURLToPath } from 'node:url';
import { defineConfig, devices } from '@playwright/test';

const ci = !!process.env.CI;

export default defineConfig({
	testDir: './tests',
	globalSetup: './support/global-setup.ts',
	outputDir: './test-results',
	// Flaky tests are fixed or quarantined (test.fixme with an issue), never retried.
	retries: 0,
	forbidOnly: ci,
	workers: 2,
	timeout: 60_000,
	expect: { timeout: 10_000 },
	reporter: ci ? [['list'], ['html', { open: 'never', outputFolder: './playwright-report' }]] : 'list',
	use: {
		...devices['Desktop Chrome'],
		deviceScaleFactor: 1,
		locale: 'en-US',
		timezoneId: 'UTC',
		serviceWorkers: 'allow',
		trace: 'retain-on-failure',
		screenshot: 'only-on-failure',
		video: 'retain-on-failure',
		// A browser other than the one this Playwright version installs (a local
		// pre-installed Chromium): QINQIN_E2E_CHROMIUM=/path/to/chrome.
		// The font flags pin how text is drawn (#402): without them Chromium takes hinting from its own default, which
		// differs between a stock install and a pre-installed browser that sets them, and the screenshot baselines
		// came out 2-3 % apart (narrower glyph advances on the runner).
		launchOptions: {
			args: ['--font-render-hinting=none', '--disable-lcd-text', '--force-color-profile=srgb'],
			...(process.env.QINQIN_E2E_CHROMIUM ? { executablePath: process.env.QINQIN_E2E_CHROMIUM } : {})
		}
	},
	projects: [
		{ name: 'chromium' },
		// Every screen at 360 px in each translated interface language (#144, #145, #146, Spanish, Croatian, Korean, Malay, Lithuanian, French, Italian, Portuguese, Russian): the phone-width spec again with
		// a browser that asks for that language, which the app negotiates (no stored setting in a fresh account). The
		// group permissions spec too (#446): its "Saved." status and controls, read through msg(), in each language.
		{ name: 'chromium-de', use: { locale: 'de-DE' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-ja', use: { locale: 'ja-JP' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-es', use: { locale: 'es-ES' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-hr', use: { locale: 'hr-HR' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-ko', use: { locale: 'ko-KR' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-lt', use: { locale: 'lt-LT' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-ms', use: { locale: 'ms-MY' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-fr', use: { locale: 'fr-FR' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-it', use: { locale: 'it-IT' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-pt', use: { locale: 'pt-PT' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-ru', use: { locale: 'ru-RU' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		{ name: 'chromium-zh', use: { locale: 'zh-CN' }, testMatch: /(phone-width|group-permissions)\.spec\.ts$/ },
		// Screenshot baselines per theme (#402): e2e/screenshots/, compared with e2e/screenshots/baselines/<theme>/
		// <screen>.<width>.png (no platform suffix: the suite runs on Linux only). Updated on purpose with
		// `npm run e2e:baselines` (docs/wiki/Development.md, "Screenshot baselines").
		{
			name: 'screenshots',
			testDir: './screenshots',
			snapshotPathTemplate: '{testDir}/baselines/{arg}{ext}',
			// bypassCSP: the capture stylesheet and the stopped animations are inline styles Playwright adds, which the
			// app's policy refuses; the policy itself is checked by the other projects (csp.spec.ts and every spec's fixture).
			use: { reducedMotion: 'reduce', serviceWorkers: 'block', bypassCSP: true },
			// A project's expect replaces the suite's whole expect block: the 10 s timeout is restated, or the shots'
			// steps (a scanned PDF read by the server, say) fall back to Playwright's 5 s.
			expect: {
				timeout: 10_000,
				toHaveScreenshot: {
					animations: 'disabled',
					caret: 'hide',
					scale: 'css',
					// Per pixel: the default colour distance (anti-aliasing); per shot: at most 0.1 % of the pixels may
					// differ, room for a font-rendering difference between machines, not for a changed word or colour.
					threshold: 0.2,
					maxDiffPixelRatio: 0.001,
					stylePath: fileURLToPath(new URL('./screenshots/capture.css', import.meta.url))
				}
			}
		},
		// The README gallery in qinqin Night (e2e/readme/gallery.spec.ts): PNGs written to e2e/readme-output, nothing
		// compared. Only with QINQIN_E2E_README=1, so `npm run e2e` (and CI's e2e job) never runs it; the
		// render-screenshots workflow does (docs/wiki/Development.md, "Rendering screenshots in CI").
		...(process.env.QINQIN_E2E_README === '1'
			? [
					{
						name: 'readme',
						testDir: './readme',
						use: { reducedMotion: 'reduce' as const, serviceWorkers: 'block' as const, bypassCSP: true }
					}
				]
			: [])
	]
});
