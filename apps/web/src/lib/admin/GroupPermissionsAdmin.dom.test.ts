// A group's permissions as the server administrator sets them (#319): the order of the server's answers, the select
// while a save is out and the "Saved." status (#369, #446). The server's answers are promises the test settles.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';

vi.mock('#lib/api/permissions.ts', () => ({
	adminGroupPermissions: vi.fn(),
	setAdminGroupPermissions: vi.fn()
}));

import * as api from '#lib/api/permissions.ts';
import type { GroupPermission, GroupPermissions, PermissionKey } from '#lib/api/permissions.ts';
import GroupPermissionsAdmin from './GroupPermissionsAdmin.svelte';

/** One key of an answer (the fixture has every key). */
function at(a: GroupPermissions, key: PermissionKey): GroupPermission {
	const p = a.permissions[key];
	if (!p) throw new Error(`no ${key} in the fixture`);
	return p;
}

let ctx: TestContext = testContext();
const answer = () => structuredClone(fx.group.answer) as GroupPermissions;
const denied = () => {
	const a = answer();
	a.permissions.changeTheme = { ...at(a, 'changeTheme'), value: 'deny', given: false, effective: false };
	return a;
};
function deferred<T>(): { promise: Promise<T>; resolve: (v: T) => void; reject: (e: unknown) => void } {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => ((resolve = res), (reject = rej)));
	return { promise, resolve, reject };
}
const tick = () => new Promise((r) => setTimeout(r, 0));
const theme = () => screen.getByLabelText(/^Change the theme/) as HTMLSelectElement;
const pick = (select: HTMLSelectElement, value: string) => fireEvent.change(select, { target: { value } });

beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.adminGroupPermissions).mockResolvedValue(answer());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('GroupPermissionsAdmin (the server administrator)', () => {
	it('a value picked is saved and says "Saved." in the section\'s own status', async () => {
		vi.mocked(api.setAdminGroupPermissions).mockResolvedValue(denied());
		render(GroupPermissionsAdmin, { props: { groupId: 3 }, context: ctx.context });
		await screen.findByLabelText(/^Change the theme/);
		const status = screen.getByRole('status');
		expect(status.textContent).toBe('');
		await pick(theme(), 'deny');
		expect(api.setAdminGroupPermissions).toHaveBeenCalledTimes(1);
		expect(api.setAdminGroupPermissions).toHaveBeenCalledWith(3, { values: { changeTheme: 'deny' } });
		await waitFor(() => expect(status.textContent).toBe('Saved.'));
		expect(theme().value).toBe('deny');
	});
	it('a refused save puts the select back to what is stored and says so (#446)', async () => {
		const save = deferred<GroupPermissions>();
		vi.mocked(api.setAdminGroupPermissions).mockReturnValueOnce(save.promise);
		render(GroupPermissionsAdmin, { props: { groupId: 3 }, context: ctx.context });
		await screen.findByLabelText(/^Change the theme/);
		await pick(theme(), 'deny');
		expect(theme().value).toBe('deny');
		expect(theme().disabled).toBe(true);
		save.reject(new Error('offline'));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
		expect(theme().value).toBe('inherit');
		expect(screen.getByRole('status').textContent).toBe('');
	});
	it('a load that answers after a save never puts back the old value or clears "Saved." (#369, #446)', async () => {
		const late = deferred<GroupPermissions>();
		vi.mocked(api.adminGroupPermissions).mockResolvedValueOnce(answer()).mockReturnValueOnce(late.promise);
		vi.mocked(api.setAdminGroupPermissions).mockResolvedValue(denied());
		const { rerender } = render(GroupPermissionsAdmin, { props: { groupId: 3 }, context: ctx.context });
		await screen.findByLabelText(/^Change the theme/);
		await rerender({ groupId: 4 });
		await waitFor(() => expect(api.adminGroupPermissions).toHaveBeenLastCalledWith(4));
		// The load of group 4 is still out; the old rows stay until it answers. A save on them goes to group 4.
		await pick(theme(), 'deny');
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Saved.'));
		late.resolve(answer());
		await tick();
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		expect(theme().value).toBe('deny');
	});
	it('a second save keeps "Saved." until its own answer (#446)', async () => {
		const second = deferred<GroupPermissions>();
		vi.mocked(api.setAdminGroupPermissions).mockResolvedValueOnce(denied()).mockReturnValueOnce(second.promise);
		render(GroupPermissionsAdmin, { props: { groupId: 3 }, context: ctx.context });
		await screen.findByLabelText(/^Change the theme/);
		await pick(theme(), 'deny');
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Saved.'));
		await pick(theme(), 'allow');
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		const allowed = answer();
		allowed.permissions.changeTheme = { ...at(allowed, 'changeTheme'), value: 'allow' };
		second.resolve(allowed);
		await waitFor(() => expect(theme().disabled).toBe(false));
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		expect(theme().value).toBe('allow');
	});
});
