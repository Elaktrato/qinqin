// Derived tokens (docs/contracts/themes/README.md, "Derived tokens"): one
// rule for the server, the web and Android; never stored in a theme file.

import { MIN_GRAPH, MIN_TEXT, onAccent, ratio } from './contrast';
import type { Derived, Theme } from './types';

/** withAlpha: `#rrggbb` plus the two hex digits of floor((p*255 + 50) / 100). */
export function withAlpha(color: string, p: number): string {
	return (
		color +
		Math.floor((p * 255 + 50) / 100)
			.toString(16)
			.padStart(2, '0')
	);
}

/**
 * hue: `color` with its largest and smallest channel kept (HSL saturation and
 * lightness stay) and its spread put on hue `deg`; channels round half up.
 */
export function hue(color: string, deg: number): string {
	const ch = [1, 3, 5].map((i) => parseInt(color.slice(i, i + 2), 16));
	const max = Math.max(...ch);
	const min = Math.min(...ch);
	const h = deg / 60;
	const x = min + Math.floor((max - min) * (1 - Math.abs((h % 2) - 1)) + 0.5);
	const rgb = [
		[max, x, min],
		[x, max, min],
		[min, max, x],
		[min, x, max],
		[x, min, max],
		[max, min, x]
	][Math.floor(h) % 6];
	return '#' + rgb.map((v) => v.toString(16).padStart(2, '0')).join('');
}

/** mix: each channel of `a` moved toward `b` by p percent, a + floor(((b − a)·p + 50) / 100) (half up both ways). */
export function mix(a: string, b: string, p: number): string {
	return (
		'#' +
		[1, 3, 5]
			.map((i) => {
				const x = parseInt(a.slice(i, i + 2), 16);
				const y = parseInt(b.slice(i, i + 2), 16);
				return (x + Math.floor(((y - x) * p + 50) / 100)).toString(16).padStart(2, '0');
			})
			.join('')
	);
}

/** The validated chart series (design §6), by scheme: never themed. */
export const CHART_SERIES: Readonly<Record<Theme['scheme'], readonly string[]>> = {
	light: ['#0077b3', '#f47230', '#00b894', '#f2a600'],
	dark: ['#338ced', '#e76624', '#00a888', '#d28e05']
};

/**
 * hairOf: alpha(line, 55) when line reaches 7:1 on panel (the high-contrast
 * themes keep strong lines), else alpha(line, 41) on a light theme and
 * alpha(muted, 16) on a dark one.
 */
function hairOf(theme: Theme): string {
	const c = theme.colors;
	if (ratio(c.line, c.panel) >= 7) return withAlpha(c.line, 55);
	return theme.scheme === 'light' ? withAlpha(c.line, 41) : withAlpha(c.muted, 16);
}

/**
 * floatEdgeOf: the 1px outline of a floating layer (menu, popup, sheet, dialog, toast). On a light theme `hair`
 * (the float shadow sets the layer apart); on a dark theme, where a shadow does not show, `line` when it reaches
 * 3:1 on panel, raised and chrome, else the first mix(panel, text, p) for p = 5, 10, .., 100 that does, else text.
 */
function floatEdgeOf(theme: Theme, hair: string): string {
	const c = theme.colors;
	if (theme.scheme === 'light') return hair;
	const ok = (color: string): boolean => [c.panel, c.raised, c.chrome].every((s) => ratio(color, s) >= MIN_GRAPH);
	if (ok(c.line)) return c.line;
	for (let p = 5; p <= 100; p += 5) {
		const m = mix(c.panel, c.text, p);
		if (ok(m)) return m;
	}
	return c.text;
}

/** masteredOf: the accent mixed toward text (65 % light, 90 % dark); text when that is below 3:1 on panel. */
function masteredOf(theme: Theme, accent: string): string {
	const m = mix(accent, theme.colors.text, theme.scheme === 'light' ? 65 : 90);
	return ratio(m, theme.colors.panel) >= MIN_GRAPH ? m : theme.colors.text;
}

/** accentChoices: accents at least 3:1 on panel, in file order; never empty. */
export function accentChoices(theme: Theme): string[] {
	const out = Object.entries(theme.accents)
		.filter(([, color]) => ratio(color, theme.colors.panel) >= MIN_GRAPH)
		.map(([key]) => key);
	return out.length > 0 ? out : [theme.defaultAccent];
}

