// The states (v0.11.0 design §5 "States", States board; #355): one pattern for empty, loading, error, switched
// off, no workspace and not found, the offline notice, undo, and banners.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Banner from './Banner.svelte';
import Notice from './Notice.svelte';
import Skeleton from './Skeleton.svelte';
import skeletonSource from './Skeleton.svelte?raw';
import StateNote from './StateNote.svelte';
import UndoStrip from './UndoStrip.svelte';

afterEach(() => vi.useRealTimers());

describe('StateNote', () => {
	it('empty: the caller’s title and line, at most one action', () => {
		render(StateNote, {
			kind: 'empty',
			title: 'No cards yet',
			text: 'Start with a deck.',
			action: { label: 'Add the HSK 1 deck', href: '/decks/hsk1' }
		});
		expect(screen.getByRole('heading', { level: 2, name: 'No cards yet' })).toBeTruthy();
		expect(screen.getByText('Start with a deck.')).toBeTruthy();
		expect(screen.getAllByRole('link')).toHaveLength(1);
	});

	it('the other kinds have their default words; an error is announced', () => {
		render(StateNote, { kind: 'error', layout: 'inline' });
		expect(screen.getByRole('alert').textContent).toContain('Couldn’t load this');
		render(StateNote, { kind: 'no-workspace' });
		expect(screen.getByRole('heading', { name: 'Choose a workspace first' })).toBeTruthy();
		render(StateNote, { kind: 'not-found', level: 1 });
		expect(screen.getByRole('heading', { level: 1, name: 'This isn’t here any more' })).toBeTruthy();
		render(StateNote, { kind: 'off', title: 'Journal is switched off' });
		expect(screen.getByText('Turn it back on in Settings → Features.')).toBeTruthy();
	});

	it('rich text replaces the line', () => {
		const children = createRawSnippet(() => ({
			render: () => '<span>Turn it on in <a href="/settings">Settings</a>.</span>'
		}));
		render(StateNote, { kind: 'off', title: 'Off', children });
		expect(screen.getByRole('link', { name: 'Settings' })).toBeTruthy();
	});
});

describe('Skeleton', () => {
	it('announces loading once; the grey lines are hidden; no whole-screen spinner', () => {
		const { container } = render(Skeleton, { shape: 'rows', count: 2 });
		const status = screen.getByRole('status');
		expect(status.getAttribute('aria-busy')).toBe('true');
		expect(status.textContent).toContain('Loading…');
		expect(container.querySelectorAll('.row[aria-hidden="true"]')).toHaveLength(2);
		expect(skeletonSource).toMatch(/prefers-reduced-motion: reduce[\s\S]*animation: none/);
	});
});

describe('Notice', () => {
	it('a status with a bold title and one line', () => {
		render(Notice, { title: 'You’re offline', text: 'Cards still work.' });
		expect(screen.getByRole('status').textContent).toContain('You’re offline');
	});
});

describe('UndoStrip', () => {
	it('says what happened, Undo is a button, and it leaves after its time unless held', async () => {
		vi.useFakeTimers();
		const onaction = vi.fn();
		const ondismiss = vi.fn();
		const { container } = render(UndoStrip, { message: 'Card suspended', onaction, ondismiss, duration: 1000 });
		expect(screen.getByRole('status').textContent).toContain('Card suspended');
		await fireEvent.click(screen.getByRole('button', { name: 'Undo' }));
		expect(onaction).toHaveBeenCalledOnce();
		await fireEvent.pointerEnter(container.querySelector('.undo-strip')!);
		vi.advanceTimersByTime(2000);
		expect(ondismiss).not.toHaveBeenCalled();
		await fireEvent.pointerLeave(container.querySelector('.undo-strip')!);
		vi.advanceTimersByTime(1000);
		expect(ondismiss).toHaveBeenCalledOnce();
	});
});

describe('Banner', () => {
	it('a named region with a dot by tone, an action and a named dismiss', async () => {
		const onaction = vi.fn();
		const ondismiss = vi.fn();
		const { container } = render(Banner, {
			tone: 'important',
			heading: 'Maintenance',
			actionLabel: 'Details',
			onaction,
			dismissLabel: 'Dismiss',
			ondismiss
		});
		expect(screen.getByRole('region', { name: 'Maintenance' })).toBeTruthy();
		expect(container.querySelector('.banner.important .dot')).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Details' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Dismiss' }));
		expect(onaction).toHaveBeenCalledOnce();
		expect(ondismiss).toHaveBeenCalledOnce();
	});

	it('an action with a link, and no action without a label', () => {
		render(Banner, { heading: 'New version', actionLabel: 'Reload', actionHref: '/' });
		expect(screen.getByRole('link', { name: 'Reload' })).toBeTruthy();
		render(Banner, { heading: 'Plain' });
		expect(screen.queryAllByRole('button')).toHaveLength(0);
	});
});
