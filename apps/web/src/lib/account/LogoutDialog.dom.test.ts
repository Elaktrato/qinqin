import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { requestSignOut } from './signOut';
import LogoutDialog from './LogoutDialog.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

function queue(userId: number, ids: string[]): void {
	localStorage.setItem(
		'qinqin.study.pending.v2',
		JSON.stringify(
			ids.map((id) => ({
				userId,
				queuedAt: new Date().toISOString(),
				event: { id, workspaceId: 1, device: 'web', ts: 't', type: 'review', payload: {} }
			}))
		)
	);
}

beforeEach(() => {
	// jsdom has no <dialog>.showModal
	HTMLDialogElement.prototype.showModal = function () {
		this.setAttribute('open', '');
	};
	localStorage.clear();
	localStorage.setItem('qinqin.token', 'tok');
	ctx.app.auth.set({ token: 'tok', user: { id: 1, username: 'u' } as never });
	vi.stubGlobal(
		'fetch',
		vi.fn(() => Promise.reject(new Error('offline')))
	);
	vi.spyOn(console, 'warn').mockImplementation(() => {});
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

describe('sign-out with unsent reviews', () => {
	it('signs out at once when nothing is queued', async () => {
		await requestSignOut(ctx.app);
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(ctx.app.logoutPrompt).toBeNull();
	});

	it('asks, with Stay signed in focused, when reviews cannot be sent', async () => {
		queue(1, ['a', 'b']);
		await requestSignOut(ctx.app);
		expect(localStorage.getItem('qinqin.token')).toBe('tok');
		render(LogoutDialog, { context: ctx.context });
		expect(
			screen.getByText('2 reviews have not been sent yet. If you sign out now they are deleted from this device.')
		).toBeTruthy();
		expect(document.activeElement?.textContent).toBe('Stay signed in');
	});

	it('names the card changes made offline beside the reviews (#455)', async () => {
		queue(1, ['a']);
		const items = JSON.parse(localStorage.getItem('qinqin.study.pending.v2')!);
		const body = {
			id: 'c-vocab-5',
			kind: 'vocab',
			entryId: 5,
			deckIds: ['general'],
			skipKinds: [],
			createdAt: 't',
			extra: {}
		};
		items.push({
			userId: 1,
			queuedAt: new Date().toISOString(),
			row: { key: 'row:1:cards:c-vocab-5', workspaceId: 1, collection: 'cards', mode: 'add', body, stamp: 't' }
		});
		localStorage.setItem('qinqin.study.pending.v2', JSON.stringify(items));
		await requestSignOut(ctx.app);
		render(LogoutDialog, { context: ctx.context });
		expect(screen.getByText('Sign out with unsent changes?')).toBeTruthy();
		expect(
			screen.getByText(
				'Not sent yet: 1 review and 1 new card. If you sign out now, they are deleted from this device.'
			)
		).toBeTruthy();
	});

	it('Stay keeps the token and the queue; Escape does the same', async () => {
		queue(1, ['a']);
		await requestSignOut(ctx.app);
		const { container } = render(LogoutDialog, { context: ctx.context });
		await fireEvent.click(screen.getByText('Stay signed in'));
		expect(localStorage.getItem('qinqin.token')).toBe('tok');
		expect(localStorage.getItem('qinqin.study.pending.v2')).not.toBeNull();
		ctx.app.logoutPrompt = 1;
		await fireEvent(container.querySelector('dialog')!, new Event('cancel', { cancelable: true }));
		expect(ctx.app.logoutPrompt).toBeNull();
		expect(localStorage.getItem('qinqin.token')).toBe('tok');
	});

	it('Sign out and delete them clears the queue and the session', async () => {
		queue(1, ['a']);
		await requestSignOut(ctx.app);
		render(LogoutDialog, { context: ctx.context });
		await fireEvent.click(screen.getByText('Sign out and delete them'));
		expect(localStorage.getItem('qinqin.token')).toBeNull();
		expect(localStorage.getItem('qinqin.study.pending.v2')).toBeNull();
	});

	it("keeps another user's queue when this one deletes theirs", async () => {
		localStorage.setItem(
			'qinqin.study.pending.v2',
			JSON.stringify(
				[1, 2].map((u) => ({
					userId: u,
					queuedAt: new Date().toISOString(),
					event: { id: `e${u}`, workspaceId: 1, device: 'web', ts: 't', type: 'review', payload: {} }
				}))
			)
		);
		await requestSignOut(ctx.app);
		render(LogoutDialog, { context: ctx.context });
		await fireEvent.click(screen.getByText('Sign out and delete them'));
		const left = JSON.parse(localStorage.getItem('qinqin.study.pending.v2') ?? '[]');
		expect(left.map((i: { userId: number }) => i.userId)).toEqual([2]);
	});
});
