import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { cssVariables, derive } from '../../../web/src/lib/theme/derive';
import { fallbackTheme } from '../../../web/src/lib/theme/fallback';
import { FIRST_RUN_KEYS } from '../../../web/src/lib/native/firstRunKeys';
import { readLanguage } from '../../../web/scripts/catalogue.mjs';
import { FIRST_RUN_LANGUAGES, inlineLogo, inlineMessages, pickMessages, tokensCss } from './generate';

// #405: the first-run screen's colours and words come from the web app at build time (build-first-run.mjs): the
// CSS variables of the compiled-in qinqin Day and Night (the same derive rule as the web), and the messages of the
// web catalogue. Nothing is declared by hand, so a token or a translation reaches the screen with the next build.
// Each language is read once per file: readLanguage merges every area file of the catalogue (tens of milliseconds),
// and the key-by-key comparison below asks for it about 135 times.
const catalogues = new Map<string, Record<string, string>>();
const catalogue = (lang: string): Record<string, string> => {
	let cat = catalogues.get(lang);
	if (!cat) {
		cat = readLanguage(lang);
		catalogues.set(lang, cat);
	}
	return cat;
};

describe('tokensCss', () => {
	const css = tokensCss();
	const block = (dark: boolean): Record<string, string> => {
		const at = css.indexOf('@media (prefers-color-scheme: dark)');
		const part = dark ? css.slice(at) : css.slice(0, at);
		return Object.fromEntries([...part.matchAll(/(--[\w-]+): ([^;]+);/g)].map((m) => [m[1], m[2]]));
	};

	it('Day is the web fallback light theme with its derived tokens, Night the dark one under prefers-color-scheme', () => {
		for (const [dark, slot] of [
			[false, 'light'],
			[true, 'dark']
		] as const) {
			const theme = fallbackTheme(slot);
			const want = cssVariables(theme, derive(theme, null));
			expect(block(dark)).toEqual(want);
		}
		expect(css).toContain('color-scheme: light');
		expect(css).toContain('color-scheme: dark');
	});
});

describe('pickMessages', () => {
	it('takes exactly the first-run keys of en, de, ja, zh-Hans, zh-Hant, es, hr, ko, ms, lt, fr, it, pt and ru from the web catalogue', () => {
		const picked = pickMessages(Object.fromEntries(FIRST_RUN_LANGUAGES.map((l) => [l, catalogue(l)])));
		expect(Object.keys(picked)).toEqual([
			'en',
			'de',
			'ja',
			'zh-Hans',
			'zh-Hant',
			'es',
			'hr',
			'ko',
			'ms',
			'lt',
			'fr',
			'it',
			'pt',
			'ru'
		]);
		for (const lang of FIRST_RUN_LANGUAGES) {
			expect(Object.keys(picked[lang]).sort()).toEqual([...FIRST_RUN_KEYS].sort());
			for (const key of FIRST_RUN_KEYS) expect(picked[lang][key]).toBe(catalogue(lang)[key]);
		}
	});

	it('refuses a catalogue that lacks a key (the build fails instead of showing a key)', () => {
		expect(() => pickMessages({ en: {}, de: {}, ja: {} })).toThrow(/app.firstRun.title/);
	});
});

describe('inlineMessages', () => {
	it('fills the page’s JSON block, escaping what could end the script element', () => {
		const html = '<head><script id="messages" type="application/json"></script></head>';
		const out = inlineMessages(html, { en: { 'app.firstRun.title': 'a </script> b' } });
		expect(out).toContain(
			'<script id="messages" type="application/json">{"en":{"app.firstRun.title":"a \\u003c/script> b"}}</script>'
		);
		expect(() => inlineMessages('<head></head>', {})).toThrow(/messages/);
	});
});

describe('inlineLogo', () => {
	it('draws the web app’s logo outline in the text colour, hidden from readers (the title names the app)', () => {
		const svg = readFileSync(new URL('../../../web/src/lib/assets/qinqin-logo.svg', import.meta.url), 'utf8');
		const out = inlineLogo('<span class="logo" id="logo"></span>', svg);
		expect(out).toMatch(
			/^<span class="logo" id="logo"><svg viewBox="0 0 1080 1080" width="96" height="96" fill="currentColor" aria-hidden="true" focusable="false"><path d="M390/
		);
		expect(out).not.toContain('#000000');
		expect(() => inlineLogo('<span class="logo" id="logo"></span>', '<svg></svg>')).toThrow(/outline/);
	});
});
