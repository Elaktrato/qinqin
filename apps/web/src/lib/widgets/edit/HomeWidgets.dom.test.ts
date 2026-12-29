// Home's edit mode (#493): Edit home page at the end of Home switches it in place; Remove (with Undo), Move up / Move
// down and Add are real buttons; focus stays sensible and every change is announced; every change saves at once (the
// same `home-layout` row); a wide screen has a side panel (hidden widgets, the bottom bar), a phone a sheet and a
// Bottom bar section; a pointer drag reorders and drops a hidden widget at a place.
import { browserTimers } from '#lib/context/deps.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { tick } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { WidgetDef } from '../types';

vi.mock('#lib/widgets/registry.ts', () => ({ allWidgets: vi.fn(() => []) }));
vi.mock('#lib/frame/navLayout.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/frame/navLayout.ts')>()),
	loadNavLayout: vi.fn(async () => ({ phone: 'bar', bar: ['study', 'reader'] })),
	saveNavLayout: vi.fn(async () => ({ phone: 'bar', bar: ['study', 'reader'] }))
}));

vi.mock('#lib/widgets/options.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/widgets/options.ts')>()),
	saveHeatmapLayout: vi.fn(async () => {}),
	loadWidgetOptions: vi.fn(async () => Promise.reject(new Error('offline')))
}));

import { allWidgets } from '#lib/widgets/registry.ts';
import { saveHeatmapLayout } from '#lib/widgets/options.ts';
import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
import StubWidget from './testing/StubWidget.svelte';
import HomeWidgets from './HomeWidgets.svelte';
import { HomeLayout } from './homeLayout.svelte.ts';

const widget = (id: string, title: string): WidgetDef => ({
	id,
	title,
	description: `${title} in one line.`,
	owner: 'core',
	size: 'normal',
	surfaces: ['stats', 'home'],
	component: StubWidget
});
const WIDGETS = [widget('a', 'Alpha'), widget('b', 'Beta'), widget('c', 'Gamma'), widget('d', 'Delta')];

let ctx: TestContext = testContext();
let save: ReturnType<typeof vi.fn<(ids: readonly string[]) => Promise<void>>>;

function phoneScreen(phone: boolean): void {
	vi.stubGlobal('matchMedia', (q: string) => ({
		matches: q === PHONE_MEDIA_QUERY ? phone : false,
		addEventListener: () => {},
		removeEventListener: () => {}
	}));
}

beforeEach(() => {
	ctx = testContext();
	ctx.session.features.set({ list: [], status: 'ready' });
	vi.mocked(allWidgets).mockImplementation(() => WIDGETS);
	save = vi.fn(async () => {});
	phoneScreen(false);
});
/** The long press runs on the session's timers: here the environment's, which vi's fake timers drive. */
function fakeTimersContext(): void {
	ctx = testContext({ deps: { timers: browserTimers } });
	ctx.session.features.set({ list: [], status: 'ready' });
}

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.clearAllMocks();
	ctx.session.features.set({ list: [], status: 'idle' });
});

// The fresh read edit mode makes as it opens: by default the server has what Home showed.
let load: ReturnType<typeof vi.fn<() => Promise<string[] | null>>>;
let current: HomeLayout;

function mount(
	stored: string[] | null = ['a', 'b', 'c'],
	open: { part: 'widgets' | 'bar' } | null = null,
	server: string[] | null = stored
) {
	load = vi.fn(async () => (server === null ? null : [...server]));
	const layout = new HomeLayout(ctx.session, stored, save, load);
	current = layout;
	const view = render(HomeWidgets, { props: { layout, open }, context: ctx.context });
	return { layout, ...view };
}

// Opens edit mode and waits for its fresh read (microtasks only, so fake timers do not stall it).
async function edit(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Edit home page' }));
	for (let i = 0; i < 10 && !current.canEdit; i++) await tick();
	await tick();
}

