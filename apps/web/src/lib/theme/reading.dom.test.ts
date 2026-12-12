// The reading settings (#234) on :root: sizes, spacing and the Latin face as
// custom properties, kept per device for the first paint (app.html).
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/appearance.json';
import { installedFaces } from '#lib/fonts/hanzi.ts';
import { parseAppearance } from './appearance';
import {
	LAST_READING_KEY,
	UI_FONT_STACK,
	applyReading,
	latinStack,
	loadLastReading,
	readingVars,
	saveLastReading,
	type ReadingVars
} from './reading';

const root = document.documentElement;
afterEach(() => root.removeAttribute('style'));

function memoryStorage(): Storage {
	const m = new Map<string, string>();
	return {
		get length() {
			return m.size;
		},
		clear: () => m.clear(),
		getItem: (k) => (m.has(k) ? (m.get(k) as string) : null),
		key: (i) => [...m.keys()][i] ?? null,
		removeItem: (k) => void m.delete(k),
		setItem: (k, v) => void m.set(k, String(v))
	};
}

const none = installedFaces([]);

describe('readingVars', () => {
	it('the defaults change nothing: scales 1, spacing 0em, the interface font', () => {
		expect(readingVars(parseAppearance(null), none)).toEqual({
			'--ui-scale': '1',
			'--study-scale': '1',
			'--line-scale': '1',
			'--reading-letter-spacing': '0em',
			'--reading-word-spacing': '0em',
			'--body-line': null,
			'--font-ui': null
		});
	});

	it('follows the contract adjustments', () => {
		const a = parseAppearance(fixture.row);
		const v = readingVars(a, none);
		expect(v['--ui-scale']).toBe(String(a.uiSize / 100));
		expect(v['--study-scale']).toBe(String(a.studySize / 100));
		expect(v['--line-scale']).toBe(String(fixture.adjustments.lineSpacing[a.lineSpacing]));
		expect(v['--reading-letter-spacing']).toBe(fixture.adjustments.letterSpacing[a.letterSpacing]);
		expect(v['--reading-word-spacing']).toBe(fixture.adjustments.wordSpacing[a.wordSpacing]);
		expect(v['--font-ui']).toBe(latinStack('dyslexic', none));
	});

	it('the largest values', () => {
		const v = readingVars(
			parseAppearance({
				version: 1,
				uiSize: 150,
				studySize: 200,
				lineSpacing: 'loose',
				letterSpacing: 'wider',
				wordSpacing: 'wider'
			}),
			none
		);
		expect(v).toMatchObject({
			'--ui-scale': '1.5',
			'--study-scale': '2',
			'--line-scale': '1.4',
			'--reading-letter-spacing': '0.12em',
			'--reading-word-spacing': '0.16em',
			'--body-line': '1.8'
		});
	});
});

describe('latinStack', () => {
	it('an installed pack face first, then the device copy, a fallback and the interface font', () => {
		const installed = installedFaces([{ face: 'legible', script: 'Latn' }]);
		expect(latinStack('legible', installed)).toBe(
			`"qq-legible-Latn", "Atkinson Hyperlegible", Verdana, ${UI_FONT_STACK}`
		);
		expect(latinStack('legible', none)).toBe(`"Atkinson Hyperlegible", Verdana, ${UI_FONT_STACK}`);
		expect(latinStack('dyslexic', installedFaces([{ face: 'dyslexic', script: 'Latn' }]))).toBe(
			`"qq-dyslexic-Latn", OpenDyslexic, "Comic Sans MS", ${UI_FONT_STACK}`
		);
	});

	it('the interface stack is app.css --font-ui', () => {
		const css = readFileSync(resolve(__dirname, '../../app.css'), 'utf8');
		expect(css).toContain(`--font-ui: ${UI_FONT_STACK};`);
	});
});

describe('applyReading', () => {
	it('sets every property; the default font removes the override', () => {
		applyReading(readingVars(parseAppearance(fixture.row), none), root);
		expect(root.style.getPropertyValue('--ui-scale')).toBe('1.3');
		expect(root.style.getPropertyValue('--font-ui')).toContain('OpenDyslexic');
		applyReading(readingVars(parseAppearance(null), none), root);
		expect(root.style.getPropertyValue('--ui-scale')).toBe('1');
		expect(root.style.getPropertyValue('--font-ui')).toBe('');
	});
});

describe('the last reading settings of this device', () => {
	it('round-trip; anything malformed is null', () => {
		const s = memoryStorage();
		const v = readingVars(parseAppearance(fixture.row), none);
		saveLastReading(v, s);
		expect(loadLastReading(s)).toEqual(v);
		s.setItem(LAST_READING_KEY, JSON.stringify({ ...v, '--ui-scale': 'calc(9)' }));
		expect(loadLastReading(s)).toBeNull();
		s.setItem(LAST_READING_KEY, JSON.stringify({ ...v, '--font-ui': 'x; } body { display: none' }));
		expect(loadLastReading(s)).toBeNull();
		s.setItem(LAST_READING_KEY, '{');
		expect(loadLastReading(s)).toBeNull();
	});

	describe('the first-paint script (static/boot/reading.js, loaded by app.html)', () => {
		// A file of its own since #326 (no inline scripts).
		const script: string | undefined = readFileSync(resolve(__dirname, '../../../static/boot/reading.js'), 'utf8');

		function run(stored: string | null): void {
			const s = memoryStorage();
			if (stored !== null) s.setItem(LAST_READING_KEY, stored);
			new Function('localStorage', 'document', script!)(s, document);
		}

		it('exists and applies exactly what applyReading applies', () => {
			expect(script).toBeDefined();
			for (const row of [fixture.row, { version: 1, uiSize: 150, latinFont: 'legible' }, null]) {
				const v: ReadingVars = readingVars(
					parseAppearance(row),
					installedFaces([{ face: 'legible', script: 'Latn' }])
				);
				root.removeAttribute('style');
				applyReading(v, root);
				const want = root.getAttribute('style');
				root.removeAttribute('style');
				run(JSON.stringify(v));
				expect(root.getAttribute('style')).toBe(want);
			}
		});

		it('applies nothing when nothing or something malformed is stored', () => {
			run(null);
			expect(root.getAttribute('style')).toBeNull();
			const v = readingVars(parseAppearance(fixture.row), none);
			run(JSON.stringify({ ...v, '--line-scale': 'url(x)' }));
			expect(root.getAttribute('style')).toBeNull();
			run(JSON.stringify({ ...v, '--font-ui': 'a{b}' }));
			expect(root.getAttribute('style')).toBeNull();
		});
	});
});
