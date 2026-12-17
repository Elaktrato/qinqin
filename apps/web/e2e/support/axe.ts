// The axe audit the accessibility specs share (#369): axe.spec.ts audits every route as it loads, axe-states.spec.ts
// the states a page load never shows (a card's answer side, the lookup popup, dialogs, menus, sheets). Every finding
// fails, whatever axe calls its impact: the WCAG 2.0/2.1/2.2 A and AA rules, axe's best practices (heading order,
// unique landmarks) and label-in-name (WCAG 2.5.3), which axe still marks experimental and so does not run unasked.

import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import AxeBuilder from '@axe-core/playwright';
import type { Frame, Page } from '@playwright/test';
import type { AxeResults } from 'axe-core';

/** The WCAG levels and axe's best practices. */
export const AXE_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa', 'best-practice'];

/** Rules axe leaves out of its tags (experimental) that the audit runs too. */
const EXTRA_RULES = ['label-content-name-mismatch'];

/** One line per violation: where, the impact, the rule and the first nodes. */
export type AxeFinding = string;

/** One line per violation of a run. */
function lines(where: string, violations: AxeResults['violations']): AxeFinding[] {
	return violations.map(
		(v) =>
			`${where} [${v.impact}] ${v.id}: ${v.nodes
				.slice(0, 4)
				.map((n) => n.target.join(' '))
				.join(' | ')}${v.nodes.length > 4 ? ` (+${v.nodes.length - 4})` : ''}`
	);
}

/** axeFindings audits the page as it is now (or the part `include` selects) and lists every violation. */
export async function axeFindings(page: Page, where: string, include?: string): Promise<AxeFinding[]> {
	let builder = new AxeBuilder({ page }).withTags(AXE_TAGS);
	if (include) builder = builder.include(include);
	const tagged = await builder.analyze();
	// One axe run at a time on a page: the extra rules after the tagged ones.
	const extra = await (include ? new AxeBuilder({ page }).include(include) : new AxeBuilder({ page }))
		.withRules(EXTRA_RULES)
		.analyze();
	return lines(where, [...tagged.violations, ...extra.violations]);
}

/** axe-core's own script, for a frame AxeBuilder cannot reach (one inside a closed shadow root). */
const AXE_SOURCE = readFileSync(createRequire(import.meta.url).resolve('axe-core/axe.min.js'), 'utf8');

/** axeFrameFindings audits one frame on its own (the browser add-on's lookup frame), with the same rules. */
export async function axeFrameFindings(frame: Frame, where: string): Promise<AxeFinding[]> {
	await frame.evaluate(AXE_SOURCE);
	const run = (options: object) =>
		frame.evaluate(
			(o) =>
				(window as unknown as { axe: { run: (c: Document, o: object) => Promise<AxeResults> } }).axe.run(
					document,
					o
				),
			options
		);
	const tagged = await run({ runOnly: { type: 'tag', values: AXE_TAGS } });
	const extra = await run({ runOnly: { type: 'rule', values: EXTRA_RULES } });
	// A frame that is not there yet, or empty, passes nothing: that is no audit.
	if (tagged.passes.length === 0) return [`${where} [critical] nothing-audited: axe found no content`];
	return lines(where, [...tagged.violations, ...extra.violations]);
}
