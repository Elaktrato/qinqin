// The theme editor's pure rules (#311) against docs/contracts/themes/own-themes.json and contrast.json.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/themes/own-themes.json';
import api from '../../../../../docs/contracts/themes/themes-api.json';
import { review } from './contrast';
import {
	ACCENT_LIMIT,
	addAccent,
	MAX_OWN_BYTES,
	MAX_OWN_THEMES,
	OWN_PREFIX,
	TOKEN_GROUPS,
	blockingChecks,
	exportId,
	freeOwnId,
	importId,
	nextAccentKey,
	normalizeHex,
	parseOwnTheme,
	previewStyle,
	removeAccent,
	startFrom,
	warningChecks,
	withAccent,
	withColor
} from './editor';
import { COLOR_KEYS, type Theme } from './types';

const BUILTIN_IDS = api.builtinPacks.flatMap((p) => p.themes);
const pair = (c: { fg: string; bg: string }) => `${c.fg}/${c.bg}`;

describe('docs/contracts/themes/own-themes.json', () => {
	it('is version 1 with the limits', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('themes/own-themes');
		expect(OWN_PREFIX).toBe(fixture.prefix);
		expect(MAX_OWN_THEMES).toBe(fixture.maxThemes);
		expect(MAX_OWN_BYTES).toBe(fixture.maxBytes);
	});

	it('parses one personal theme the way the server does (accept or refuse)', () => {
		for (const c of fixture.parse) {
			expect(parseOwnTheme(c.in) !== null, c.name).toBe(c.code === '');
		}
	});

	it('splits the review into blocking text checks and 3:1 warnings', () => {
		for (const c of fixture.blocking) {
			const checks = review(c.theme as unknown as Theme);
			expect(blockingChecks(checks).map(pair), c.name).toEqual(c.blocking);
			expect(warningChecks(checks).map(pair), c.name).toEqual(c.warnings);
		}
	});

	it('makes import and export ids', () => {
		for (const c of fixture.importIds) expect(importId(c.in), c.in).toBe(c.out);
		for (const c of fixture.exportIds) expect(exportId(c.in, BUILTIN_IDS), c.in).toBe(c.out);
	});

	it('refuses every security case, and the preview never paints one', () => {
		expect(fixture.security.length).toBeGreaterThanOrEqual(5);
		for (const c of fixture.security) {
			expect(parseOwnTheme(c.in), c.name).toBeNull();
			expect(previewStyle(c.in as unknown as Theme, null), c.name).toBeNull();
		}
	});
});

describe('normalizeHex', () => {
	it('reads the forms a person types into one lower-case #rrggbb', () => {
		expect(normalizeHex('#1E1E2E')).toBe('#1e1e2e');
		expect(normalizeHex('1e1e2e')).toBe('#1e1e2e');
		expect(normalizeHex(' #abc ')).toBe('#aabbcc');
		expect(normalizeHex('ABC')).toBe('#aabbcc');
	});

	it('refuses everything else', () => {
		for (const bad of [
			'',
			'#',
			'#12',
			'#1234',
			'#12345',
			'#1234567',
			'#12345678',
			'red',
			'url(x)',
			'#ggg',
			'#fff;color:red',
			'rgb(0,0,0)',
			'var(--x)'
		]) {
			expect(normalizeHex(bad), bad).toBeNull();
		}
	});
});

