import { testContext, type TestContext, workspacesState } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { FLASHCARDS_ID, READER_ID } from '#lib/features/index.ts';
import { frameSections } from './sections';
import PhoneHarness from './testing/PhoneHarness.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const sections = frameSections({
	list: [
		{ id: FLASHCARDS_ID, enabled: true },
		{ id: READER_ID, enabled: true }
	],
	status: 'ready'
});
const ws = (id: number, language: string, name = '') => ({ id, language, name, settings: {}, updatedAt: '' });

function signIn(admin = false) {
	ctx.app.auth.set({
		token: 'tok',
		user: {
			id: 1,
			username: 'mei',
			admin,
			email: null,
			emailVerified: false,
			mustChangePassword: false,
			createdAt: 't'
		}
	});
}

async function openDrawer(current: string | null = 'reader') {
	render(PhoneHarness, { props: { sections, current }, context: ctx.context });
	const opener = screen.getByRole('button', { name: 'Open menu' });
	opener.focus();
	await fireEvent.click(opener);
	const drawer = await screen.findByRole('dialog', { name: 'Menu' });
	return { opener, drawer };
}

beforeEach(() => {
	localStorage.clear();
	signIn();
	ctx.session.workspaces.set({
		list: [ws(1, 'zh'), ws(2, 'ja'), ws(3, 'zh', 'Novels')],
		current: ws(3, 'zh', 'Novels')
	});
});
afterEach(() => {
	cleanup();
	ctx.app.auth.set({ token: null, user: null });
});

describe('NavDrawer', () => {
	it('a row of workspace flags, each named, the current one aria-current="true"; focus starts on it', async () => {
		const { drawer } = await openDrawer();
		const row = within(drawer).getByRole('group', { name: 'Workspaces' });
		const flags = within(row).getAllByRole('button');
		expect(flags.map((f) => f.getAttribute('aria-label'))).toEqual([
			'Workspace: Chinese',
			'Workspace: Japanese',
			'Workspace: Chinese, Novels'
		]);
		expect(flags.map((f) => f.getAttribute('aria-current'))).toEqual([null, null, 'true']);
		// Tooltips open toward the end: the drawer clips at its start edge.
		for (const f of flags)
			expect(f.parentElement?.querySelector('[role="tooltip"]')?.classList.contains('below-start')).toBe(true);
		await waitFor(() => expect(document.activeElement).toBe(flags[2]));
	});

	it('tapping a flag selects the workspace and closes the drawer, focus back on the menu button', async () => {
		const { drawer, opener } = await openDrawer();
		await fireEvent.click(within(drawer).getByRole('button', { name: 'Workspace: Japanese' }));
		expect(workspacesState(ctx.session.workspaces).current?.id).toBe(2);
		expect(screen.queryByRole('dialog')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(opener));
	});

	it('+ links to Settings → Workspaces (the new-workspace form)', async () => {
		const { drawer } = await openDrawer();
		const add = within(drawer).getByRole('link', { name: 'Add a language' });
		expect(add.getAttribute('href')).toBe('/settings?tab=workspaces#new-workspace');
	});

	it('names the current workspace and its language under the row', async () => {
		const { drawer } = await openDrawer();
		expect(drawer.querySelector('.ws-name')?.textContent?.replace(/\s+/g, ' ').trim()).toBe('Novels Chinese');
	});

	it('Home and the places with icon and label, then Notifications; aria-current on the current place', async () => {
		const { drawer } = await openDrawer('reader');
		const nav = within(drawer).getByRole('navigation', { name: 'Main' });
		const links = within(nav).getAllByRole('link');
		expect(links.map((l) => l.textContent?.trim())).toEqual([
			'Home',
			'Study',
			'Read',
			'Dictionary',
			'Progress',
			'Community',
			'Notifications'
		]);
		expect(links[0].getAttribute('href')).toBe('/');
		expect(links[6].getAttribute('href')).toBe('/announcements');
		for (const link of links) expect(link.querySelector('svg')).not.toBeNull();
		expect(links.map((l) => l.getAttribute('aria-current'))).toEqual([null, null, 'page', null, null, null, null]);
	});

	it("a member's page marks its place (Grammar → Study)", async () => {
		const { drawer } = await openDrawer('flashcards');
		const nav = within(drawer).getByRole('navigation', { name: 'Main' });
		expect(within(nav).getByRole('link', { name: 'Study' }).getAttribute('aria-current')).toBe('page');
	});

	it('Notifications carries the unread dot and says how many are new', async () => {
		Object.defineProperty(ctx.session.announcements, 'banner', { get: () => [{ id: 1 }] });
		const { drawer } = await openDrawer();
		const link = within(drawer).getByRole('link', { name: 'Notifications, 1 new' });
		expect(link.querySelector('.dot')).not.toBeNull();
	});

	it('following a link closes the drawer', async () => {
		const { drawer } = await openDrawer();
		const nav = within(drawer).getByRole('navigation', { name: 'Main' });
		const link = within(nav).getByRole('link', { name: 'Progress' });
		link.addEventListener('click', (e) => e.preventDefault());
		await fireEvent.click(link);
		expect(screen.queryByRole('dialog')).toBeNull();
	});

	it('the person at the bottom: face, name and a Settings link', async () => {
		const { drawer } = await openDrawer();
		const foot = drawer.querySelector('.account') as HTMLElement;
		expect(foot.textContent).toContain('mei');
		expect(foot.querySelector('.face, .avatar, [aria-hidden="true"]')).not.toBeNull();
		expect(within(foot).getByRole('link', { name: 'Settings' }).getAttribute('href')).toBe('/settings');
		expect(within(foot).queryByRole('button')).toBeNull();
	});

	it('Escape closes it and focus returns to the menu button', async () => {
		const { drawer, opener } = await openDrawer();
		await fireEvent.keyDown(drawer, { key: 'Escape' });
		expect(screen.queryByRole('dialog')).toBeNull();
		await waitFor(() => expect(document.activeElement).toBe(opener));
	});

	it('with no workspace, the row holds only + and focus starts on the first control', async () => {
		ctx.session.workspaces.set({ list: [], current: null });
		const { drawer } = await openDrawer();
		const row = within(drawer).getByRole('group', { name: 'Workspaces' });
		expect(within(row).queryAllByRole('button')).toEqual([]);
		await waitFor(() => expect(drawer.contains(document.activeElement)).toBe(true));
	});
});
