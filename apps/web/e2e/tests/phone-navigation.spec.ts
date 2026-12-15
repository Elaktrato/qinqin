// Flow 5: the phone bottom bar (#188; the five places of #356) at 360 px, and
// Home's edit mode → Bottom bar (#493; before, Settings → Layout) → Phone navigation switching to the side menu
// and back. `/?edit=bar` opens it; the old `/settings?tab=layout#bottom-bar` leads there too.

import type { Locator, Page } from '@playwright/test';
import { expect, signedInState, test } from '../support/fixtures';

const PHONE = { width: 360, height: 740 };
test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

/** The bar's bottom edge is the screen's bottom edge (within a pixel). */
async function expectAtBottom(bar: Locator): Promise<void> {
	await expect(bar).toBeInViewport();
	const box = await bar.boundingBox();
	expect(box, 'the bar is rendered').not.toBeNull();
	expect(Math.abs(box!.y + box!.height - PHONE.height), `bar bottom at ${box!.y + box!.height}`).toBeLessThanOrEqual(
		1
	);
}

/**
 * Scrolls whatever scrolls the page (the document or the page panel) to a
 * fraction of its range and checks that it moved: the page is longer than the
 * screen.
 */
async function scrollPageTo(page: Page, fraction: number): Promise<void> {
	const moved = await page.evaluate((f) => {
		const candidates = [document.scrollingElement, ...document.querySelectorAll('*')].filter(
			(el): el is Element =>
				el !== null &&
				el.scrollHeight > el.clientHeight + 40 &&
				(el === document.scrollingElement || /(auto|scroll)/.test(getComputedStyle(el).overflowY))
		);
		const el = candidates.sort((a, b) => b.scrollHeight - b.clientHeight - (a.scrollHeight - a.clientHeight))[0];
		if (!el) return -1;
		el.scrollTop = Math.round((el.scrollHeight - el.clientHeight) * f);
		return el.scrollTop;
	}, fraction);
	expect(moved, 'the page is longer than the screen and scrolled').toBeGreaterThan(0);
}