describe('previewStyle', () => {
	const valid = fixture.parse[0].in as unknown as Theme;

	it('holds only custom properties with colour values', () => {
		const style = previewStyle(valid, null);
		expect(style).not.toBeNull();
		const decls = style!.split(';').filter((d) => d.trim() !== '');
		expect(decls.length).toBeGreaterThan(20);
		for (const d of decls) expect(d.trim()).toMatch(/^--[a-z0-9-]+: #[0-9a-f]{6}([0-9a-f]{2})?$/);
		expect(style).toContain(`--panel: ${valid.colors.panel}`);
		expect(style).not.toMatch(/url|expression|\(|"|<|>|!/);
	});

	it('paints the requested accent when offered', () => {
		expect(previewStyle(valid, 'mauve')).toContain(`--accent: ${valid.accents.mauve}`);
	});
});

describe('ids and accents', () => {
	it('makes a free personal id from the name', () => {
		expect(freeOwnId('Sunset', [])).toBe('own-sunset');
		expect(freeOwnId('Sunset', ['own-sunset'])).toBe('own-sunset-2');
		expect(freeOwnId('Sunset', ['own-sunset', 'own-sunset-2'])).toBe('own-sunset-3');
		expect(freeOwnId('  Mein Thema!  ', [])).toBe('own-mein-thema');
		expect(freeOwnId('Café crème', [])).toBe('own-cafe-creme');
		expect(freeOwnId('夜の色', [])).toBe('own-theme');
		expect(freeOwnId('夜の色', ['own-theme'])).toBe('own-theme-2');
		const long = freeOwnId('x'.repeat(100), []);
		expect(long.length).toBeLessThanOrEqual(64);
		const longTaken = freeOwnId('x'.repeat(100), [long]);
		expect(longTaken.length).toBeLessThanOrEqual(64);
		expect(longTaken).not.toBe(long);
	});

	it('names a new accent with a free key', () => {
		expect(nextAccentKey(['mauve'])).toBe('accent-2');
		expect(nextAccentKey(['mauve', 'accent-2'])).toBe('accent-3');
		expect(ACCENT_LIMIT).toBe(16);
	});

	it('groups every colour token exactly once', () => {
		expect(TOKEN_GROUPS.flatMap((g) => g.keys).sort()).toEqual([...COLOR_KEYS].sort());
	});
});

describe('draft changes', () => {
	const base = fixture.parse[0].in as unknown as Theme;

	it('starts from any theme: your own keeps its id, another becomes a new draft', () => {
		const own = startFrom({ ...base, packId: '', builtin: false, own: true } as Theme, (n) => `Copy of ${n}`);
		expect(own.editingId).toBe('own-sunset');
		expect(own.draft.id).toBe('own-sunset');
		const nord = startFrom(
			{ ...base, id: 'nord', name: 'Nord', packId: 'nord', builtin: true } as Theme,
			(n) => `Copy of ${n}`
		);
		expect(nord.editingId).toBeNull();
		expect(nord.draft.name).toBe('Copy of Nord');
		expect(Object.keys(nord.draft).sort()).toEqual([
			'accents',
			'colors',
			'defaultAccent',
			'family',
			'id',
			'name',
			'scheme'
		]);
		expect(nord.draft.colors).not.toBe(base.colors);
	});

	it('changes one colour or accent without touching the rest', () => {
		const next = withColor(base, 'panel', '#000000');
		expect(next.colors.panel).toBe('#000000');
		expect(base.colors.panel).not.toBe('#000000');
		expect(withAccent(base, 'blue', '#123456').accents).toEqual({ ...base.accents, blue: '#123456' });
		expect(Object.keys(withAccent(base, 'blue', '#123456').accents)).toEqual(Object.keys(base.accents));
	});

	it('adds and removes accents, keeping a default and the limit', () => {
		const added = addAccent(base);
		expect(Object.keys(added.accents)).toEqual([...Object.keys(base.accents), 'accent-3']);
		const removed = removeAccent(added, 'mauve');
		expect(Object.keys(removed.accents)).toEqual(['blue', 'accent-3']);
		expect(removed.defaultAccent).toBe('blue');
		const one = removeAccent(removeAccent(removed, 'blue'), 'accent-3');
		expect(Object.keys(one.accents)).toEqual(['accent-3']);
		let full = base;
		for (let i = 0; i < 20; i++) full = addAccent(full);
		expect(Object.keys(full.accents)).toHaveLength(ACCENT_LIMIT);
	});
});
