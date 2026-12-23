import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

import IpaCardsSettings from './IpaCardsSettings.svelte';

let ctx: TestContext = testContext();

function open(language: string, settings: Record<string, unknown> = {}) {
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(IpaCardsSettings, { context: ctx.context });
}

const radio = (name: string) =>
	screen.getByRole('group', { name: 'Show IPA on cards' }).querySelector<HTMLInputElement>(`input[value="${name}"]`)!;

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('Settings > Reading aids > IPA on cards (#745)', () => {
	it('Portuguese: with the answer by default', () => {
		open('pt');
		expect(screen.getByRole('heading', { name: 'IPA on cards' })).toBeTruthy();
		expect(radio('back').checked).toBe(true);
		expect(radio('never').checked).toBe(false);
	});

	it('reads a stored never', () => {
		open('pt', { ipaCards: 'never' });
		expect(radio('never').checked).toBe(true);
	});

	it('a language without the setting shows nothing (German keeps its IPA as a plain reading)', () => {
		const { container } = open('de');
		expect(container.textContent?.trim()).toBe('');
	});

	it('saves the mode by merge patch', async () => {
		open('pt');
		await fireEvent.click(radio('never'));
		await waitFor(() => expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { ipaCards: 'never' }));
	});
});
