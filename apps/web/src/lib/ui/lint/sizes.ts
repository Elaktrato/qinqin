// The size rules (#404): a literal font size, corner radius or spacing value bypasses the tokens (#354:
// `--font-size-*`, `--radius*`, `--space-*`), so a theme pack and the person's corner and spacing settings cannot
// reach it. Scanned: a `.css` file whole, a `.svelte` file's `<style>` blocks (comments skipped). Inline `style`
// attributes are not scanned (most are computed positions, not sizes).
//
//   font-size — `font-size` (or a `font` shorthand) with a length and no `var(…)`, or an absolute keyword
//               (`small`, `x-large`, …). The parent's size (`1em`, `100%`) and relative keywords are fine.
//   radius    — `border-radius` and its longhands with a non-zero length and no `var(…)`. A circle (`50%`, `100%`)
//               or a pill (999px or more) is a shape, not a size.
//   spacing   — `padding*`, `margin*`, `gap`, `row-gap`, `column-gap` with a non-zero length and no `var(…)`.
//               `0` and `auto` are fine; a sum with a token (`calc(var(--space-2) + 1px)`) is token-based.
//
// The walk (sizes.test.ts) counts the findings per file against the baseline sizes.json, which may only go down;
// sizes.justified.json holds the exceptions with their reasons (#369 reviews them).

export type SizeRule = 'font-size' | 'radius' | 'spacing';
export const SIZE_RULES: readonly SizeRule[] = ['font-size', 'radius', 'spacing'];

export interface SizeFinding {
	rule: SizeRule;
	line: number;
	text: string;
}

/** Blank a span, keeping its newlines so offsets and lines stay true. */
const blank = (s: string): string => s.replace(/[^\n]/g, ' ');

/** The source with everything outside the style blocks (and every comment) blanked out. */
function styleOnly(src: string, kind: 'svelte' | 'css'): string {
	let out = src;
	if (kind === 'svelte') {
		const keep: [number, number][] = [];
		const re = /<style[^>]*>([\s\S]*?)<\/style>/g;
		for (let m = re.exec(src); m; m = re.exec(src)) {
			const start = m.index + m[0].indexOf('>') + 1;
			keep.push([start, start + m[1].length]);
		}
		let next = '';
		let at = 0;
		for (const [a, b] of keep) {
			next += blank(src.slice(at, a)) + src.slice(a, b);
			at = b;
		}
		out = next + blank(src.slice(at));
	}
	return out.replace(/\/\*[\s\S]*?\*\//g, blank);
}

const LENGTH = /(?:^|[^\w.#-])-?(\d*\.?\d+)(px|rem|em|ch|ex|vh|vw|vmin|vmax|svh|dvh|lvh|pt|cm|mm|in|%)(?![\w-])/g;
const ABSOLUTE_KEYWORDS = /^(xx-small|x-small|small|medium|large|x-large|xx-large|xxx-large)$/;

/** The non-zero lengths of a value, as [number, unit]. */
function lengths(value: string): [number, string][] {
	const out: [number, string][] = [];
	LENGTH.lastIndex = 0;
	for (let m = LENGTH.exec(value); m; m = LENGTH.exec(value)) {
		const n = Number(m[1]);
		if (n !== 0) out.push([n, m[2]]);
	}
	return out;
}

function literal(rule: SizeRule, value: string): boolean {
	const v = value
		.replace(/!important/i, '')
		.trim()
		.toLowerCase();
	if (v.includes('var(')) return false;
	if (rule === 'font-size') {
		if (ABSOLUTE_KEYWORDS.test(v)) return true;
		if (v === '1em' || v === '100%') return false;
		return lengths(v).length > 0;
	}
	if (rule === 'radius') {
		return lengths(v).some(([n, unit]) => !((unit === '%' && n >= 50) || (unit === 'px' && n >= 999)));
	}
	return lengths(v).length > 0;
}

function ruleOf(prop: string): SizeRule | null {
	if (prop === 'font-size' || prop === 'font') return 'font-size';
	if (/^border(-(top|bottom|start|end)-(left|right|start|end))?-radius$/.test(prop)) return 'radius';
	if (/^(padding|margin)(-(top|right|bottom|left|inline|block)(-(start|end))?)?$/.test(prop)) return 'spacing';
	if (prop === 'gap' || prop === 'row-gap' || prop === 'column-gap') return 'spacing';
	return null;
}

/** sizeFindings: every literal font size, radius and spacing declaration in a file. */
export function sizeFindings(src: string, kind: 'svelte' | 'css'): SizeFinding[] {
	const style = styleOnly(src, kind);
	const out: SizeFinding[] = [];
	// Innermost blocks: a rule inside @media is found on its own.
	const block = /\{([^{}]*)\}/g;
	for (let m = block.exec(style); m; m = block.exec(style)) {
		const bodyStart = m.index + 1;
		let at = 0;
		for (const decl of m[1].split(';')) {
			const offset = bodyStart + at;
			at += decl.length + 1;
			const colon = decl.indexOf(':');
			if (colon < 0) continue;
			const prop = decl.slice(0, colon).trim().toLowerCase();
			const value = decl.slice(colon + 1).trim();
			const rule = ruleOf(prop);
			if (!rule || !value || !literal(rule, value)) continue;
			const lead = decl.length - decl.trimStart().length;
			const line = style.slice(0, offset + lead).split('\n').length;
			out.push({ rule, line, text: `${prop}: ${value}` });
		}
	}
	return out;
}

/**
 * lowerBaseline: the baseline after a clean-up — each file's count lowered to the current one, a clean file dropped.
 * It never raises a count or adds a file: a rise stays a failure until the value uses a token or is justified.
 */
export function lowerBaseline(
	baseline: Readonly<Record<string, number>>,
	current: Readonly<Record<string, number>>
): Record<string, number> {
	const out: Record<string, number> = {};
	for (const [file, count] of Object.entries(baseline)) {
		const now = Math.min(count, current[file] ?? 0);
		if (now > 0) out[file] = now;
	}
	return out;
}
