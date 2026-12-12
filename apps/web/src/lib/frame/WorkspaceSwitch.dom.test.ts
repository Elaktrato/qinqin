// The phone workspace switcher (v0.11.0 WorkspaceSwitch board, #356, #398): the flag opens a sheet listing the
// workspaces in the person's order, "Current" on the one in use, then "Add a language" and "Manage workspaces".
import { testContext, type TestContext, workspacesState } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import WorkspaceSwitch from './WorkspaceSwitch.svelte';

let ctx: TestContext = testContext();
const ws = (id: number, language: string, name = '') => ({ id, language, name, settings: {}, updatedAt: '' });

beforeEach(() => {
	ctx = testContext();
	ctx.session.workspaces.set({ list: [ws(1, 'zh'), ws(2, 'ja'), ws(3, 'zh', 'Novels')], current: ws(1, 'zh') });
});
afterEach(() => cleanup());

async function open() {
	render(WorkspaceSwitch, { context: ctx.context });
	const flag = screen.getByRole('button', { name: 'Workspace: Chinese' });
	await fireEvent.click(flag);
	return { flag, sheet: await screen.findByRole('dialog', { name: 'Workspaces' }) };
}

describe('WorkspaceSwitch', () => {
	it('the flag is a 44px button named after the workspace, a dialog opener with a tooltip', () => {
		render(WorkspaceSwitch, { context: ctx.context });
		const flag = screen.getByRole('button', { name: 'Workspace: Chinese' });
		expect(flag.getAttribute('aria-haspopup')).toBe('dialog');
		expect(flag.getAttribute('aria-expanded')).toBe('false');
		expect(flag.parentElement?.querySelector('[role="tooltip"]')?.textContent).toBe('Workspace: Chinese');
	});

	it('lists the workspaces as rows, "Current" on the one in use, then Add a language and Manage workspaces', async () => {
		const { flag, sheet } = await open();
		expect(flag.getAttribute('aria-expanded')).toBe('true');
		const list = within(sheet).getByRole('list', { name: 'Workspaces' });
		const rows = within(list).getAllByRole('button');
		expect(rows.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'Chinese Current',
			'Japanese',
			'Novels Chinese'
		]);
		expect(
			within(list)
				.getAllByRole('listitem')
				.map((li) => li.getAttribute('aria-current'))
		).toEqual(['true', null, null]);
		expect(within(sheet).getByRole('link', { name: 'Add a language' }).getAttribute('href')).toBe(
			'/settings?tab=workspaces#new-workspace'
		);
		expect(within(sheet).getByRole('link', { name: 'Manage workspaces' }).getAttribute('href')).toBe(
			'/settings?tab=workspaces'
		);
	});

	it("follows the person's order: the store's list is already in it (#398; workspaces.test.ts)", async () => {
		Object.defineProperty(ctx.session.workspaces, 'list', {
			get: () => [ws(3, 'zh', 'Novels'), ws(2, 'ja'), ws(1, 'zh')]
		});
		const { sheet } = await open();
		const rows = within(within(sheet).getByRole('list')).getAllByRole('button');
		expect(rows.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'Novels Chinese',
			'Japanese',
			'Chinese Current'
		]);
	});

	it('choosing a row switches and closes the sheet', async () => {
		const { sheet } = await open();
		await fireEvent.click(within(sheet).getByRole('button', { name: /Japanese/ }));
		expect(workspacesState(ctx.session.workspaces).current?.id).toBe(2);
		await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
	});
});
