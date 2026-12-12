import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

import DictationSettings from './DictationSettings.svelte';

let ctx: TestContext = testContext();

function open(settings: Record<string, unknown> = {}, language = 'zh') {
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(DictationSettings, { context: ctx.context });
}

const slow = () => screen.getByRole('checkbox', { name: 'Play slowly (0.75×)' }) as HTMLInputElement;
const replays = () => screen.getByRole('combobox', { name: 'Free replays' }) as HTMLSelectElement;

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('Settings > Study > Dictation (#229)', () => {
	it('slow is off and 3 replays are free by default, in every language', () => {
		open({}, 'ja');
		expect(screen.getByRole('heading', { name: 'Dictation' })).toBeTruthy();
		expect(slow().checked).toBe(false);
		expect(replays().value).toBe('3');
		expect(replays().options).toHaveLength(11);
	});

	it('shows the stored choice', () => {
		open({ dictation: { slow: true, freeReplays: 0 } });
		expect(slow().checked).toBe(true);
		expect(replays().value).toBe('0');
	});

	it('saves one member at a time by merge patch', async () => {
		open();
		await fireEvent.click(slow());
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { dictation: { slow: true } })
		);
		await fireEvent.change(replays(), { target: { value: '5' } });
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { dictation: { freeReplays: 5 } })
		);
	});

	it('a failed save says so', async () => {
		vi.mocked(ctx.session.workspaces.setSettings).mockRejectedValue(new Error('offline'));
		open();
		await fireEvent.click(slow());
		expect(await screen.findByRole('alert')).toBeTruthy();
	});
});