/** derive: the derived tokens of `theme` with the requested accent (null or not offered = the default). */
export function derive(theme: Theme, accent: string | null): Derived {
	const choices = accentChoices(theme);
	const accentKey = accent !== null && choices.includes(accent) ? accent : theme.defaultAccent;
	const c = theme.colors;
	const acc = theme.accents[accentKey];
	const tints = {
		'14': withAlpha(acc, 14),
		'32': withAlpha(acc, 32),
		'58': withAlpha(acc, 58),
		'100': withAlpha(acc, 100)
	};
	const hair = hairOf(theme);
	const readable = (color: string): string => (ratio(color, c.panel) >= MIN_TEXT ? color : c.text);
	return {
		accentKey,
		accent: acc,
		onAccent: onAccent(c.chrome, acc),
		hair,
		accentTints: tints,
		primaryWash: tints['14'],
		selectedWash: tints['14'],
		stages: {
			none: hair,
			new: tints['14'],
			learning: tints['32'],
			young: tints['58'],
			mature: tints['100'],
			mastered: masteredOf(theme, acc)
		},
		charts: [...CHART_SERIES[theme.scheme]],
		readingAccent: ratio(acc, c.panel) >= MIN_TEXT ? acc : c.text,
		readableBad: ratio(c.bad, c.panel) >= MIN_TEXT ? c.bad : c.text,
		readableMuted: ratio(c.muted, c.panel) >= MIN_TEXT ? c.muted : c.text,
		readableGrades: {
			again: readable(c.gradeAgain),
			hard: readable(c.gradeHard),
			good: readable(c.gradeGood),
			easy: readable(c.gradeEasy)
		},
		focusRing: [c.panel, c.raised, c.chrome].every((s) => ratio(acc, s) >= MIN_GRAPH) ? acc : c.text,
		floatEdge: floatEdgeOf(theme, hair),
		highlightWash: withAlpha(c.warn, 24),
		highlights: { yellow: c.warn, green: hue(c.warn, 135), blue: hue(c.warn, 225), pink: hue(c.warn, 330) },
		wordMarks: {
			new: { color: acc, style: 'solid' },
			learning: { color: c.warn, style: 'dotted' }
		},
		correctionMarks: {
			mistake: { color: c.gradeAgain, style: 'wavy' },
			suggestion: { color: c.gradeEasy, style: 'dotted' }
		},
		accentChoices: choices
	};
}

/** The CSS custom properties a theme sets on :root (README table). */
export const TOKEN_NAMES = [
	'--chrome',
	'--panel',
	'--raised',
	'--line',
	'--text',
	'--muted',
	'--good',
	'--warn',
	'--bad',
	'--grade-again',
	'--grade-hard',
	'--grade-good',
	'--grade-easy',
	'--accent',
	'--on-accent',
	'--hair',
	'--reading-accent',
	'--readable-bad',
	'--readable-muted',
	'--readable-grade-again',
	'--readable-grade-hard',
	'--readable-grade-good',
	'--readable-grade-easy',
	'--focus-colour',
	'--float-edge',
	'--accent-14',
	'--accent-32',
	'--accent-58',
	'--accent-100',
	'--primary-wash',
	'--selected-wash',
	'--highlight-wash',
	'--highlight-yellow',
	'--highlight-green',
	'--highlight-blue',
	'--highlight-pink',
	'--stage-none',
	'--stage-new',
	'--stage-learning',
	'--stage-young',
	'--stage-mature',
	'--stage-mastered',
	'--chart-1',
	'--chart-2',
	'--chart-3',
	'--chart-4'
] as const;
export type TokenName = (typeof TOKEN_NAMES)[number];

/** cssVariables: every property of TOKEN_NAMES for one theme and its derived tokens. */
export function cssVariables(theme: Theme, d: Derived): Record<TokenName, string> {
	const c = theme.colors;
	return {
		'--chrome': c.chrome,
		'--panel': c.panel,
		'--raised': c.raised,
		'--line': c.line,
		'--text': c.text,
		'--muted': c.muted,
		'--good': c.good,
		'--warn': c.warn,
		'--bad': c.bad,
		'--grade-again': c.gradeAgain,
		'--grade-hard': c.gradeHard,
		'--grade-good': c.gradeGood,
		'--grade-easy': c.gradeEasy,
		'--accent': d.accent,
		'--on-accent': d.onAccent,
		'--hair': d.hair,
		'--reading-accent': d.readingAccent,
		'--readable-bad': d.readableBad,
		'--readable-muted': d.readableMuted,
		'--readable-grade-again': d.readableGrades.again,
		'--readable-grade-hard': d.readableGrades.hard,
		'--readable-grade-good': d.readableGrades.good,
		'--readable-grade-easy': d.readableGrades.easy,
		'--focus-colour': d.focusRing,
		'--float-edge': d.floatEdge,
		'--accent-14': d.accentTints['14'],
		'--accent-32': d.accentTints['32'],
		'--accent-58': d.accentTints['58'],
		'--accent-100': d.accentTints['100'],
		'--primary-wash': d.primaryWash,
		'--selected-wash': d.selectedWash,
		'--highlight-wash': d.highlightWash,
		'--highlight-yellow': d.highlights.yellow,
		'--highlight-green': d.highlights.green,
		'--highlight-blue': d.highlights.blue,
		'--highlight-pink': d.highlights.pink,
		'--stage-none': d.stages.none,
		'--stage-new': d.stages.new,
		'--stage-learning': d.stages.learning,
		'--stage-young': d.stages.young,
		'--stage-mature': d.stages.mature,
		'--stage-mastered': d.stages.mastered,
		'--chart-1': d.charts[0],
		'--chart-2': d.charts[1],
		'--chart-3': d.charts[2],
		'--chart-4': d.charts[3]
	};
}
