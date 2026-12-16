// What the driver looks for in the page (#37, #594): JS expressions, as strings, that DevTools evaluates in the page
// to an element or null. Found by what a person sees (names, roles), never by layout. Pure: finders.test.mjs runs
// them in jsdom. find.radio and find.switch also run against the real InlineChoice and SwitchRow in the web app's
// apps/web/src/lib/ui/e2eFinders.dom.test.ts, which imports this file (its parameters carry JSDoc types for that
// project's type check).
import { jsLiteral } from './jsLiteral.mjs';

const J = (/** @type {string} */ s) => jsLiteral(s);

/**
 * The visible bottom bar (#356): the five places Study, Read, Dictionary, Progress, Community, or four and More when
 * the person pinned more. The desktop top bar's places are another `nav` named Main, hidden on a phone.
 */
export const NAV = "[...document.querySelectorAll('nav[aria-label=Main]')].find((n) => n.getClientRects().length > 0)";

/** The bottom bar's link named `label` (a place, or a pinned section). */
export const barLink = (/** @type {string} */ label) => find.named(label, 'nav[aria-label=Main] a');

/** The logo in the top bar: it goes Home (Home is not in the bar since #356). */
export const LOGO =
	'[...document.querySelectorAll(\'header a[href="/"], [role=banner] a[href="/"]\')].find((x) => x.getClientRects().length > 0)';

/** The workspace sheet's row for `label` (the flag in the top bar opens it on a phone, #356). */
export const workspaceRow = (/** @type {string} */ label) =>
	find.named(label, '[role=dialog] button, dialog[open] button');

/** JS expressions (strings) that evaluate to an element or null; the visible one whose name starts with `label`. */
export const find = {
	/** A button, link or role=button/link/menuitem/tab by accessible name (aria-label, else text), prefix match. */
	named: (
		/** @type {string} */ label,
		scope = 'button, a, [role=button], [role=link], [role=menuitem], [role=menuitemradio], [role=tab], summary'
	) =>
		`[...document.querySelectorAll(${J(scope)})].find((x) => ((x.getAttribute('aria-label') || x.textContent || '').trim().startsWith(${J(label)})) && !x.disabled && x.getAttribute('aria-disabled') !== 'true' && x.getClientRects().length > 0)`,
	/** The first visible match of a CSS selector. */
	css: (/** @type {string} */ sel) =>
		`[...document.querySelectorAll(${J(sel)})].find((x) => x.getClientRects().length > 0)`,
	/** An input/textarea by its accessible name (label text or aria-label), prefix match. */
	field: (/** @type {string} */ label) =>
		`[...document.querySelectorAll('input, textarea')].find((x) => x.getClientRects().length > 0 && ((x.getAttribute('aria-label') || [...(x.labels || [])].map((l) => l.textContent).join(' ') || x.placeholder || '').trim().startsWith(${J(label)})))`,
	/**
	 * The option `option` of a radio group named `group` (the library's InlineChoice: `button[role=radio]` in a
	 * `role=radiogroup` named by aria-labelledby or aria-label). Exact names: "Light" is not "Light (default)".
	 */
	radio: (/** @type {string} */ group, /** @type {string} */ option) =>
		`(() => { const g = [...document.querySelectorAll('[role=radiogroup]')].find((x) => x.getClientRects().length > 0 && ((x.getAttribute('aria-labelledby') || '').split(/\\s+/).map((id) => document.getElementById(id)?.textContent || '').join(' ') || x.getAttribute('aria-label') || '').trim() === ${J(group)}); return g ? [...g.querySelectorAll('[role=radio]')].find((r) => r.textContent.trim() === ${J(option)}) || null : null; })()`,
	/**
	 * A switch (the library's SwitchRow: `button[role=switch]`, its name the `.label` span, a count beside it) by
	 * exact name, in `scope`. Disabled ones count too: a switch is disabled while its setting loads, and the last
	 * chosen card kind of the study sheet stays disabled (locked) on purpose; aria-checked says its state.
	 */
	switch: (/** @type {string} */ label, scope = '[role=switch]') =>
		`[...document.querySelectorAll(${J(scope)})].find((x) => x.getClientRects().length > 0 && ((x.querySelector('.label') || x).textContent || '').trim() === ${J(label)})`,
	/** An element carrying a dialog role whose name or text starts with `label`. */
	dialog: (/** @type {string} */ label) =>
		`[...document.querySelectorAll('[role=dialog], dialog[open]')].find((x) => x.getClientRects().length > 0 && ((x.getAttribute('aria-label') || '') + ' ' + x.textContent).includes(${J(label)}))`
};
