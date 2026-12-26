// Settings → Features, Practice drills: each drill of the workspace's language as a switch over `practiceDrills`.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { setAi, testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';
import DrillSettings from './DrillSettings.svelte';

let ctx: TestContext;
let setSettings: ReturnType<typeof vi.fn>;
const TRANSLATION = 'Translation';
const zh = (settings: Record<string, unknown>) => ({ id: 12, language: 'zh', name: '', settings }) as Workspace;

beforeEach(() => {
	ctx = testContext();
	updateWorkspaces(ctx.session.workspaces, () => ({
		list: [zh({ practiceDrills: { 'tone-pairs': false } })],
		current: zh({ practiceDrills: { 'tone-pairs': false } })
	}));
	setSettings = vi.fn(async () => zh({}));
	ctx.session.workspaces.setSettings = setSettings as never;
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('Settings → Features, Practice drills', () => {
	it('lists the drills of the language, a hidden one off, and shows it again by merge patch', async () => {
		render(DrillSettings, { context: ctx.context });
		expect(screen.getByRole('heading', { name: 'Practice drills' })).toBeTruthy();
		const tones = screen.getByRole('switch', { name: 'Tone pairs' });
		expect(tones.getAttribute('aria-checked')).toBe('false');
		expect(screen.getByRole('switch', { name: 'Measure words' }).getAttribute('aria-checked')).toBe('true');
		// A Japanese drill is not listed for Chinese.
		expect(screen.queryByRole('switch', { name: 'Counters' })).toBeNull();
		await fireEvent.click(tones);
		await waitFor(() => expect(setSettings).toHaveBeenCalledWith(12, { practiceDrills: { 'tone-pairs': null } }));
	});

	it('a switch whose save fails is drawn as stored again', async () => {
		setSettings.mockRejectedValueOnce(new Error('offline'));
		render(DrillSettings, { context: ctx.context });
		const measure = screen.getByRole('switch', { name: 'Measure words' });
		await fireEvent.click(measure);
		await screen.findByRole('alert');
		expect(screen.getByRole('switch', { name: 'Measure words' }).getAttribute('aria-checked')).toBe('true');
	});

	it("leaves out the AI drills while the learner's AI switch is off", () => {
		setAi(ctx.session);
		render(DrillSettings, { context: ctx.context });
		expect(screen.getByRole('switch', { name: TRANSLATION })).toBeTruthy();
		cleanup();
		ctx.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		render(DrillSettings, { context: ctx.context });
		expect(screen.queryByRole('switch', { name: TRANSLATION })).toBeNull();
		expect(screen.getByRole('switch', { name: 'Measure words' })).toBeTruthy();
	});

	it('leaves out the AI drills without an AI key', () => {
		setAi(ctx.session, false);
		render(DrillSettings, { context: ctx.context });
		expect(screen.queryByRole('switch', { name: TRANSLATION })).toBeNull();
		expect(screen.getByRole('switch', { name: 'Measure words' })).toBeTruthy();
	});

	it('shows the AI drills as soon as a key arrives, without a new render', async () => {
		setAi(ctx.session, false);
		render(DrillSettings, { context: ctx.context });
		expect(screen.queryByRole('switch', { name: TRANSLATION })).toBeNull();
		setAi(ctx.session, true);
		expect(await screen.findByRole('switch', { name: TRANSLATION })).toBeTruthy();
		setAi(ctx.session, false);
		await waitFor(() => expect(screen.queryByRole('switch', { name: TRANSLATION })).toBeNull());
	});

	it('shows nothing for a language without drills', () => {
		const fr = { id: 14, language: 'nl', name: '', settings: {} } as Workspace;
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [fr], current: fr }));
		render(DrillSettings, { context: ctx.context });
		expect(screen.queryByRole('heading', { name: 'Practice drills' })).toBeNull();
	});
});
