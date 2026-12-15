// The bottom bar and a tap that takes focus from a text field (review web-2): Chromium's GestureTap sends mousedown
// (focus moves: focusout of the field, focusin of the button), hit-tests again after a layout update, then sends
// mouseup and click. If the bar came back in between, a tap in the bar's strip would lose its click. Hiding the bar
// stays immediate; showing it after a focus change waits until the tap is over.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { watchKeyboard } from './keyboard';

let mm: typeof window.matchMedia;
beforeEach(() => {
	vi.useFakeTimers();
	mm = window.matchMedia;
	window.matchMedia = ((q: string) => ({
		matches: q === '(pointer: coarse)',
		media: q,
		addEventListener() {},
		removeEventListener() {}
	})) as never;
	document.body.innerHTML = '<input id="f"><button id="b">Check</button>';
});
afterEach(() => {
	window.matchMedia = mm;
	vi.useRealTimers();
	document.body.innerHTML = '';
});

const field = (): HTMLInputElement => document.getElementById('f') as HTMLInputElement;
const button = (): HTMLButtonElement => document.getElementById('b') as HTMLButtonElement;

describe('watchKeyboard during a tap', () => {
	it('hides the bar at once when a text field takes focus', () => {
		const states: boolean[] = [];
		const stop = watchKeyboard((open) => states.push(open));
		expect(states).toEqual([false]);
		field().focus();
		expect(states).toEqual([false, true]);
		stop();
	});

	it('keeps the bar hidden until the tap is fully dispatched', () => {
		const states: boolean[] = [];
		const stop = watchKeyboard((open) => states.push(open));
		field().focus();
		expect(states.at(-1)).toBe(true);
		let openAtClick: boolean | undefined;
		button().addEventListener('click', () => (openAtClick = states.at(-1)));
		// One tap, one task: mousedown moves focus, then mouseup and click.
		button().dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
		button().focus();
		button().dispatchEvent(new MouseEvent('mouseup', { bubbles: true }));
		button().click();
		expect(openAtClick).toBe(true);
		vi.runAllTimers();
		expect(states.at(-1)).toBe(false);
		stop();
	});

	it('waits for the finger to lift when focus moves while it is down', () => {
		const states: boolean[] = [];
		const stop = watchKeyboard((open) => states.push(open));
		field().focus();
		vi.runAllTimers();
		document.dispatchEvent(new Event('pointerdown', { bubbles: true }));
		button().focus();
		vi.runAllTimers();
		expect(states.at(-1)).toBe(true);
		document.dispatchEvent(new Event('pointerup', { bubbles: true }));
		expect(states.at(-1)).toBe(true);
		vi.runAllTimers();
		expect(states.at(-1)).toBe(false);
		stop();
	});

	it('stays hidden when focus moves from one text field to another', () => {
		document.body.innerHTML = '<input id="f"><textarea id="g"></textarea>';
		const states: boolean[] = [];
		const stop = watchKeyboard((open) => states.push(open));
		field().focus();
		(document.getElementById('g') as HTMLTextAreaElement).focus();
		vi.runAllTimers();
		expect(states).toEqual([false, true]);
		stop();
	});
});
