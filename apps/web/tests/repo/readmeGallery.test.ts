import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const repo = resolve(__dirname, '../../../..');
const readme = readFileSync(resolve(repo, 'README.md'), 'utf8');
const section = readme.split(/^## Screenshots$/m)[1]?.split(/^## /m)[0] ?? '';
const links = [...section.matchAll(/!\[([^\]]*)\]\(([^)]+)\)/g)].map((m) => ({
	alt: m[1].trim(),
	path: m[2]
}));

// The README gallery in the house theme qinqin Night (owner decision 2026-12-07), rendered in CI by the
// Playwright project `readme` (apps/web/e2e/readme/gallery.spec.ts).
const WANT = [
	'home-1440-qinqin-night.png',
	'session-1440-qinqin-night.png',
	'reader-1440-qinqin-night.png',
	'reader-sheet-360-qinqin-night.png',
	'journal-1440-qinqin-night.png',
	'search-entry-1440-qinqin-night.png',
	'stats-overview-1440-qinqin-night.png',
	'stats-characters-1024-qinqin-night.png',
	'stats-week-360-qinqin-night.png',
	'drawer-360-qinqin-night.png',
	'decks-1024-qinqin-night.png',
	'settings-appearance-360-qinqin-night.png',
	'sign-in-360-qinqin-night.png'
];

const dir = resolve(repo, 'docs/assets/screenshots');
const files = readdirSync(dir)
	.filter((name) => name.endsWith('.png'))
	.sort();

// Ruling (wiki move, 2026-11-18): the README is a short front page, so it shows three screenshots and keeps the
// other ten in a collapsed "More screenshots" block. Every image in docs/assets/screenshots stays linked from
// the README: the wiki allows no images, so an image the README drops would be an orphan file.
const VISIBLE = 3;

describe('README screenshot gallery', () => {
	it('links the 13 images in order, each with alt text', () => {
		expect(links.map((link) => link.path)).toEqual(WANT.map((name) => `docs/assets/screenshots/${name}`));
		for (const link of links) expect(link.alt.length, link.path).toBeGreaterThan(0);
	});

	it('shows the first three and folds the rest into one details block', () => {
		const [open, rest = ''] = section.split(/^<details>$/m);
		expect([...open.matchAll(/!\[/g)].length).toBe(VISIBLE);
		expect(rest).toMatch(/^<summary>More screenshots<\/summary>$/m);
		expect(rest).toMatch(/^<\/details>$/m);
		expect([...rest.matchAll(/!\[/g)].length).toBe(WANT.length - VISIBLE);
	});

	// The status badges under the title are the only remote images: the workflows' own badges and shields.io.
	const BADGE =
		/^https:\/\/(github\.com\/Elaktrato\/qinqin\/actions\/workflows\/[\w-]+\.yml\/badge\.svg|img\.shields\.io\/)/;

	it('links only images that exist', () => {
		for (const m of readme.matchAll(/!\[[^\]]*\]\(([^)]+)\)/g)) {
			if (BADGE.test(m[1])) continue;
			expect(existsSync(resolve(repo, m[1])), m[1]).toBe(true);
		}
	});

	it('keeps the status badges in the title block, before the first section', () => {
		const head = readme.split(/^## /m)[0];
		for (const m of readme.matchAll(/!\[[^\]]*\]\((https:[^)]+)\)/g)) {
			expect(m[1], 'a remote image that is not a status badge').toMatch(BADGE);
			expect(head.includes(m[0]), m[1]).toBe(true);
		}
	});

	it('links every PNG in docs/assets/screenshots', () => {
		expect(files).toEqual([...WANT].sort());
	});

	it('keeps each image a PNG under 400 KB and the folder under 5 MB', () => {
		let total = 0;
		for (const name of files) {
			const path = resolve(dir, name);
			const size = statSync(path).size;
			expect(size, name).toBeLessThan(400 * 1024);
			expect(readFileSync(path).subarray(0, 8).toString('hex'), name).toBe('89504e470d0a1a0a');
			total += size;
		}
		expect(total).toBeLessThan(5 * 1024 * 1024);
	});
});
