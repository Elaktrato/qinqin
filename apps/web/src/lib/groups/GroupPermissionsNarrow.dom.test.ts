import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';

vi.mock('#lib/api/permissions.ts', () => ({
	groupPermissions: vi.fn(),
	narrowGroupPermissions: vi.fn()
}));

import * as api from '#lib/api/permissions.ts';
import type { GroupPermission, GroupPermissions, PermissionKey } from '#lib/api/permissions.ts';
import GroupPermissionsNarrow from './GroupPermissionsNarrow.svelte';

/** One key of an answer (the fixture has every key). */
function at(a: GroupPermissions, key: PermissionKey): GroupPermission {
	const p = a.permissions[key];
	if (!p) throw new Error(`no ${key} in the fixture`);
	return p;
}

let ctx: TestContext = testContext();
const answer = () => structuredClone(fx.group.answer) as GroupPermissions;
/** A promise the test settles: the order in which the server answers is the test's. */
function deferred<T>(): { promise: Promise<T>; resolve: (v: T) => void; reject: (e: unknown) => void } {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => ((resolve = res), (reject = rej)));
	return { promise, resolve, reject };
}
const tick = () => new Promise((r) => setTimeout(r, 0));
const switchOf = (name: RegExp) => screen.getByRole('switch', { name }) as HTMLButtonElement;

beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.groupPermissions).mockResolvedValue(answer());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('GroupPermissionsNarrow (a group admin)', () => {
	it('shows each permission; what the server admin does not give cannot be turned on', async () => {
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		const ai = await screen.findByRole('switch', { name: /^AI features with your own key/ });
		expect(ai.getAttribute('aria-checked')).toBe('false');
		expect((ai as HTMLButtonElement).disabled).toBe(true);
		const lang = screen.getByRole('switch', { name: /^Change the interface language/ }) as HTMLButtonElement;
		expect(lang.getAttribute('aria-checked')).toBe('true');
		expect(lang.disabled).toBe(false);
	});
	it('turning one off narrows it for the group', async () => {
		const narrowed = answer();
		narrowed.permissions.changeLanguage = {
			...at(narrowed, 'changeLanguage'),
			narrowed: true,
			effective: false
		};
		vi.mocked(api.narrowGroupPermissions).mockResolvedValue(narrowed);
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		const lang = await screen.findByRole('switch', { name: /^Change the interface language/ });
		await fireEvent.click(lang);
		await waitFor(() => expect(api.narrowGroupPermissions).toHaveBeenCalledWith(3, { changeLanguage: true }));
		await screen.findByText('Saved.');
		expect(lang.getAttribute('aria-checked')).toBe('false');
	});

	it('a load that answers after a save never puts back the old state or clears "Saved." (#369)', async () => {
		const narrowed = answer();
		narrowed.permissions.changeLanguage = {
			...at(narrowed, 'changeLanguage'),
			narrowed: true,
			effective: false
		};
		vi.mocked(api.narrowGroupPermissions).mockResolvedValue(narrowed);
		const { component, rerender } = render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		void component;
		const lang = await screen.findByRole('switch', { name: /^Change the interface language/ });
		// A second load is in flight (the group id read again) and answers only after the save: the old state.
		let late: (v: ReturnType<typeof answer>) => void = () => {};
		vi.mocked(api.groupPermissions).mockReturnValueOnce(new Promise((resolve) => (late = resolve)));
		await rerender({ groupId: 4 });
		await rerender({ groupId: 3 });
		await fireEvent.click(lang);
		await screen.findByText('Saved.');
		late(answer());
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.getByText('Saved.')).toBeTruthy();
		expect(
			screen.getByRole('switch', { name: /^Change the interface language/ }).getAttribute('aria-checked')
		).toBe('false');
	});
	it('a refused save says so', async () => {
		vi.mocked(api.narrowGroupPermissions).mockRejectedValue(new Error('offline'));
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
	});
	it('the status region is in the document, empty and not hidden, before any save (#446)', async () => {
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await screen.findByRole('switch', { name: /^Change the theme/ });
		const status = screen.getByRole('status');
		expect(status.textContent).toBe('');
		expect(getComputedStyle(status).display).not.toBe('none');
	});
	it('"Saved." appears only with the answer; a refused save puts the switch back to what is stored (#446)', async () => {
		const save = deferred<GroupPermissions>();
		vi.mocked(api.narrowGroupPermissions).mockReturnValueOnce(save.promise);
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		// While the save is out: the switch shows the change, nothing says saved, the switches wait.
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false');
		expect(switchOf(/^Change the theme/).disabled).toBe(true);
		expect(screen.getByRole('status').textContent).toBe('');
		save.reject(new Error('offline'));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByRole('status').textContent).toBe('');
	});
	it('a second save keeps "Saved." until its own answer, which says it again (#446)', async () => {
		const first = answer();
		first.permissions.changeTheme = { ...at(first, 'changeTheme'), narrowed: true, effective: false };
		const second = deferred<GroupPermissions>();
		vi.mocked(api.narrowGroupPermissions).mockResolvedValueOnce(first).mockReturnValueOnce(second.promise);
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Saved.'));
		await fireEvent.click(switchOf(/^Change the interface language/));
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		const both = structuredClone(first);
		both.permissions.changeLanguage = { ...at(both, 'changeLanguage'), narrowed: true, effective: false };
		second.resolve(both);
		await waitFor(() => expect(switchOf(/^Change the interface language/).disabled).toBe(false));
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false');
		expect(switchOf(/^Change the interface language/).getAttribute('aria-checked')).toBe('false');
	});
	it('a load for the group shown before that answers late is dropped (#446)', async () => {
		const old = deferred<GroupPermissions>();
		vi.mocked(api.groupPermissions).mockReturnValueOnce(old.promise);
		const other = answer();
		other.permissions.changeTheme = { ...at(other, 'changeTheme'), narrowed: true, effective: false };
		vi.mocked(api.groupPermissions).mockResolvedValueOnce(other);
		const { rerender } = render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await rerender({ groupId: 4 });
		await waitFor(() => expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false'));
		old.resolve(answer());
		await tick();
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false');
	});
	it('a save for the group shown before that answers after a group change is dropped, without "Saved." (#446)', async () => {
		const save = deferred<GroupPermissions>();
		vi.mocked(api.narrowGroupPermissions).mockReturnValueOnce(save.promise);
		const { rerender } = render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		await rerender({ groupId: 4 });
		await waitFor(() => expect(api.groupPermissions).toHaveBeenLastCalledWith(4));
		await tick();
		const saved = answer();
		saved.permissions.changeTheme = { ...at(saved, 'changeTheme'), narrowed: true, effective: false };
		save.resolve(saved);
		await tick();
		expect(screen.getByRole('status').textContent).toBe('');
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('true');
		expect(switchOf(/^Change the theme/).disabled).toBe(false);
	});
});