function deferred<T>() {
	let resolve!: (value: T) => void;
	let reject!: (err: Error) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

const names = () =>
	within(screen.getByRole('list', { name: 'Widgets on the home page' }))
		.getAllByRole('listitem')
		.map((li) => li.getAttribute('aria-label'));
const status = () => document.querySelector('p.visually-hidden[role="status"]')?.textContent;

describe('Home out of edit mode', () => {
	it('shows the widgets in layout order and Edit home page at the end; no edit controls', () => {
		mount();
		expect([...document.querySelectorAll('[data-widget]')].map((el) => el.getAttribute('data-widget'))).toEqual([
			'a',
			'b',
			'c'
		]);
		expect(screen.getByRole('button', { name: 'Edit home page' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Remove Alpha' })).toBeNull();
		expect(screen.queryByRole('list', { name: 'Widgets on the home page' })).toBeNull();
	});

	it('with no widgets, the empty line offers the edit mode as a button', async () => {
		mount([]);
		expect(screen.getByText(/Your home page has no widgets/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Edit the home page' }));
		await waitFor(() => expect(screen.getByRole('heading', { level: 2, name: 'Edit home page' })).toBeTruthy());
		expect(screen.getByText('No widgets on the home page yet.')).toBeTruthy();
	});
});

describe('Edit mode (wide screen)', () => {
	it('opens in place: the heading takes focus; each widget has Move up, Move down and Remove; Done leaves', async () => {
		mount();
		await edit();
		const heading = screen.getByRole('heading', { level: 2, name: 'Edit home page' });
		await waitFor(() => expect(document.activeElement).toBe(heading));
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma']);
		expect((screen.getByRole('button', { name: 'Move Alpha up' }) as HTMLButtonElement).disabled).toBe(true);
		expect((screen.getByRole('button', { name: 'Move Gamma down' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByRole('button', { name: 'Remove Beta' })).toBeTruthy();
		// The live widget is shown under its bar, but cannot be used.
		const content = document.querySelector('[data-widget="a"] .content') as HTMLElement & { inert?: boolean };
		expect(content.inert === true || content.hasAttribute('inert')).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit home page' }))
		);
		expect(screen.queryByRole('button', { name: 'Remove Beta' })).toBeNull();
	});

	it('Move down saves at once, announces the new place and keeps focus on the button (the other one at an end)', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Move Alpha down' }));
		expect(save).toHaveBeenLastCalledWith(['b', 'a', 'c']);
		expect(names()).toEqual(['Beta', 'Alpha', 'Gamma']);
		expect(status()).toBe('Alpha is now 2 of 3.');
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Move Alpha down' }))
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Move Alpha down' }));
		expect(names()).toEqual(['Beta', 'Gamma', 'Alpha']);
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Move Alpha up' })));
		await waitFor(() => expect(screen.getByText('Saved')).toBeTruthy());
	});

	it('Remove saves, offers Undo and moves focus to the next widget’s Remove; Undo brings it back at its place', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Beta' }));
		expect(save).toHaveBeenLastCalledWith(['a', 'c']);
		expect(names()).toEqual(['Alpha', 'Gamma']);
		expect(screen.getByText('Beta removed from the home page.')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Remove Gamma' })));
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		expect(save).toHaveBeenLastCalledWith(['a', 'b', 'c']);
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma']);
		expect(status()).toBe('Beta is back on the home page.');
		await waitFor(() => expect(document.activeElement?.textContent).toBe('Beta'));
	});

	it('the side panel lists the hidden widgets with a short description; Add puts one at the end and focuses it', async () => {
		mount();
		await edit();
		const panel = screen.getByRole('complementary', { name: 'Edit home page' });
		expect(within(panel).getByRole('tab', { name: 'Widgets' }).getAttribute('aria-selected')).toBe('true');
		expect(within(panel).getByText('Delta in one line.')).toBeTruthy();
		await fireEvent.click(within(panel).getByRole('button', { name: 'Add Delta' }));
		expect(save).toHaveBeenLastCalledWith(['a', 'b', 'c', 'd']);
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma', 'Delta']);
		expect(status()).toBe('Delta added to the home page at position 4 of 4.');
		await waitFor(() => expect(document.activeElement?.textContent).toBe('Delta'));
		expect(within(panel).getByText('Every widget is on the home page.')).toBeTruthy();
	});

	it('the panel’s Bottom bar tab holds the bottom bar’s places', async () => {
		mount();
		await edit();
		const panel = screen.getByRole('complementary', { name: 'Edit home page' });
		await fireEvent.click(within(panel).getByRole('tab', { name: 'Bottom bar' }));
		await waitFor(() =>
			expect(within(panel).getByRole('heading', { level: 3, name: 'Phone navigation' })).toBeTruthy()
		);
		expect(within(panel).getByRole('heading', { level: 4, name: 'Bottom bar' })).toBeTruthy();
	});

	it('a failed save says so; Retry sends it again, Discard goes back to what was saved', async () => {
		save.mockRejectedValueOnce(new Error('offline'));
		const { layout } = mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(/Could not save your home layout/);
		await fireEvent.click(within(alert).getByRole('button', { name: 'Discard change' }));
		expect(layout.stored).toEqual(['a', 'b', 'c']);
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma']);
	});

	it('Reset to default asks first, then saves the default layout', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Reset to default' }));
		const sheet = await screen.findByRole('dialog');
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Reset' }));
		expect(save).toHaveBeenCalled();
		expect(save.mock.lastCall?.[0]).toEqual(['course-continue', 'study-plan', 'weekly-summary']);
		expect(status()).toBe('Home page reset to the default layout.');
	});

	it('the activity heatmap’s card offers its layout; a choice saves and is announced', async () => {
		vi.mocked(allWidgets).mockImplementation(() => [widget('activity-heatmap', 'Activity'), ...WIDGETS]);
		mount(['activity-heatmap', 'a']);
		await edit();
		const group = within(document.querySelector<HTMLElement>('[data-widget="activity-heatmap"]')!).getByRole(
			'radiogroup',
			{ name: /Heatmap layout/ }
		);
		expect(document.querySelector('[data-widget="a"] [role="radiogroup"]')).toBeNull();
		await fireEvent.click(within(group).getByRole('radio', { name: 'Month calendar' }));
		await waitFor(() => expect(saveHeatmapLayout).toHaveBeenCalledWith('month'));
		await waitFor(() => expect(status()).toBe('Heatmap layout: Month calendar.'));
	});

	it('?edit=bar opens the edit mode at the panel’s Bottom bar tab', async () => {
		mount(['a', 'b', 'c'], { part: 'bar' });
		const panel = await screen.findByRole('complementary', { name: 'Edit home page' });
		await waitFor(() =>
			expect(within(panel).getByRole('tab', { name: 'Bottom bar' }).getAttribute('aria-selected')).toBe('true')
		);
	});
});

describe('Edit mode: never on an old copy, never an unsaved layout without a word (#493 review)', () => {
	it('opening reads the row again; changes wait for it and then build on the fresh layout', async () => {
		const read = deferred<string[] | null>();
		mount(['a', 'b', 'c']);
		load.mockReturnValueOnce(read.promise);
		await fireEvent.click(screen.getByRole('button', { name: 'Edit home page' }));
		await tick();
		expect(screen.getByText('Loading your latest home layout…')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		expect(save).not.toHaveBeenCalled();
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma']);
		// Another device changed the layout meanwhile.
		read.resolve(['c', 'b']);
		await waitFor(() => expect(names()).toEqual(['Gamma', 'Beta']));
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Beta' }));
		expect(save).toHaveBeenLastCalledWith(['c']);
	});

	it('a failed read says so and blocks changes until Retry lands', async () => {
		mount(['a', 'b', 'c']);
		load.mockRejectedValueOnce(new Error('offline'));
		await fireEvent.click(screen.getByRole('button', { name: 'Edit home page' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(
			/Could not load your latest home layout \(.+\), so it can’t be changed yet\./
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		expect(save).not.toHaveBeenCalled();
		await fireEvent.click(within(alert).getByRole('button', { name: 'Retry' }));
		await waitFor(() => expect(current.canEdit).toBe(true));
		expect(screen.queryByRole('alert')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		expect(save).toHaveBeenLastCalledWith(['b', 'c']);
	});

	it('back in the tab while editing, the row is read again', async () => {
		mount(['a', 'b', 'c']);
		await edit();
		load.mockResolvedValueOnce(['b', 'a']);
		Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true });
		document.dispatchEvent(new Event('visibilitychange'));
		await waitFor(() => expect(names()).toEqual(['Beta', 'Alpha']));
		expect(load).toHaveBeenCalledTimes(2);
	});

	it('Done waits for a save under way, then leaves', async () => {
		const put = deferred<void>();
		mount();
		await edit();
		save.mockReturnValueOnce(put.promise);
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		expect(screen.getByRole('heading', { level: 2, name: 'Edit home page' })).toBeTruthy();
		expect(screen.getByText('Saving…')).toBeTruthy();
		put.resolve();
		await waitFor(() => expect(screen.queryByRole('heading', { level: 2, name: 'Edit home page' })).toBeNull());
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit home page' }))
		);
	});

	it('Done after a failed save stays in edit mode with Retry focused', async () => {
		const put = deferred<void>();
		mount();
		await edit();
		save.mockReturnValueOnce(put.promise);
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		put.reject(new Error('offline'));
		const alert = await screen.findByRole('alert');
		await waitFor(() => expect(document.activeElement).toBe(within(alert).getByRole('button', { name: 'Retry' })));
		expect(screen.getByRole('heading', { level: 2, name: 'Edit home page' })).toBeTruthy();
	});

	it('a save that fails out of edit mode (Undo after Done) still shows its alert; Undo focuses Edit home page', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Beta' }));
		await waitFor(() => expect(current.saveStatus).toBe('saved'));
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		await waitFor(() => expect(screen.queryByRole('heading', { level: 2, name: 'Edit home page' })).toBeNull());
		save.mockRejectedValueOnce(new Error('offline'));
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit home page' }))
		);
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toMatch(/Could not save your home layout/);
		await fireEvent.click(within(alert).getByRole('button', { name: 'Discard change' }));
		expect(current.stored).toEqual(['a', 'c']);
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit home page' }))
		);
	});

	it('Undo puts the widget back into its exact slot among ids this workspace does not show', async () => {
		mount(['a', 'x', 'b']);
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		expect(save).toHaveBeenLastCalledWith(['x', 'b']);
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		expect(save).toHaveBeenLastCalledWith(['a', 'x', 'b']);
	});

	it('removing the last widget while the panel shows the bottom bar: focus goes to the heading', async () => {
		mount(['a']);
		await edit();
		const panel = screen.getByRole('complementary', { name: 'Edit home page' });
		await fireEvent.click(within(panel).getByRole('tab', { name: 'Bottom bar' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Remove Alpha' }));
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('heading', { level: 2, name: 'Edit home page' }))
		);
	});

	it('asked for again while open (the address and a request), edit mode opens once and keeps focus', async () => {
		const { rerender } = mount(['a', 'b', 'c'], { part: 'widgets' });
		await waitFor(() => expect(current.canEdit).toBe(true));
		screen.getByRole('button', { name: 'Remove Beta' }).focus();
		await rerender({ open: { part: 'widgets' } });
		await tick();
		expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Remove Beta' }));
		expect(load).toHaveBeenCalledTimes(1);
	});
});

describe('Edit mode: the bottom bar tab (#493 review)', () => {
	it('switching tabs keeps the bar editor: no second read lands on a pin still saving', async () => {
		const { loadNavLayout, saveNavLayout } = await import('#lib/frame/navLayout.ts');
		const put = deferred<{ phone: 'bar'; bar: string[] }>();
		vi.mocked(saveNavLayout).mockReturnValueOnce(put.promise as never);
		mount();
		await edit();
		const panel = screen.getByRole('complementary', { name: 'Edit home page' });
		await fireEvent.click(within(panel).getByRole('tab', { name: 'Bottom bar' }));
		await waitFor(() => expect(vi.mocked(loadNavLayout)).toHaveBeenCalledTimes(1));
		const before = [...ctx.app.navLayout.bar];
		const off = panel.querySelector<HTMLElement>('[data-section] [role="switch"][aria-checked="false"]')!;
		await fireEvent.click(off);
		const pinned = [...ctx.app.navLayout.bar];
		expect(pinned.length).toBe(before.length + 1);
		await fireEvent.click(within(panel).getByRole('tab', { name: 'Widgets' }));
		await fireEvent.click(within(panel).getByRole('tab', { name: 'Bottom bar' }));
		await tick();
		expect(vi.mocked(loadNavLayout)).toHaveBeenCalledTimes(1);
		expect([...ctx.app.navLayout.bar]).toEqual(pinned);
		put.resolve({ phone: 'bar', bar: pinned });
		await waitFor(() => expect(within(panel).getByText('Saved')).toBeTruthy());
		expect([...ctx.app.navLayout.bar]).toEqual(pinned);
	});
});

describe('Edit mode: the pointer drag', () => {
	// Three widgets one under the other, 100px each.
	function boxes(): void {
		const els = [...document.querySelectorAll<HTMLElement>('[data-widget-slot] > [data-widget]')];
		els.forEach((el, i) => {
			el.getBoundingClientRect = () =>
				({
					left: 0,
					top: i * 100,
					width: 300,
					height: 100,
					right: 300,
					bottom: i * 100 + 100,
					x: 0,
					y: i * 100,
					toJSON: () => ({})
				}) as DOMRect;
		});
		const grid = document.querySelector<HTMLElement>('[data-widget-slot]')!;
		grid.getBoundingClientRect = () =>
			({
				left: 0,
				top: 0,
				width: 300,
				height: 300,
				right: 300,
				bottom: 300,
				x: 0,
				y: 0,
				toJSON: () => ({})
			}) as DOMRect;
	}

	it('the handle drags a widget to another place; one save on release', async () => {
		mount();
		await edit();
		boxes();
		const grip = document.querySelector<HTMLElement>('[data-widget="a"] .grip')!;
		await fireEvent.pointerDown(grip, { button: 0, pointerId: 1, clientX: 10, clientY: 50 });
		await fireEvent.pointerMove(window, { pointerId: 1, clientX: 10, clientY: 250 });
		expect(names()).toEqual(['Beta', 'Gamma', 'Alpha']);
		expect(save).not.toHaveBeenCalled();
		await fireEvent.pointerUp(window, { pointerId: 1, clientX: 10, clientY: 250 });
		expect(save).toHaveBeenCalledTimes(1);
		expect(save).toHaveBeenLastCalledWith(['b', 'c', 'a']);
		expect(status()).toBe('Alpha is now 3 of 3.');
	});

	it('Escape cancels a drag', async () => {
		mount();
		await edit();
		boxes();
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-widget="a"] .grip')!, {
			button: 0,
			pointerId: 1,
			clientX: 10,
			clientY: 50
		});
		await fireEvent.pointerMove(window, { pointerId: 1, clientX: 10, clientY: 250 });
		await fireEvent.keyDown(window, { key: 'Escape' });
		await fireEvent.pointerUp(window, { pointerId: 1, clientX: 10, clientY: 250 });
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma']);
		expect(save).not.toHaveBeenCalled();
	});

	it('a hidden widget dragged from the panel drops into the grid at a place', async () => {
		mount();
		await edit();
		boxes();
		const row = document.querySelector<HTMLElement>('[data-hidden-widget="d"]')!;
		await fireEvent.pointerDown(row, { button: 0, pointerId: 2, clientX: 600, clientY: 20 });
		await fireEvent.pointerMove(window, { pointerId: 2, clientX: 50, clientY: 120 });
		// A drop place shows where it will land, between Alpha and Beta.
		expect(document.querySelector('.widget.drop')?.textContent).toBe('Delta');
		await fireEvent.pointerUp(window, { pointerId: 2, clientX: 50, clientY: 120 });
		expect(save).toHaveBeenLastCalledWith(['a', 'd', 'b', 'c']);
	});

	it('the handle keeps the pointer (a release outside the window still ends the drag)', async () => {
		mount();
		await edit();
		boxes();
		const grip = document.querySelector<HTMLElement>('[data-widget="a"] .grip')!;
		const capture = vi.fn();
		grip.setPointerCapture = capture;
		await fireEvent.pointerDown(grip, { button: 0, pointerId: 7, clientX: 10, clientY: 50 });
		expect(capture).toHaveBeenCalledWith(7);
	});

	it('a scroll during the drag moves the boxes with the grid', async () => {
		mount();
		await edit();
		boxes();
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-widget="a"] .grip')!, {
			button: 0,
			pointerId: 1,
			clientX: 10,
			clientY: 50
		});
		// The page scrolled 200px down: the grid's top is now 200px higher on screen.
		const grid = document.querySelector<HTMLElement>('[data-widget-slot]')!;
		grid.getBoundingClientRect = () =>
			({
				left: 0,
				top: -200,
				width: 300,
				height: 300,
				right: 300,
				bottom: 100,
				x: 0,
				y: -200,
				toJSON: () => ({})
			}) as DOMRect;
		await fireEvent.pointerMove(window, { pointerId: 1, clientX: 10, clientY: 50 });
		expect(names()).toEqual(['Beta', 'Gamma', 'Alpha']);
	});

	it('the drop moves the widget that was dragged, even if the layout changed under the drag', async () => {
		mount();
		await edit();
		boxes();
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-widget="b"] .grip')!, {
			button: 0,
			pointerId: 1,
			clientX: 10,
			clientY: 150
		});
		await fireEvent.pointerMove(window, { pointerId: 1, clientX: 10, clientY: 50 });
		current.stored = ['c', 'a', 'b'];
		await tick();
		await fireEvent.pointerUp(window, { pointerId: 1, clientX: 10, clientY: 50 });
		expect(save).toHaveBeenLastCalledWith(['b', 'c', 'a']);
	});

	it('on a touch screen a finger on a hidden widget scrolls; holding it (or taking its handle) drags', async () => {
		vi.useFakeTimers();
		fakeTimersContext();
		try {
			mount();
			await edit();
			boxes();
			const row = document.querySelector<HTMLElement>('[data-hidden-widget="d"]')!;
			await fireEvent.pointerDown(row, {
				button: 0,
				pointerId: 5,
				pointerType: 'touch',
				clientX: 600,
				clientY: 20
			});
			await fireEvent.pointerMove(window, { pointerId: 5, pointerType: 'touch', clientX: 600, clientY: 80 });
			vi.advanceTimersByTime(600);
			await fireEvent.pointerUp(window, { pointerId: 5, clientX: 600, clientY: 80 });
			expect(document.querySelector('.widget.drop')).toBeNull();
			expect(save).not.toHaveBeenCalled();
			// Held still: the drag starts.
			await fireEvent.pointerDown(row, {
				button: 0,
				pointerId: 6,
				pointerType: 'touch',
				clientX: 600,
				clientY: 20
			});
			vi.advanceTimersByTime(600);
			await fireEvent.pointerMove(window, { pointerId: 6, pointerType: 'touch', clientX: 50, clientY: 120 });
			expect(document.querySelector('.widget.drop')?.textContent).toBe('Delta');
			await fireEvent.pointerUp(window, { pointerId: 6, clientX: 50, clientY: 120 });
			expect(save).toHaveBeenLastCalledWith(['a', 'd', 'b', 'c']);
		} finally {
			vi.useRealTimers();
		}
	});

	it('on a touch screen the hidden widget’s handle drags at once', async () => {
		mount();
		await edit();
		boxes();
		const grip = document.querySelector<HTMLElement>('[data-hidden-widget="d"] .grip')!;
		await fireEvent.pointerDown(grip, { button: 0, pointerId: 8, pointerType: 'touch', clientX: 600, clientY: 20 });
		await fireEvent.pointerMove(window, { pointerId: 8, pointerType: 'touch', clientX: 50, clientY: 120 });
		expect(document.querySelector('.widget.drop')?.textContent).toBe('Delta');
	});

	it('released outside the grid, the hidden widget stays hidden', async () => {
		mount();
		await edit();
		boxes();
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-hidden-widget="d"]')!, {
			button: 0,
			pointerId: 2,
			clientX: 600,
			clientY: 20
		});
		await fireEvent.pointerMove(window, { pointerId: 2, clientX: 900, clientY: 900 });
		await fireEvent.pointerUp(window, { pointerId: 2, clientX: 900, clientY: 900 });
		expect(save).not.toHaveBeenCalled();
	});
});

