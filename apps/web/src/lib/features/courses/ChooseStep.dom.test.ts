// The set-up choice of a course's start: what it asks per language and the setting it saves.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import ChooseStep from './ChooseStep.svelte';

let ctx: TestContext;

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('the set-up choice', () => {
	it('asks a Japanese learner about romaji and saves the romaji switch', async () => {
		const onpick = vi.fn();
		render(ChooseStep, {
			props: { choice: 'reading', language: 'ja', workspaceId: 3, onpick },
			context: ctx.context
		});
		expect(screen.getByRole('heading', { name: 'Keep showing romaji?' })).toBeTruthy();
		expect(screen.queryByText(/Pinyin/)).toBeNull();
		await fireEvent.click(screen.getByText('Kana only (か)'));
		await waitFor(() => expect(onpick).toHaveBeenCalledWith('kana'));
		expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(3, { romanisation: { romaji: 'never' } });
	});

	it('asks a Chinese learner about pinyin and bopomofo', async () => {
		const onpick = vi.fn();
		render(ChooseStep, {
			props: { choice: 'reading', language: 'zh', workspaceId: 3, onpick },
			context: ctx.context
		});
		await fireEvent.click(screen.getByText('Bopomofo (ㄇㄚ)'));
		await waitFor(() => expect(onpick).toHaveBeenCalledWith('bopomofo'));
		expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(3, {
			romanisation: { pinyin: 'never', bopomofo: 'always' }
		});
	});
});
