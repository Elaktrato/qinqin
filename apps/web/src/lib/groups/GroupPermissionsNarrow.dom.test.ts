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
		const ai = await screen.findByRole('checkbox', { name: 'AI features with your own key' });
		expect((ai as HTMLInputElement).checked).toBe(false);
		expect((ai as HTMLInputElement).disabled).toBe(true);
		const lang = screen.getByRole('checkbox', { name: 'Change the interface language' }) as HTMLInputElement;
		expect(lang.checked).toBe(true);
		expect(lang.disabled).toBe(false);
	});
	it('turning one off narrows it for the group', async () => {
		const narrowed = answer();
		narrowed.permissions.changeLanguage = { ...narrowed.permissions.changeLanguage, narrowed: true, effective: false };
		vi.mocked(api.narrowGroupPermissions).mockResolvedValue(narrowed);
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		const lang = (await screen.findByRole('checkbox', { name: 'Change the interface language' })) as HTMLInputElement;
		await fireEvent.click(lang);
		await waitFor(() => expect(api.narrowGroupPermissions).toHaveBeenCalledWith(3, { changeLanguage: true }));
		await screen.findByText('Saved.');
		expect(lang.checked).toBe(false);
	});
	it('a refused save says so', async () => {
		vi.mocked(api.narrowGroupPermissions).mockRejectedValue(new Error('offline'));
		render(GroupPermissionsNarrow, { props: { groupId: 3 }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('checkbox', { name: 'Change the theme' }));
		expect((await screen.findByRole('alert')).textContent).toContain('could not be saved');
	});
});
