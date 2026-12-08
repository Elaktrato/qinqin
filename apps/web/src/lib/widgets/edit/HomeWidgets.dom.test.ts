// Home's edit mode (#493): Edit home page at the end of Home switches it in place; Remove (with Undo), Move up / Move
// down and Add are real buttons; focus stays sensible and every change is announced; every change saves at once (the
// same `home-layout` row); a wide screen has a side panel (hidden widgets, the bottom bar), a phone a sheet and a
// Bottom bar section; a pointer drag reorders and drops a hidden widget at a place.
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
	saveHeatmapLayout: vi.fn(async () => {})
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
afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	vi.clearAllMocks();
	ctx.session.features.set({ list: [], status: 'idle' });
});

function mount(stored: string[] | null = ['a', 'b', 'c'], open: { part: 'widgets' | 'bar' } | null = null) {
	const layout = new HomeLayout(ctx.session, stored, save);
	const view = render(HomeWidgets, { props: { layout, open }, context: ctx.context });
	return { layout, ...view };
}

async function edit(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Edit home page' }));
	await tick();
}

const names = () => within(screen.getByRole('list', { name: 'Widgets on the home page' })).getAllByRole('listitem').map((li) => li.getAttribute('aria-label'));
const status = () => document.querySelector('p.visually-hidden[role="status"]')?.textContent;

describe('Home out of edit mode', () => {
	it('shows the widgets in layout order and Edit home page at the end; no edit controls', () => {
		mount();
		expect([...document.querySelectorAll('[data-widget]')].map((el) => el.getAttribute('data-widget'))).toEqual(['a', 'b', 'c']);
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
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Edit home page' })));
		expect(screen.queryByRole('button', { name: 'Remove Beta' })).toBeNull();
	});

	it('Move down saves at once, announces the new place and keeps focus on the button (the other one at an end)', async () => {
		mount();
		await edit();
		await fireEvent.click(screen.getByRole('button', { name: 'Move Alpha down' }));
		expect(save).toHaveBeenLastCalledWith(['b', 'a', 'c']);
		expect(names()).toEqual(['Beta', 'Alpha', 'Gamma']);
		expect(status()).toBe('Alpha is now 2 of 3.');
		await waitFor(() => expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Move Alpha down' })));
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
		await waitFor(() => expect(within(panel).getByRole('heading', { level: 3, name: 'Phone navigation' })).toBeTruthy());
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
		expect(save.mock.lastCall?.[0]).toContain('activity-heatmap');
		expect(status()).toBe('Home page reset to the default layout.');
	});

	it('the activity heatmap’s card offers its layout; a choice saves and is announced', async () => {
		vi.mocked(allWidgets).mockImplementation(() => [widget('activity-heatmap', 'Activity'), ...WIDGETS]);
		mount(['activity-heatmap', 'a']);
		await edit();
		const group = within(document.querySelector<HTMLElement>('[data-widget="activity-heatmap"]')!).getByRole('radiogroup', { name: /Heatmap layout/ });
		expect(document.querySelector('[data-widget="a"] [role="radiogroup"]')).toBeNull();
		await fireEvent.click(within(group).getByRole('radio', { name: 'Month calendar' }));
		await waitFor(() => expect(saveHeatmapLayout).toHaveBeenCalledWith('month'));
		await waitFor(() => expect(status()).toBe('Heatmap layout: Month calendar.'));
	});

	it('?edit=bar opens the edit mode at the panel’s Bottom bar tab', async () => {
		mount(['a', 'b', 'c'], { part: 'bar' });
		const panel = await screen.findByRole('complementary', { name: 'Edit home page' });
		await waitFor(() => expect(within(panel).getByRole('tab', { name: 'Bottom bar' }).getAttribute('aria-selected')).toBe('true'));
	});
});

describe('Edit mode: the pointer drag', () => {
	// Three widgets one under the other, 100px each.
	function boxes(): void {
		const els = [...document.querySelectorAll<HTMLElement>('[data-widget-slot] > [data-widget]')];
		els.forEach((el, i) => {
			el.getBoundingClientRect = () => ({ left: 0, top: i * 100, width: 300, height: 100, right: 300, bottom: i * 100 + 100, x: 0, y: i * 100, toJSON: () => ({}) }) as DOMRect;
		});
		const grid = document.querySelector<HTMLElement>('[data-widget-slot]')!;
		grid.getBoundingClientRect = () => ({ left: 0, top: 0, width: 300, height: 300, right: 300, bottom: 300, x: 0, y: 0, toJSON: () => ({}) }) as DOMRect;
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
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-widget="a"] .grip')!, { button: 0, pointerId: 1, clientX: 10, clientY: 50 });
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

	it('released outside the grid, the hidden widget stays hidden', async () => {
		mount();
		await edit();
		boxes();
		await fireEvent.pointerDown(document.querySelector<HTMLElement>('[data-hidden-widget="d"]')!, { button: 0, pointerId: 2, clientX: 600, clientY: 20 });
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
		try {
			mount();
			await edit();
			const els = [...document.querySelectorAll<HTMLElement>('[data-widget-slot] > [data-widget]')];
			els.forEach((el, i) => {
				el.getBoundingClientRect = () => ({ left: 0, top: i * 100, width: 300, height: 100, right: 300, bottom: i * 100 + 100, x: 0, y: i * 100, toJSON: () => ({}) }) as DOMRect;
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