describe('Edit mode (phone)', () => {
	beforeEach(() => phoneScreen(true));

	it('compact cards (the widget content hidden, a description shown); no side panel', async () => {
		mount();
		await edit();
		expect(document.querySelector<HTMLElement>('[data-widget="a"] .content')?.hidden).toBe(true);
		expect(screen.getByText('Alpha in one line.')).toBeTruthy();
		expect(screen.queryByRole('complementary')).toBeNull();
	});

	it('Add widget opens a sheet of the hidden widgets; a tap adds one at the end and closes the sheet', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Add widget' }));
		const sheet = await screen.findByRole('dialog', { name: 'Add widget' });
		await fireEvent.click(within(sheet).getByRole('button', { name: /Delta/ }));
		expect(save).toHaveBeenLastCalledWith(['a', 'b', 'c', 'd']);
		await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Add widget' })).toBeNull());
		expect(names()).toEqual(['Alpha', 'Beta', 'Gamma', 'Delta']);
	});

	it('the Bottom bar section follows the widgets; ?edit=bar takes focus there', async () => {
		mount(['a', 'b', 'c'], { part: 'bar' });
		await waitFor(() => expect(document.activeElement?.id).toBe('home-edit-bar'));
		const bar = document.activeElement as HTMLElement;
		expect(within(bar).getByRole('heading', { level: 2, name: 'Phone navigation' })).toBeTruthy();
		expect(within(bar).getByRole('heading', { level: 3, name: 'Bottom bar' })).toBeTruthy();
		// After the widgets.
		const list = screen.getByRole('list', { name: 'Widgets on the home page' });
		expect(list.compareDocumentPosition(bar) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('a long press on a card starts the drag; moving first is a scroll', async () => {
		vi.useFakeTimers();
		fakeTimersContext();
		try {
			mount();
			await edit();
			const els = [...document.querySelectorAll<HTMLElement>('[data-widget-slot] > [data-widget]')];
			els.forEach((el, i) => {
				el.getBoundingClientRect = () =>
					({
						left: 0,
						top: i * 100,
						width: 300,
						height: 100,
						right: 300,
						bottom: i * 100 + 100,
						x: 0,
						y: i * 100,
						toJSON: () => ({})
					}) as DOMRect;
			});
			const card = els[0];
			// Moved before the press is long: no drag.
			await fireEvent.pointerDown(card, { pointerId: 3, pointerType: 'touch', clientX: 10, clientY: 50 });
			await fireEvent.pointerMove(window, { pointerId: 3, pointerType: 'touch', clientX: 10, clientY: 90 });
			vi.advanceTimersByTime(600);
			await fireEvent.pointerUp(window, { pointerId: 3, clientX: 10, clientY: 90 });
			expect(save).not.toHaveBeenCalled();
			// Held still: the drag starts.
			await fireEvent.pointerDown(card, { pointerId: 4, pointerType: 'touch', clientX: 10, clientY: 50 });
			vi.advanceTimersByTime(600);
			await fireEvent.pointerMove(window, { pointerId: 4, pointerType: 'touch', clientX: 10, clientY: 150 });
			await fireEvent.pointerUp(window, { pointerId: 4, clientX: 10, clientY: 150 });
			expect(save).toHaveBeenLastCalledWith(['b', 'a', 'c']);
		} finally {
			vi.useRealTimers();
		}
	});
});
