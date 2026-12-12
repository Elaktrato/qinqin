#!/usr/bin/env node
// Screenshots of the component gallery (#355): every <section data-gallery> of the written gallery page in qinqin Day
// and Night, as small PNGs (device scale 1) for docs/superpowers/screenshots/v0.11.0/355/. Never run by the build:
//
//   QINQIN_UI_GALLERY=<dir> npx vitest run --project gallery      (writes <dir>/gallery.html)
//   node scripts/gallery-shots.mjs <dir>/gallery.html <out dir> [Part,Part…]
//
// The optional third argument keeps only the sections that show one of those parts (#357 shot only the water).
// QINQIN_SHOTS_MOTION=no-preference screenshots with motion allowed (finished animations at their end state);
// the default is reduced motion.
//
// Uses the Playwright Chromium already installed for the e2e tests.
import { mkdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { chromium } from '@playwright/test';

const [page, out, only] = process.argv.slice(2);
const keep = only ? new Set(only.split(',')) : null;
const motion = process.env.QINQIN_SHOTS_MOTION === 'no-preference' ? 'no-preference' : 'reduce';
if (!page || !out) {
	console.error('usage: node scripts/gallery-shots.mjs <gallery.html> <out dir>');
	process.exit(2);
}
const THEMES = [
	['qinqin-day', 'day'],
	['qinqin-night', 'night']
];

mkdirSync(out, { recursive: true });
const browser = await chromium.launch();
try {
	const ctx = await browser.newContext({
		viewport: { width: 900, height: 900 },
		deviceScaleFactor: 1,
		reducedMotion: motion
	});
	const tab = await ctx.newPage();
	await tab.goto(pathToFileURL(resolve(page)).href);
	await tab.evaluate(() => document.fonts.ready);
	let n = 0;
	for (const [id, name] of THEMES) {
		await tab.evaluate((theme) => document.documentElement.setAttribute('data-gallery-theme', theme), id);
		for (const section of await tab.$$('section[data-gallery]')) {
			const parts = (await section.getAttribute('data-gallery')).split(' ');
			if (keep && !parts.some((p) => keep.has(p))) continue;
			await section.screenshot({ path: join(out, `${parts.join('-')}.${name}.png`), animations: 'disabled' });
			n++;
		}
	}
	console.log(`wrote ${n} screenshots to ${out}`);
} finally {
	await browser.close();
}
