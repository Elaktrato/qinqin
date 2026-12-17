// A click that waits for the page to hold still (#445). On #401 the core suite clicked the sign-in page's Password
// field right after the wrong-password alert, while the emulator's keyboard was still showing and hiding again
// (logcat: shown 36.37, hidden 36.71, the click at about 36.8). Each change resizes the WebView, so the page moved
// under a click that had measured the field a moment before: the click focused nothing and `focusField` waited 5 s.
//
// The driver now samples the target and the viewport until both stay the same for a few samples and the target
// itself is what sits under the point it will click (not an alert, an overlay or the form around it), and when a field
// still does not take focus it says what had focus and what was under the click.
//
// SAMPLE and describeElement run in the page; settled(), readyToClick() and focusFailure() are pure (settle.test.mjs).

/** Samples taken this far apart (ms) … */
export const SETTLE_INTERVAL = 100;
/** … that must agree, the last one included: the layout held still for (SETTLE_SAMPLES - 1) intervals. */
export const SETTLE_SAMPLES = 3;
/** A target that keeps moving in place (an animation of its own) is clicked after this long (ms) once it is hit. */
export const SETTLE_MAX = 3000;

/**
 * describeElement: a short readable name for an element, run in the page (`(${describeElement})(el)`): its tag, id,
 * name, type and role, then its accessible name or text. Self-contained: it is sent as source.
 */
export function describeElement(el) {
	if (!el) return 'nothing';
	if (el.nodeType !== 1) return String(el.nodeName || 'a node').toLowerCase();
	const tag = String(el.tagName || '').toLowerCase();
	if (tag === 'body' || tag === 'html') return tag;
	const attr = (n) => (el.getAttribute ? el.getAttribute(n) : null);
	let out = tag;
	if (el.id) out += `#${el.id}`;
	for (const n of ['name', 'type', 'role']) {
		const v = attr(n);
		if (v) out += `[${n}=${v}]`;
	}
	const label = (
		attr('aria-label') ||
		[...(el.labels || [])].map((l) => l.textContent).join(' ') ||
		el.textContent ||
		''
	)
		.replace(/\s+/g, ' ')
		.trim();
	if (label) out += ` "${label.length > 40 ? `${label.slice(0, 40)}…` : label}"`;
	return out;
}

/**
 * SAMPLE(finder): an expression for Runtime.evaluate. Null while the target is absent; else its box, the viewport
 * (layout and visual: the keyboard resizes both), whether the target is under its own centre (`hit`: the element
 * there is the target, inside it, or a label of it) and, when not, what is there (`at`). It scrolls the target to the
 * middle only when it is not fully in view, so a target in view is not moved by the sampling itself. The root's
 * scroll padding counts as out of view: on a phone the fixed bottom bar covers the last `scroll-padding-bottom` px
 * (app.css), and scrollIntoView honours it, so a switch behind the bar is scrolled clear of it.
 */
export const SAMPLE = (finder) => `(() => {
	const el = ${finder};
	if (!el) return null;
	const vv = window.visualViewport;
	const vw = Math.min(innerWidth, vv ? vv.width : innerWidth);
	const vh = Math.min(innerHeight, vv ? vv.height : innerHeight);
	const root = document.documentElement;
	const css = root && window.getComputedStyle ? window.getComputedStyle(root) : null;
	const pad = (v) => {
		const n = parseFloat(css ? css[v] : '');
		return n > 0 ? n : 0;
	};
	const top = pad('scrollPaddingTop');
	const bottom = vh - pad('scrollPaddingBottom');
	let r = el.getBoundingClientRect();
	if (r.top < top || r.left < 0 || r.bottom > bottom || r.right > vw) {
		el.scrollIntoView({ block: 'center', inline: 'center' });
		r = el.getBoundingClientRect();
	}
	const x = r.left + r.width / 2;
	const y = r.top + r.height / 2;
	const at = document.elementFromPoint(x, y);
	const label = at && at.closest ? at.closest('label') : null;
	const hit = !!at && (at === el || el.contains(at) || (!!label && label.control === el));
	return {
		box: { x: r.left, y: r.top, w: r.width, h: r.height },
		view: { w: innerWidth, h: innerHeight, vw: vv ? vv.width : null, vh: vv ? vv.height : null, top: vv ? vv.offsetTop : null, sx: scrollX, sy: scrollY },
		hit,
		at: hit ? null : (${describeElement})(at)
	};
})()`;

const round = (n) => (typeof n === 'number' ? Math.round(n) : n);

/** The part of a sample that must not change while the page holds still (whole CSS px). */
export function layoutKey(s) {
	if (!s) return null;
	const { box, view } = s;
	return JSON.stringify(
		[box.x, box.y, box.w, box.h, view.w, view.h, view.vw, view.vh, view.top, view.sx, view.sy].map(round)
	);
}

/** settled: the last `n` samples exist, all hit the target, and agree on the box and the viewport. */
export function settled(samples, n = SETTLE_SAMPLES) {
	if (samples.length < n) return false;
	const last = samples.slice(-n);
	if (last.some((s) => !s || !s.hit)) return false;
	const key = layoutKey(last[0]);
	return last.every((s) => layoutKey(s) === key);
}

/**
 * readyToClick: the page held still with the target under its centre; or, once `settleBy` has passed, the target is
 * at least under its centre now (it moves in place). Never while something else is under the point.
 */
export function readyToClick(samples, { now, settleBy, n = SETTLE_SAMPLES }) {
	const last = samples[samples.length - 1];
	if (!last || !last.hit) return false;
	return settled(samples, n) || now >= settleBy;
}

const box = (b) => (b ? `${Math.round(b.x)},${Math.round(b.y)} ${Math.round(b.w)}x${Math.round(b.h)}` : 'none');
const view = (v) =>
	v ? `${round(v.w)}x${round(v.h)} (visual ${round(v.vw)}x${round(v.vh)}, scroll ${round(v.sy)})` : 'unknown';

/** clickFailure: why a click never happened — the target stayed absent, or something else stayed over it. */
export function clickFailure(what, last, timeout, error) {
	if (!last) return `timeout (${timeout} ms) waiting for an element to click: ${what}${error ? `: ${error}` : ''}`;
	return `timeout (${timeout} ms) waiting for ${what} to be clickable: ${last.at ? `${last.at} is over its centre` : 'it kept moving'}; box ${box(last.box)}, viewport ${view(last.view)}`;
}

/**
 * focusFailure: what the driver knows when a clicked field did not take focus — what has focus, what is under the
 * point it clicked now, and whether the field or the viewport moved since the click.
 */
export function focusFailure(what, { clicked, now, active, hasFocus }, timeout) {
	const parts = [
		`timeout (${timeout} ms) waiting for ${what} to be focused`,
		`focus is on ${active || 'nothing'}${hasFocus === false ? ' (the page itself has no focus)' : ''}`
	];
	if (!now) parts.push('the field is gone');
	else {
		if (clicked && layoutKey(clicked) !== layoutKey(now))
			parts.push(
				`it moved since the click: box ${box(clicked.box)} → ${box(now.box)}, viewport ${view(clicked.view)} → ${view(now.view)}`
			);
		else parts.push(`box ${box(now.box)}, viewport ${view(now.view)}`);
		parts.push(now.hit ? 'the field is under its centre' : `${now.at} is over its centre`);
	}
	return parts.join('; ');
}
