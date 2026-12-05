import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));
vi.mock('#lib/widgets/layout.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/widgets/layout.ts')>()),
	loadLayout: vi.fn(),
	saveLayout: vi.fn(() => Promise.resolve())
}));
vi.mock('#lib/widgets/options.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/widgets/options.ts')>()),
	loadWidgetOptions: vi.fn(),
	saveHeatmapLayout: vi.fn()
}));

import { loadLayout } from '#lib/widgets/layout.ts';
import { loadWidgetOptions, saveHeatmapLayout } from '#lib/widgets/options.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import HomeLayoutEditor from './HomeLayoutEditor.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

beforeEach(() => {
	// Stats on: its heatmap is the widget with the layout fieldset (#295).
	ctx.session.features.set({ list: [{ id: 'stats', enabled: true }], status: 'ready' });
	vi.mocked(loadLayout).mockResolvedValue(null);
	vi.mocked(loadWidgetOptions).mockResolvedValue({ row: null, heatmapLayout: 'garden' });
	vi.mocked(saveHeatmapLayout).mockResolvedValue(undefined);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	ctx.session.features.set({ list: [], status: 'idle' });
});

const fieldset = () => screen.findByRole('radiogroup', { name: 'Heatmap layout' });

describe('Settings -> Home: the heatmap layout', () => {
	it('shows a Heatmap layout fieldset with three radios on the activity-heatmap row, garden checked by default', async () => {
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		expect(within(group).getAllByRole('radio')).toHaveLength(3);
		expect(within(group).getByRole('radio', { name: /^Garden grid/ }).getAttribute('aria-checked')).toBe('true');
		expect(within(group).getByRole('radio', { name: /^Month calendar/ })).toBeTruthy();
		// Each option's one-line description is part of it.
		expect(within(group).getByRole('radio', { name: /^This week/ }).textContent).toMatch(/seven/i);
	});

	it('checks the stored layout', async () => {
		vi.mocked(loadWidgetOptions).mockResolvedValue({ row: null, heatmapLayout: 'week' });
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		await waitFor(() => expect(within(group).getByRole('radio', { name: /^This week/ }).getAttribute('aria-checked')).toBe('true'));
	});

	it('choosing Month saves through saveHeatmapLayout and announces it', async () => {
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		await fireEvent.click(within(group).getByRole('radio', { name: /^Month calendar/ }));
		await waitFor(() => expect(saveHeatmapLayout).toHaveBeenCalledWith('month'));
		await waitFor(() => expect(document.querySelector('[aria-live="polite"]')?.textContent).toBe('Heatmap layout: Month calendar.'));
	});

	it('a failed save shows the error and keeps the previous choice checked', async () => {
		vi.mocked(saveHeatmapLayout).mockRejectedValue(new Error('offline'));
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		await fireEvent.click(within(group).getByRole('radio', { name: /^This week/ }));
		await waitFor(() => expect(within(group).getByRole('radio', { name: /^Garden grid/ }).getAttribute('aria-checked')).toBe('true'));
		expect(within(group).getByText(/Could\ not\ save\ the\ heatmap\ layout\ \(The\ server\ did\ not\ answer\.\)\./)).toBeTruthy();
		expect(document.querySelector('[aria-live="polite"]')?.textContent).toMatch(/Could not save the heatmap layout/);
	});

	it('saves one at a time, newest wins; a failed earlier save never resets the radio (#100 review)', async () => {
		let failMonth: (err: Error) => void = () => {};
		vi.mocked(saveHeatmapLayout)
			.mockImplementationOnce(() => new Promise((_, reject) => (failMonth = reject)))
			.mockResolvedValue(undefined);
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		await fireEvent.click(within(group).getByRole('radio', { name: /^Month calendar/ }));
		await fireEvent.click(within(group).getByRole('radio', { name: /^This week/ }));
		await fireEvent.click(within(group).getByRole('radio', { name: /^Garden grid/ }));
		await fireEvent.click(within(group).getByRole('radio', { name: /^This week/ }));
		// Only the first is in flight; the rest wait and collapse into the newest.
		expect(saveHeatmapLayout).toHaveBeenCalledTimes(1);
		failMonth(new Error('offline'));
		await waitFor(() => expect(saveHeatmapLayout).toHaveBeenCalledTimes(2));
		expect(vi.mocked(saveHeatmapLayout).mock.calls[1]).toEqual(['week']);
		await waitFor(() => expect(document.querySelector('[aria-live="polite"]')?.textContent).toBe('Heatmap layout: This week.'));
		expect(within(group).getByRole('radio', { name: /^This week/ }).getAttribute('aria-checked')).toBe('true');
		expect(within(group).queryByText(/Could not save the heatmap layout/)).toBeNull();
	});

	it('when the newest save fails the radio goes back to the last saved layout', async () => {
		vi.mocked(saveHeatmapLayout).mockResolvedValueOnce(undefined).mockRejectedValueOnce(new Error('offline'));
		render(HomeLayoutEditor, { context: ctx.context });
		const group = await fieldset();
		await fireEvent.click(within(group).getByRole('radio', { name: /^Month calendar/ }));
		await waitFor(() => expect(document.querySelector('[aria-live="polite"]')?.textContent).toBe('Heatmap layout: Month calendar.'));
		await fireEvent.click(within(group).getByRole('radio', { name: /^This week/ }));
		await waitFor(() => expect(within(group).getByRole('radio', { name: /^Month calendar/ }).getAttribute('aria-checked')).toBe('true'));
		expect(within(group).getByText(/Could\ not\ save\ the\ heatmap\ layout\ \(The\ server\ did\ not\ answer\.\)\./)).toBeTruthy();
	});

	it('is hairline rows with base Buttons and no primary action (it saves on change, #106)', async () => {
		render(HomeLayoutEditor, { context: ctx.context });
		await fieldset();
		expect(screen.getAllByRole('switch').length).toBeGreaterThan(0);
		// A change saves itself: the view has no primary action.
		expect(primaryActions(document.body)).toHaveLength(0);
		// The library's SortList moves the rows (Move up / Move down named after the widget).
		expect(screen.getAllByRole('button', { name: /^Move .* up$/ }).length).toBeGreaterThan(0);
	});

	it('the fieldset is shown only while the widget is on the home page', async () => {
		vi.mocked(loadLayout).mockResolvedValue(['daily-goal']);
		render(HomeLayoutEditor, { context: ctx.context });
		await screen.findByRole('heading', { name: 'On the home page' });
		expect(screen.queryByRole('radiogroup', { name: 'Heatmap layout' })).toBeNull();
	});
});

