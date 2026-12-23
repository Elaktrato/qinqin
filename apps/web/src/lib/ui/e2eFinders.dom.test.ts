// The Android emulator driver finds InlineChoice options and SwitchRow switches by their markup
// (apps/android/e2e/finders.mjs, find.radio and find.switch, #594). That driver runs only on an emulator, so a change
// to these components' roles, labels or classes would break it unseen: this test runs the driver's own finder
// expressions against the real components, and fails here first.
import { render } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { find } from '../../../../android/e2e/finders.mjs';
import InlineChoice from './InlineChoice.svelte';
import SwitchRow from './SwitchRow.svelte';

/** Evaluates a finder expression in the page, as DevTools does on the device. jsdom lays nothing out, so every
 * element gets one client rect (the finders keep only visible elements). */
function ev(expr: string): HTMLElement | null | undefined {
	const rects = Element.prototype.getClientRects;
	Element.prototype.getClientRects = function () {
		return [{}] as unknown as DOMRectList;
	};
	try {
		return (0, eval)(expr) as HTMLElement | null | undefined;
	} finally {
		Element.prototype.getClientRects = rects;
	}
}

const MODES = [
	{ value: 'light', label: 'Light' },
	{ value: 'dark', label: 'Dark' },
	{ value: 'system', label: 'System' }
];

describe('the driver finds InlineChoice options', () => {
	it('by the group label and the exact option name', () => {
		render(InlineChoice, { label: 'Mode', value: 'light', options: MODES });
		const dark = ev(find.radio('Mode', 'Dark'));
		expect(dark?.getAttribute('role')).toBe('radio');
		expect(dark?.getAttribute('aria-checked')).toBe('false');
		expect(ev(find.radio('Mode', 'Light'))?.getAttribute('aria-checked')).toBe('true');
		expect(ev(find.radio('Mode', 'Dar'))).toBeNull();
		expect(ev(find.radio('Mod', 'Dark'))).toBeNull();
		expect(ev(find.radio('Theme', 'Dark'))).toBeNull();
	});

	it('with a sub line, and with a hidden label (the group named by aria-label)', () => {
		render(InlineChoice, { label: 'Corners', sub: 'Of cards and sheets', value: 'dark', options: MODES });
		render(InlineChoice, { label: 'Size', hideLabel: true, value: 'light', options: MODES });
		expect(ev(find.radio('Corners', 'Dark'))?.getAttribute('aria-checked')).toBe('true');
		expect(ev(find.radio('Size', 'System'))?.textContent?.trim()).toBe('System');
	});
});

describe('the driver finds SwitchRow switches', () => {
	it('by the exact label, beside a sub line and a value, disabled ones too', () => {
		render(SwitchRow, { label: 'Vocab', sub: 'Recognise', checked: true });
		render(SwitchRow, { label: 'Reverse', value: '1', checked: true, disabled: true });
		expect(ev(find.switch('Vocab'))?.getAttribute('aria-checked')).toBe('true');
		const locked = ev(find.switch('Reverse')) as HTMLButtonElement | undefined;
		expect(locked?.disabled).toBe(true);
		expect(ev(find.switch('Rev'))).toBeUndefined();
	});
});
