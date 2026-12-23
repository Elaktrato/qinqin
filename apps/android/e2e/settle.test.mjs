// The driver's click that waits for the page to hold still, and its focus diagnostics (#445).
import { describe, expect, it } from 'vitest';
import { SAMPLE, clickFailure, describeElement, focusFailure, layoutKey, readyToClick, settled } from './settle.mjs';

const view = (h = 800) => ({ w: 412, h, vw: 412, vh: h, top: 0, sx: 0, sy: 0 });
const sample = ({ y = 300, h = 800, hit = true, at = null } = {}) => ({
	box: { x: 24, y, w: 364, h: 48 },
	view: view(h),
	hit,
	at
});

// A stub element: enough of the DOM for describeElement and SAMPLE.
function el(
	tag,
	{
		id = '',
		attrs = {},
		text = '',
		labels = [],
		rect = { left: 24, top: 300, width: 364, height: 48 },
		children = []
	} = {}
) {
	const node = {
		nodeType: 1,
		tagName: tag.toUpperCase(),
		id,
		textContent: text,
		labels,
		children,
		scrolled: 0,
		getAttribute: (n) => attrs[n] ?? null,
		getBoundingClientRect: () => ({ ...rect, right: rect.left + rect.width, bottom: rect.top + rect.height }),
		scrollIntoView() {
			node.scrolled += 1;
			rect = { ...rect, top: 376 };
		},
		contains: (other) => other === node || children.some((c) => c === other || c.contains?.(other)),
		closest: () => null
	};
	return node;
}

/** Runs SAMPLE against stubs: `target` is the finder, `under` what elementFromPoint returns. */
function runSample(target, under, { innerHeight = 800, vvHeight = innerHeight, rootStyle } = {}) {
	const names = ['target', 'window', 'document', 'innerWidth', 'innerHeight', 'scrollX', 'scrollY'];
	const root = { nodeType: 1 };
	const window = {
		visualViewport: { width: 412, height: vvHeight, offsetTop: 0 },
		getComputedStyle: (node) =>
			node === root
				? { scrollPaddingTop: 'auto', scrollPaddingBottom: 'auto', ...rootStyle }
				: { scrollPaddingTop: '', scrollPaddingBottom: '' }
	};
	const document = { documentElement: root, elementFromPoint: () => under };
	return new Function(...names, `return ${SAMPLE('target')}`)(target, window, document, 412, innerHeight, 0, 0);
}

describe('settled', () => {
	it('needs three samples that all hit the target and agree', () => {
		expect(settled([sample(), sample()])).toBe(false);
		expect(settled([sample(), sample(), sample()])).toBe(true);
		expect(settled([sample(), sample({ hit: false, at: 'p[role=alert]' }), sample()])).toBe(false);
	});

	it('ignores sub-pixel differences', () => {
		expect(settled([sample({ y: 300.2 }), sample({ y: 299.9 }), sample({ y: 300 })])).toBe(true);
	});

	it('treats a keyboard resizing the viewport as movement even when the box stays', () => {
		expect(settled([sample({ h: 800 }), sample({ h: 520 }), sample({ h: 520 })])).toBe(false);
		expect(layoutKey(sample({ h: 800 }))).not.toBe(layoutKey(sample({ h: 520 })));
	});
});

describe('readyToClick', () => {
	const at = { now: 1000, settleBy: 4000 };

	it('waits out the #401 keyboard: shown, then hidden again right after the alert', () => {
		// The alert appeared with the keyboard up (520 high); 300 ms later the keyboard went away (800) and the page moved.
		const seen = [sample({ y: 180, h: 520 }), sample({ y: 180, h: 520 }), sample({ y: 300, h: 800 })];
		expect(readyToClick(seen, at)).toBe(false);
		seen.push(sample({ y: 300, h: 800 }));
		expect(readyToClick(seen, at)).toBe(false);
		seen.push(sample({ y: 300, h: 800 }));
		expect(readyToClick(seen, at)).toBe(true);
	});

	it('never clicks while something else is over the target, however long it waited', () => {
		const covered = [sample(), sample(), sample({ hit: false, at: 'div.backdrop' })];
		expect(readyToClick(covered, { now: 9000, settleBy: 4000 })).toBe(false);
		expect(readyToClick([null], at)).toBe(false);
	});

	it('clicks a target that keeps moving in place once the settle time is over, when it is under the point', () => {
		const pulsing = [sample({ y: 300 }), sample({ y: 302 }), sample({ y: 300 })];
		expect(readyToClick(pulsing, at)).toBe(false);
		expect(readyToClick(pulsing, { now: 4000, settleBy: 4000 })).toBe(true);
	});
});

