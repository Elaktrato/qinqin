import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/group-permissions/api.json';

vi.mock('#lib/api/permissions.ts', () => ({
	groupPermissions: vi.fn(),
	narrowGroupPermissions: vi.fn()
}));

import * as api from '#lib/api/permissions.ts';
import type { GroupPermissions } from '#lib/api/permissions.ts';
import GroupPermissionsNarrow from './GroupPermissionsNarrow.svelte';

let ctx: TestContext = testContext();
const answer = () => structuredClone(fx.group.answer) as GroupPermissions;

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
		narrowed.permissions.changeLanguage = { ...narrowed.permissions.changeLanguage, narrowed: true, effective: false };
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
		narrowed.permissions.changeLanguage = { ...narrowed.permissions.changeLanguage, narrowed: true, effective: false };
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
		expect(screen.getByRole('switch', { name: /^Change the interface language/ }).getAttribute('aria-checked')).toBe('false');
	});
	it('a refused save says so', async () => {
		vi.mocked(api.narrowGroupPermissions).mockRejectedValue(new Error('offline'));
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('switch', { name: /^Change the theme/ }));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
	});
});
