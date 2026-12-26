// The on-screen keyboard (#712): keys type into the field they belong to, at its caret, and the field's binding sees
// it; Backspace, Space and the hyphen; the pointer never takes the focus from the field; the keys are one tab stop
// with arrow keys between them; an optional order toggle and Enter key.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ScreenKeyboardHarness from './testing/ScreenKeyboardHarness.svelte';

const ROWS = [
	['й', 'ц', 'у'],
	['ф', 'ы'],
	['я', 'ч', 'с']
];

afterEach(cleanup);

const field = () => screen.getByRole('textbox', { name: 'Answer' }) as HTMLInputElement;
const value = () => screen.getByTestId('value').textContent;
const key = (name: string) => screen.getByRole('button', { name });

describe('ScreenKeyboard', () => {
	it('is a named group of keys, the letters in their language', () => {
		render(ScreenKeyboardHarness, { rows: ROWS });
		expect(screen.getByRole('group', { name: 'Russian keyboard' })).toBeTruthy();
		for (const letter of ROWS.flat()) expect(key(letter).getAttribute('lang')).toBe('ru');
		expect(key('Space')).toBeTruthy();
		expect(key('Backspace')).toBeTruthy();
		expect(key('-')).toBeTruthy();
	});

	it('types at the caret of its field, and the binding holds the text', async () => {
		render(ScreenKeyboardHarness, { rows: ROWS, initial: 'йс' });
		const input = field();
		input.setSelectionRange(1, 1);
		await fireEvent.click(key('у'));
		expect(input.value).toBe('йус');
		expect(value()).toBe('йус');
		expect(input.selectionStart).toBe(2);
		await fireEvent.click(key('Space'));
		await fireEvent.click(key('-'));
		expect(value()).toBe('йу -с');
	});

	it('replaces a selection, and Backspace removes the selection or the letter before the caret', async () => {
		render(ScreenKeyboardHarness, { rows: ROWS, initial: 'фыс' });
		const input = field();
		input.setSelectionRange(0, 2);
		await fireEvent.click(key('я'));
		expect(value()).toBe('яс');
		input.setSelectionRange(2, 2);
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('я');
		input.setSelectionRange(0, 1);
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('');
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('');
	});

	it('a pointer press on a key leaves the focus in the field', async () => {
		render(ScreenKeyboardHarness, { rows: ROWS });
		const input = field();
		input.focus();
		const down = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
		key('ц').dispatchEvent(down);
		expect(down.defaultPrevented).toBe(true);
		await fireEvent.click(key('ц'));
		expect(document.activeElement).toBe(input);
	});

	it('the keys are one tab stop; arrow keys move between them, Enter types', async () => {
		render(ScreenKeyboardHarness, { rows: ROWS });
		const tabbable = screen
			.getByRole('group', { name: 'Russian keyboard' })
			.querySelectorAll('button[tabindex="0"]');
		expect(tabbable).toHaveLength(1);
		expect(tabbable[0].textContent?.trim()).toBe('й');
		const first = key('й');
		first.focus();
		await fireEvent.keyDown(first, { key: 'ArrowRight' });
		expect(document.activeElement).toBe(key('ц'));
		await fireEvent.keyDown(key('ц'), { key: 'ArrowDown' });
		expect(document.activeElement).toBe(key('ы'));
		// Down and up land at about the same place along the next row.
		await fireEvent.keyDown(key('ы'), { key: 'ArrowDown' });
		expect(document.activeElement).toBe(key('с'));
		await fireEvent.keyDown(key('с'), { key: 'ArrowLeft' });
		expect(document.activeElement).toBe(key('ч'));
		await fireEvent.keyDown(key('ч'), { key: 'Home' });
		expect(document.activeElement).toBe(key('я'));
		expect(key('я').getAttribute('tabindex')).toBe('0');
		expect(key('й').getAttribute('tabindex')).toBe('-1');
		await fireEvent.click(key('я'));
		expect(value()).toBe('я');
	});

	it('is off with its field', () => {
		render(ScreenKeyboardHarness, { rows: ROWS, disabled: true });
		expect((key('й') as HTMLButtonElement).disabled).toBe(true);
		expect((key('Backspace') as HTMLButtonElement).disabled).toBe(true);
		expect((key('Space') as HTMLButtonElement).disabled).toBe(true);
	});

	it('offers the order toggle and an Enter key when asked', async () => {
		const onchange = vi.fn();
		const run = vi.fn();
		render(ScreenKeyboardHarness, {
			rows: ROWS,
			alternate: { label: 'Phonetic', pressed: false, onchange },
			enter: { label: 'Search', run }
		});
		const toggle = key('Phonetic');
		expect(toggle.getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(toggle);
		expect(onchange).toHaveBeenCalledWith(true);
		await fireEvent.click(key('Search'));
		expect(run).toHaveBeenCalledOnce();
	});

	it('joins letter keys through a composer while they follow each other at the caret (Hangul 2-set)', async () => {
		// A toy composer: x after x is X; Backspace on X leaves x. Hangul's is lib/languages/hangulInput.ts.
		const compose = {
			add: (last: string | null, k: string) => (k !== 'x' ? null : last === 'x' ? 'X' : (last ?? '') + 'x'),
			back: (last: string) => (last === 'X' ? 'x' : '')
		};
		const onchar = vi.fn();
		render(ScreenKeyboardHarness, { rows: [['x', 'y']], compose, onchar });
		await fireEvent.click(key('x'));
		await fireEvent.click(key('x'));
		expect(value()).toBe('X');
		expect(onchar).toHaveBeenCalledTimes(2);
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('x');
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('');
		await fireEvent.click(key('x'));
		await fireEvent.click(key('y'));
		await fireEvent.click(key('x'));
		expect(value()).toBe('xyx');
		// The caret moved away: the next x starts a new block, and Backspace deletes a whole letter.
		field().setSelectionRange(1, 1);
		await fireEvent.click(key('x'));
		expect(value()).toBe('xxyx');
		field().setSelectionRange(4, 4);
		await fireEvent.click(key('Backspace'));
		expect(value()).toBe('xxy');
	});

	it('a block the field no longer holds is finished (the value changed under the caret)', async () => {
		// A composer that marks every join: a key added to a block wraps it.
		const compose = {
			add: (last: string | null, k: string) => (k !== 'x' ? null : last === null ? 'x' : `[${last}]`),
			back: () => ''
		};
		render(ScreenKeyboardHarness, { rows: [['x']], compose });
		await fireEvent.click(key('x'));
		field().value = 'y';
		field().setSelectionRange(1, 1);
		await fireEvent.click(key('x'));
		expect(value()).toBe('yx');
	});

	it('Enter finishes the block being written (ㅎ ㅏ ㄴ, Enter, ㅏ is 한ㅏ, not 하나)', async () => {
		const compose = {
			add: (last: string | null, k: string) => (k !== 'x' ? null : last === 'x' ? 'X' : (last ?? '') + 'x'),
			back: (last: string) => (last === 'X' ? 'x' : '')
		};
		const run = vi.fn();
		render(ScreenKeyboardHarness, { rows: [['x']], compose, enter: { label: 'Search', run } });
		await fireEvent.click(key('x'));
		await fireEvent.click(key('Search'));
		expect(run).toHaveBeenCalledOnce();
		await fireEvent.click(key('x'));
		expect(value()).toBe('xx');
	});
});
