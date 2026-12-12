// The server defaults of the permissions (#319): the switch while a save is out and the "Saved." status (#446). The
// server's answers are promises the test settles.
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';

vi.mock('#lib/api/permissions.ts', () => ({
	adminPermissions: vi.fn(),
	setPermissionDefaults: vi.fn()
}));

import * as api from '#lib/api/permissions.ts';
import type { AdminPermissions } from '#lib/api/permissions.ts';
import PermissionDefaults from './PermissionDefaults.svelte';

let ctx: TestContext = testContext();
const answer = () => structuredClone(fx.adminDefaults.answer) as AdminPermissions;
const with_ = (changes: Partial<AdminPermissions['defaults']>) => {
	const a = answer();
	a.defaults = { ...a.defaults, ...changes };
	return a;
};
function deferred<T>(): { promise: Promise<T>; resolve: (v: T) => void; reject: (e: unknown) => void } {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => ((resolve = res), (reject = rej)));
	return { promise, resolve, reject };
}
const switchOf = (name: RegExp) => screen.getByRole('switch', { name }) as HTMLButtonElement;

beforeEach(() => {
	ctx = testContext();
	vi.mocked(api.adminPermissions).mockResolvedValue(answer());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('PermissionDefaults (the server defaults)', () => {
	it('a switch turned off is saved and says "Saved." in the section\'s own status', async () => {
		vi.mocked(api.setPermissionDefaults).mockResolvedValue(with_({ changeTheme: false }));
		render(PermissionDefaults, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		expect(api.setPermissionDefaults).toHaveBeenCalledWith({ changeTheme: false });
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Saved.'));
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false');
	});
	it('a refused save puts the switch back to what is stored and says so (#446)', async () => {
		const save = deferred<AdminPermissions>();
		vi.mocked(api.setPermissionDefaults).mockReturnValueOnce(save.promise);
		render(PermissionDefaults, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('false');
		save.reject(new Error('offline'));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
		expect(switchOf(/^Change the theme/).getAttribute('aria-checked')).toBe('true');
	});
	it('a second save keeps "Saved." until its own answer (#446)', async () => {
		const second = deferred<AdminPermissions>();
		vi.mocked(api.setPermissionDefaults)
			.mockResolvedValueOnce(with_({ changeTheme: false }))
			.mockReturnValueOnce(second.promise);
		render(PermissionDefaults, { context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Saved.'));
		await fireEvent.click(switchOf(/^Change the interface language/));
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		second.resolve(with_({ changeTheme: false, changeLanguage: false }));
		await waitFor(() => expect(switchOf(/^Change the interface language/).disabled).toBe(false));
		expect(screen.getByRole('status').textContent).toBe('Saved.');
		expect(switchOf(/^Change the interface language/).getAttribute('aria-checked')).toBe('false');
	});
});
