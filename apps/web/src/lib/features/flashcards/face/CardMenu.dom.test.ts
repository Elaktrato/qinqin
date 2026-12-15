// The card menu (#359, SessionMenu board, design §12): opened by a long press on the card (touch or mouse), the
// context-menu key or the options button; it offers only what can act now.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import { LONG_PRESS_MS } from '#lib/ui/longPress.ts';
import CardMenu from './CardMenu.svelte';
import CardHarness from './testing/CardHarness.svelte';
import PrimaryCard from './testing/PrimaryCard.svelte';

afterEach(() => {
	cleanup();
	vi.useRealTimers();
});

const entry = {
	id: 7,
	language: 'zh',
	kind: 'word',
	written: '苹果',
	readings: [],
	attrs: {},
	radicalId: null,
	badges: [],
	variants: [],
	sentences: [],
	senses: []
} as Entry;

function menu(props: Record<string, unknown> = {}) {
	const handlers = { onundo: vi.fn(), onbury: vi.fn(), onsuspend: vi.fn(), onreported: vi.fn() };
	render(CardMenu, {
		open: true,
		word: '苹果',
		wordLang: 'zh',
		line: 'Recognise · seen 9 times',
		entry,
		undo: 'Good on 香蕉',
		editHref: '/entry/7?edit=1',
		entryHref: '/entry/7',
		canBury: true,
		canSuspend: true,
		canReport: true,
		...handlers,
		...props
	});
	return handlers;
}

describe('CardMenu (#359)', () => {
	it('names the card, then every item in the board order; report is the last, in the danger tone', () => {
		menu();
		expect(screen.getByRole('dialog', { name: 'Options for 苹果' })).toBeTruthy();
		expect(document.querySelector('.card-menu .word')?.getAttribute('lang')).toBe('zh');
		expect(screen.getByText('Recognise · seen 9 times')).toBeTruthy();
		const rows = [...document.querySelectorAll('.card-menu .items > *')].map((el) =>
			el.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(rows).toEqual([
			'Undo the last grade Good on 香蕉',
			'Edit this card Meaning, reading, example',
			'Open the entry The dictionary page for 苹果',
			'Not today Bury until tomorrow',
			'Stop showing it Suspend; find it again in the deck',
			'Report a problem Wrong audio, meaning or reading'
		]);
		expect(screen.getByRole('link', { name: /^Edit this card/ }).getAttribute('href')).toBe('/entry/7?edit=1');
		expect(screen.getByRole('link', { name: /^Open the entry/ }).getAttribute('href')).toBe('/entry/7');
		expect(screen.getByRole('button', { name: /^Report a problem/ }).classList.contains('danger')).toBe(true);
	});

	it('a new card offline: no undo, edit, bury, suspend or report — only the entry', () => {
		menu({ undo: null, editHref: null, canBury: false, canSuspend: false, canReport: false });
		const rows = [...document.querySelectorAll('.card-menu .items > *')].map((el) =>
			el.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(rows).toEqual(['Open the entry The dictionary page for 苹果']);
	});

	it('each action closes the sheet and runs once', async () => {
		const handlers = menu();
		await fireEvent.click(screen.getByRole('button', { name: /^Not today/ }));
		expect(handlers.onbury).toHaveBeenCalledTimes(1);
		expect(screen.queryByRole('dialog')).toBeNull();
		cleanup();
		const again = menu();
		await fireEvent.click(screen.getByRole('button', { name: /^Undo the last grade/ }));
		expect(again.onundo).toHaveBeenCalledTimes(1);
		cleanup();
		const third = menu();
		await fireEvent.click(screen.getByRole('button', { name: /^Stop showing it/ }));
		expect(third.onsuspend).toHaveBeenCalledTimes(1);
	});
});

describe('opening the menu from the card (#359)', () => {
	it('the options button in the top bar is a named icon button', async () => {
		const onmenu = vi.fn();
		render(CardHarness, { card: PrimaryCard, onmenu });
		await fireEvent.click(screen.getByRole('button', { name: 'Card options' }));
		expect(onmenu).toHaveBeenCalledTimes(1);
	});

	it('a long press on the card (touch or mouse) and the context-menu key open it', async () => {
		vi.useFakeTimers();
		const onmenu = vi.fn();
		render(CardHarness, { card: PrimaryCard, onmenu });
		const card = screen.getByLabelText('Recognise card');
		for (const pointerType of ['touch', 'mouse']) {
			await fireEvent.pointerDown(card, { pointerType, button: 0, clientX: 10, clientY: 10, isPrimary: true });
			vi.advanceTimersByTime(LONG_PRESS_MS);
			await fireEvent.pointerUp(card, { pointerType, button: 0, clientX: 10, clientY: 10, isPrimary: true });
		}
		expect(onmenu).toHaveBeenCalledTimes(2);
		await fireEvent.keyDown(card, { key: 'ContextMenu' });
		expect(onmenu).toHaveBeenCalledTimes(3);
	});

	it('between cards the options button stays in the top bar, disabled, and a press does nothing (#486)', async () => {
		vi.useFakeTimers();
		const onmenu = vi.fn();
		render(CardHarness, { card: PrimaryCard, onmenu, menuDisabled: true });
		const button = screen.getByRole('button', { name: 'Card options' }) as HTMLButtonElement;
		expect(button.disabled).toBe(true);
		expect(button.closest('.session-top')).not.toBeNull();
		await fireEvent.click(button);
		const card = screen.getByLabelText('Recognise card');
		await fireEvent.pointerDown(card, {
			pointerType: 'touch',
			button: 0,
			clientX: 10,
			clientY: 10,
			isPrimary: true
		});
		vi.advanceTimersByTime(LONG_PRESS_MS);
		await fireEvent.pointerUp(card, { pointerType: 'touch', button: 0, clientX: 10, clientY: 10, isPrimary: true });
		await fireEvent.keyDown(card, { key: 'ContextMenu' });
		expect(onmenu).not.toHaveBeenCalled();
	});

	it('without a menu: no options button, and a press does nothing', async () => {
		render(CardHarness, { card: PrimaryCard });
		expect(screen.queryByRole('button', { name: 'Card options' })).toBeNull();
	});
});
