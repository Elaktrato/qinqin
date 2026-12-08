import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/derive.json';
import { cssVariables, derive, mix, withAlpha, TOKEN_NAMES } from './derive';
import type { Theme } from './types';

describe('docs/contracts/themes/derive.json', () => {
	it.each(fixture.alpha)('alpha $p% = $hex', ({ p, hex }) => {
		expect(withAlpha('#000000', p)).toBe(`#000000${hex}`);
	});

	it('has the cases', () => {
		expect(fixture.cases.length).toBeGreaterThanOrEqual(8);
	});

	it.each(fixture.cases)('$name', ({ theme, accent, expect: want }) => {
		expect(derive(theme as unknown as Theme, accent)).toEqual(want);
	});
});

describe('cssVariables', () => {
	const mocha = fixture.cases[0].theme as unknown as Theme;
	const vars = cssVariables(mocha, derive(mocha, 'mauve'));

	it('sets exactly the properties of the README table', () => {
		expect(Object.keys(vars).sort()).toEqual([...TOKEN_NAMES].sort());
		expect(TOKEN_NAMES).toHaveLength(46);
	});

	it('maps theme colours, grades and derived tokens', () => {
		expect(vars['--panel']).toBe('#1e1e2e');
		expect(vars['--grade-again']).toBe('#f38ba8');
		expect(vars['--accent']).toBe('#cba6f7');
		expect(vars['--on-accent']).toBe('#11111b');
		// Dark: hair = alpha(muted, 16).
		expect(vars['--hair']).toBe('#a6adc829');
		expect(vars['--accent-58']).toBe('#cba6f794');
		// Dark: line is below 3:1, so the float edge is mix(panel, text, 55), the first step at 3:1 on all three surfaces.
		expect(vars['--float-edge']).toBe('#7e839b');
		expect(vars['--stage-none']).toBe('#a6adc829');
		expect(vars['--stage-new']).toBe('#cba6f724');
		expect(vars['--stage-learning']).toBe('#cba6f752');
		expect(vars['--stage-young']).toBe('#cba6f794');
		expect(vars['--stage-mature']).toBe('#cba6f7ff');
		// Dark: Mastered = mix(accent, text, 90).
		expect(vars['--stage-mastered']).toBe('#cdd1f4');
		expect([vars['--chart-1'], vars['--chart-2'], vars['--chart-3'], vars['--chart-4']]).toEqual([
			'#338ced',
			'#e76624',
			'#00a888',
			'#d28e05'
		]);
		expect(vars['--highlight-wash']).toBe('#f9e2af3d');
		expect(vars['--reading-accent']).toBe('#cba6f7');
		expect(vars['--readable-bad']).toBe('#f38ba8');
		expect(vars['--readable-muted']).toBe('#a6adc8');
		expect(vars['--readable-grade-again']).toBe('#f38ba8');
		expect(vars['--readable-grade-hard']).toBe('#fab387');
		expect(vars['--readable-grade-good']).toBe('#a6e3a1');
		expect(vars['--readable-grade-easy']).toBe('#89b4fa');
	});
});

describe('mix', () => {
	it('moves each channel toward the second colour, half up in both directions', () => {
		expect(mix('#000000', '#ffffff', 50)).toBe('#808080');
		expect(mix('#ffffff', '#000000', 50)).toBe('#808080');
		expect(mix('#0077b3', '#201533', 65)).toBe('#153760');
		expect(mix('#0ce6f2', '#ffffff', 90)).toBe('#e7fdfe');
		expect(mix('#123456', '#abcdef', 0)).toBe('#123456');
		expect(mix('#123456', '#abcdef', 100)).toBe('#abcdef');
	});
});
