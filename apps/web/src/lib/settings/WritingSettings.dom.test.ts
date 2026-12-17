import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

import WritingSettings from './WritingSettings.svelte';

let ctx: TestContext = testContext();

function open(settings: Record<string, unknown> = {}, language = 'zh') {
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(WritingSettings, { context: ctx.context });
}

const draw = () => screen.getByRole('radio', { name: /Draw the characters/ });
const type = () => screen.getByRole('radio', { name: /Type the word/ });

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('Settings > Study > Writing cards (cards/writing-typed.json)', () => {
	it('drawing is the default', () => {
		open();
		expect(screen.getByRole('heading', { name: 'Writing cards' })).toBeTruthy();
		expect(draw().getAttribute('aria-checked')).toBe('true');
		expect(type().getAttribute('aria-checked')).toBe('false');
	});

	it('shows the stored choice', () => {
		open({ writing: { answer: 'type' } });
		expect(type().getAttribute('aria-checked')).toBe('true');
	});

	it('saves the choice by merge patch', async () => {
		open();
		await fireEvent.click(type());
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { writing: { answer: 'type' } })
		);
	});

	it('is not offered for a language without writing cards', () => {
		open({}, 'es');
		expect(screen.queryByRole('heading', { name: 'Writing cards' })).toBeNull();
		cleanup();
		open({}, 'ja');
		expect(screen.getByRole('heading', { name: 'Writing cards' })).toBeTruthy();
	});

	it('a failed save says so', async () => {
		vi.mocked(ctx.session.workspaces.setSettings).mockRejectedValue(new Error('offline'));
		open();
		await fireEvent.click(type());
		expect(await screen.findByRole('alert')).toBeTruthy();
	});
});