describe('Settings -> Home with a feature switched off', () => {
	it("lists the flashcards widgets while Flashcards is on and leaves them out when it is off", async () => {
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }, { id: 'stats', enabled: true }], status: 'ready' });
		const { unmount } = render(HomeLayoutEditor, { context: ctx.context });
		await fieldset();
		expect(screen.getAllByRole('switch', { name: /^Flashcards/ })).toHaveLength(1);
		unmount();
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: false }, { id: 'stats', enabled: true }], status: 'ready' });
		render(HomeLayoutEditor, { context: ctx.context });
		await fieldset();
		// No row; the parked note says it stays in the layout for when the feature is back.
		expect(screen.queryAllByRole('switch', { name: /^Flashcards/ })).toHaveLength(0);
		expect(screen.queryByRole('switch', { name: /^Words/ })).toBeNull();
	});
});

describe('Settings -> Home with Stats switched off (#295)', () => {
	it('leaves out the Stats widgets and word states; the parked ones name Stats', async () => {
		vi.mocked(loadLayout).mockResolvedValue(['activity-heatmap', 'word-states', 'flashcards-summary', 'daily-goal']);
		ctx.session.features.set({ list: [{ id: 'flashcards', enabled: true }, { id: 'stats', enabled: false }], status: 'ready' });
		render(HomeLayoutEditor, { context: ctx.context });
		await screen.findByRole('heading', { name: 'On the home page' });
		const rows = [...document.querySelectorAll('[data-widget]')].map((el) => el.querySelector('[role="switch"] .label')?.textContent ?? '');
		expect(rows).toEqual(expect.arrayContaining(['Flashcards', 'Daily goals']));
		for (const title of ['Activity', 'Words', 'Summary', 'Reviews per day', 'Characters']) expect(rows).not.toContain(title);
		expect(screen.queryByRole('radiogroup', { name: 'Heatmap layout' })).toBeNull();
		const parked = document.querySelector('.parked')?.textContent ?? '';
		expect(parked).toContain('Activity (Stats)');
		expect(parked).toContain('Words (Stats)');
	});
});