describe('describeElement', () => {
	it('names what has focus', () => {
		expect(describeElement(null)).toBe('nothing');
		expect(describeElement(el('body', { text: 'everything' }))).toBe('body');
		const label = { textContent: 'Password' };
		expect(describeElement(el('input', { attrs: { name: 'password', type: 'password' }, labels: [label] }))).toBe(
			'input[name=password][type=password] "Password"'
		);
		expect(describeElement(el('button', { id: 'go', attrs: { type: 'submit' }, text: '  Sign\n in ' }))).toBe(
			'button#go[type=submit] "Sign in"'
		);
		expect(describeElement(el('p', { attrs: { role: 'alert' }, text: 'x'.repeat(60) }))).toBe(
			`p[role=alert] "${'x'.repeat(40)}…"`
		);
	});

	it('runs from its source alone (it is sent to the page)', () => {
		const inPage = new Function(`return (${describeElement})`)();
		expect(inPage(el('h1', { text: 'Sign in' }))).toBe('h1 "Sign in"');
	});
});

describe('SAMPLE', () => {
	it('counts the field, or something inside it, under its centre as a hit', () => {
		const field = el('input', { attrs: { name: 'password' } });
		const s = runSample(field, field);
		expect(s.hit).toBe(true);
		expect(s.at).toBe(null);
		expect(s.box).toEqual({ x: 24, y: 300, w: 364, h: 48 });
		expect(field.scrolled).toBe(0);
	});

	it('counts a label of the field as a hit', () => {
		const field = el('input');
		const text = el('span');
		text.closest = () => ({ control: field });
		expect(runSample(field, text).hit).toBe(true);
	});

	it('names what covers the field', () => {
		const field = el('input');
		const s = runSample(field, el('p', { attrs: { role: 'alert' }, text: 'Wrong username or password.' }));
		expect(s.hit).toBe(false);
		expect(s.at).toBe('p[role=alert] "Wrong username or password."');
	});

	it('scrolls the field into view only when it is not fully in view (the keyboard shrank the viewport)', () => {
		const field = el('input', { rect: { left: 24, top: 600, width: 364, height: 48 } });
		const s = runSample(field, field, { innerHeight: 800, vvHeight: 520 });
		expect(field.scrolled).toBe(1);
		expect(s.box.y).toBe(376);
		expect(s.view.vh).toBe(520);
	});

	it('scrolls a target behind the fixed bottom bar (the root scroll padding) though it is inside the viewport', () => {
		// A switch at 700-748 on an 800 px phone, under a bottom bar the root's scroll-padding-bottom (96 px) reserves.
		const field = el('input', { rect: { left: 24, top: 700, width: 364, height: 48 } });
		const s = runSample(field, field, { rootStyle: { scrollPaddingBottom: '96px' } });
		expect(field.scrolled).toBe(1);
		expect(s.box.y).toBe(376);
		const clear = el('input', { rect: { left: 24, top: 600, width: 364, height: 48 } });
		runSample(clear, clear, { rootStyle: { scrollPaddingBottom: '96px' } });
		expect(clear.scrolled).toBe(0);
	});

	it('is null while the target is absent', () => {
		expect(runSample(null, null)).toBe(null);
	});
});

describe('failure messages', () => {
	it('say what had focus and that the field moved under the click', () => {
		const msg = focusFailure(
			'the Password field',
			{ clicked: sample({ y: 180, h: 520 }), now: sample({ y: 300, h: 800 }), active: 'body', hasFocus: true },
			5000
		);
		expect(msg).toMatch(/^timeout \(5000 ms\) waiting for the Password field to be focused/);
		expect(msg).toContain('focus is on body');
		expect(msg).toContain('it moved since the click: box 24,180 364x48 → 24,300 364x48');
		expect(msg).toContain('viewport 412x520');
		expect(msg).toContain('the field is under its centre');
	});

	it('say when the field is covered, gone, or the page has no focus', () => {
		expect(
			focusFailure(
				'f',
				{ clicked: sample(), now: sample({ hit: false, at: 'div.sheet' }), active: 'button "Sign in"' },
				5000
			)
		).toContain('div.sheet is over its centre');
		expect(focusFailure('f', { clicked: sample(), now: null, active: 'body', hasFocus: false }, 5000)).toMatch(
			/focus is on body \(the page itself has no focus\); the field is gone/
		);
	});

	it('keep the timeout wording the step recovery reads', () => {
		expect(clickFailure('the button', null, 15000, 'socket closed')).toBe(
			'timeout (15000 ms) waiting for an element to click: the button: socket closed'
		);
		expect(clickFailure('the button', sample({ hit: false, at: 'div.backdrop' }), 15000)).toMatch(
			/^timeout \(15000 ms\) waiting for the button to be clickable: div.backdrop is over its centre/
		);
	});
});