test('the bottom bar navigates; the side menu option replaces it and the choice is kept', async ({
	page,
	learner,
	browser,
	baseURL
}) => {
	await page.goto('/');
	const bar = page.getByRole('navigation', { name: 'Main' });
	await expect(bar).toBeVisible();
	// The five places, no More (lib/frame/barItems.ts).
	await expect(bar.getByRole('link')).toHaveText(['Study', 'Read', 'Dictionary', 'Progress', 'Community']);
	await expect(bar.getByRole('button', { name: 'More' })).toHaveCount(0);
	// The bar sits on the bottom edge; no menu button in bar mode.
	await expectAtBottom(bar);
	await expect(page.getByRole('button', { name: 'Open menu' })).toHaveCount(0);

	await bar.getByRole('link', { name: 'Read' }).click();
	await expect(page).toHaveURL(/\/reader$/);
	await expect(page.getByRole('heading', { level: 1, name: 'Read' })).toBeAttached();
	await expect(bar.getByRole('link', { name: 'Read' })).toHaveAttribute('aria-current', 'page');
	// Study is a place: following it shows the place (no study modal); a member's page keeps it current.
	await bar.getByRole('link', { name: 'Study' }).click();
	await expect(page).toHaveURL(/\/study$/);
	await expect(page.getByRole('heading', { level: 1, name: 'Study' })).toBeVisible();
	await expect(page.getByRole('dialog')).toHaveCount(0);
	await page.getByRole('list', { name: 'Ways to study' }).getByRole('link', { name: 'Decks' }).click();
	await expect(page).toHaveURL(/\/flashcards$/);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await expect(bar.getByRole('link', { name: 'Study' })).toHaveAttribute('aria-current', 'page');
	await expect(bar.getByRole('link', { name: 'Read' })).not.toHaveAttribute('aria-current', 'page');

	// The old Settings address opens Home's edit mode at the bottom bar, and the address goes back to Home.
	await page.goto('/settings?tab=layout#bottom-bar');
	await expect(page.getByRole('heading', { level: 2, name: 'Edit home page' })).toBeVisible();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.locator('[data-section="reader"]').getByRole('switch', { name: /^Read/ })).toBeVisible();

	// A page longer than the screen: the bar stays on the bottom edge mid-page and at the end.
	await scrollPageTo(page, 0.5);
	await expectAtBottom(bar);
	await scrollPageTo(page, 1);
	await expectAtBottom(bar);

	// Side menu: the bar goes, the top bar gets a menu button that opens the drawer.
	await page.getByRole('radio', { name: /Side menu/ }).check();
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeHidden();
	await page.getByRole('button', { name: 'Open menu' }).click();
	const drawer = page.getByRole('navigation', { name: 'Main' });
	await expect(drawer).toBeVisible();
	await expect(drawer.getByRole('link', { name: 'Progress' })).toBeVisible();
	await drawer.getByRole('link', { name: 'Home' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeHidden();

	// The choice belongs to the account: another device (a fresh browser with
	// nothing stored but the session) opens in side-menu mode.
	const other = await browser.newContext({
		baseURL,
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: signedInState(baseURL!, learner)
	});
	try {
		const phone = await other.newPage();
		await phone.goto('/');
		await expect(phone.getByRole('button', { name: 'Open menu' })).toBeVisible();
		await expect(phone.getByRole('navigation', { name: 'Main' })).toBeHidden();
	} finally {
		await other.close();
	}

	// And back to the bottom bar.
	await page.goto('/?edit=bar');
	await page.getByRole('radio', { name: /Bottom bar/ }).check();
	await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Open menu' })).toHaveCount(0);
	await expectAtBottom(page.getByRole('navigation', { name: 'Main' }));
});

// #293, #356: in bottom-bar mode the top bar starts with the logo, a link to Home,
// on every page (pages with their own title too); the page keeps its h1.
test('in bottom-bar mode the top bar shows the logo, a link to Home, on every page', async ({ page, learner }) => {
	const entry = await learner.entryId('ja', '学校');
	const banner = page.getByRole('banner');
	const pages: { path: string; heading: RegExp; hidden: string[] }[] = [
		{ path: '/', heading: /./, hidden: [] },
		{ path: '/flashcards', heading: /./, hidden: ['Decks'] },
		{ path: '/reader', heading: /^Read$/, hidden: ['Reader', 'Library'] },
		{ path: '/search', heading: /./, hidden: ['Search'] },
		{ path: `/entry/${entry}`, heading: /^学校$/, hidden: ['学校', 'Search'] },
		{ path: '/settings', heading: /^Settings$/, hidden: ['Settings'] }
	];
	for (const { path, heading, hidden } of pages) {
		await test.step(path, async () => {
			await page.goto(path);
			await expect(page.getByRole('heading', { level: 1, name: heading })).toBeVisible();
			await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1);
			const logo = banner.getByRole('link', { name: 'qinqin, home' });
			await expect(logo).toBeVisible();
			await expect(logo).toHaveAttribute('href', '/');
			if (path === '/') await expect(logo).toHaveAttribute('aria-current', 'page');
			else await expect(logo).not.toHaveAttribute('aria-current', 'page');
			// The logo is the bar's first focusable item; the bar names no section or page.
			const first = await banner.evaluate((el) =>
				el.querySelector('a[href], button, input, select, textarea, [tabindex]')?.getAttribute('aria-label')
			);
			expect(first).toBe('qinqin, home');
			const text = (await banner.innerText()).trim();
			for (const name of hidden) expect(text, `the bar on ${path}`).not.toContain(name);
			// A 44 px touch target (the 46 px logo in a 52 px link) in the 4 rem bar.
			const box = await logo.boundingBox();
			expect(box!.width).toBeGreaterThanOrEqual(44);
			expect(box!.height).toBeGreaterThanOrEqual(44);
		});
	}
	// The logo goes Home.
	await banner.getByRole('link', { name: 'qinqin, home' }).click();
	await expect(page).toHaveURL(/\/$/);
	await expect(banner.getByRole('link', { name: 'qinqin, home' })).toHaveAttribute('aria-current', 'page');

	// Side menu: the menu button comes before the logo; still no page title (#356).
	await page.goto('/?edit=bar');
	await page.getByRole('radio', { name: /Side menu/ }).check();
	await expect(banner.getByRole('button', { name: 'Open menu' })).toBeVisible();
	await expect(banner.getByRole('link', { name: 'qinqin, home' })).toBeVisible();
	expect((await banner.innerText()).trim()).not.toContain('Settings');
});
