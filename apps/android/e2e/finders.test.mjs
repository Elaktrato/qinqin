// The driver's finders (#37, #594) against the markup of the web app's library controls (lib/ui): InlineChoice and
// SwitchRow as they render since #366 and #358, the controls the extended suites' theme and study steps use.
// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from 'vitest';
import { find, workspaceRow } from './finders.mjs';

const ev = (expr) => window.eval(expr);

beforeEach(() => {
	// jsdom lays nothing out: every element counts as visible.
	window.Element.prototype.getClientRects = function () {
		return this.hidden ? [] : [{}];
	};
	document.body.innerHTML = `
		<div class="inline-choice"><span class="label" id="m-l">Mode</span>
			<div class="options" role="radiogroup" aria-labelledby="m-l">
				<button type="button" role="radio" aria-checked="true">Light</button>
				<button type="button" role="radio" aria-checked="false">Dark</button>
				<button type="button" role="radio" aria-checked="false">System</button>
			</div></div>
		<div role="radiogroup" aria-label="Corners"><button role="radio">Dark</button></div>
		<div role="dialog">
			<button type="button" class="switch-row" role="switch" aria-checked="true" disabled>
				<span class="text"><span class="label">Reverse</span></span><span class="value">1</span></button>
			<button type="button" class="switch-row" role="switch" aria-checked="true">
				<span class="text"><span class="label">Vocab</span><span class="sub">Recognise</span></span></button>
		</div>
		<button role="switch" hidden><span class="label">Vocab</span></button>`;
});

describe('find.radio', () => {
	it('finds an option of the group named by its label, by exact name', () => {
		expect(ev(find.radio('Mode', 'Dark'))?.getAttribute('aria-checked')).toBe('false');
		expect(ev(find.radio('Mode', 'Light'))?.textContent).toBe('Light');
		expect(ev(find.radio('Corners', 'Dark'))?.closest('[role=radiogroup]').getAttribute('aria-label')).toBe(
			'Corners'
		);
	});
	it('answers null for another group or a missing option', () => {
		expect(ev(find.radio('Theme', 'Dark'))).toBeNull();
		expect(ev(find.radio('Mode', 'Dar'))).toBeNull();
	});
});

describe('find.switch', () => {
	const scope = '[role=dialog] [role=switch], dialog[open] [role=switch]';
	it('finds a switch row by its label, disabled (locked) ones too, beside its count and sub line', () => {
		expect(ev(find.switch('Reverse', scope))?.disabled).toBe(true);
		expect(ev(find.switch('Vocab', scope))?.getAttribute('aria-checked')).toBe('true');
	});
	it('matches the whole label and only visible switches in the scope', () => {
		expect(ev(find.switch('Rev', scope))).toBeUndefined();
		document.querySelector('[role=dialog]').remove();
		expect(ev(find.switch('Vocab', scope))).toBeUndefined();
	});
});

describe('a <dialog open> scope', () => {
	const scope = '[role=dialog] [role=switch], dialog[open] [role=switch]';
	beforeEach(() => {
		// The library's Dialog and Drawer are native <dialog> elements, open with the attribute and no role.
		document.body.innerHTML = `
			<dialog open aria-label="Study settings">
				<button type="button" class="switch-row" role="switch" aria-checked="false">
					<span class="text"><span class="label">Listening</span></span></button>
				<button type="button">Chinese</button>
			</dialog>
			<dialog aria-label="Closed sheet">
				<button type="button" class="switch-row" role="switch"><span class="label">Hidden</span></button>
			</dialog>`;
	});
	it('finds a switch, a sheet row and the dialog itself in an open <dialog>', () => {
		expect(ev(find.switch('Listening', scope))?.getAttribute('aria-checked')).toBe('false');
		expect(ev(workspaceRow('Chinese'))?.textContent).toBe('Chinese');
		expect(ev(find.dialog('Study settings'))?.tagName).toBe('DIALOG');
	});
	it('finds nothing in a closed <dialog>', () => {
		expect(ev(find.switch('Hidden', scope))).toBeUndefined();
		expect(ev(find.dialog('Closed sheet'))).toBeUndefined();
	});
});

describe('find.named', () => {
	it('skips disabled controls, so it cannot find a locked switch', () => {
		expect(ev(find.named('Reverse', '[role=switch]'))).toBeUndefined();
		expect(ev(find.named('Vocab', '[role=switch]'))?.textContent).toContain('Vocab');
	});
});
