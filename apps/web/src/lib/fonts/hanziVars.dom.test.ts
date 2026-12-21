// The app-wide hanzi font (#97, design §8): appearance.hanziFont sets one
// stack per script on :root, and every element that carries a study `lang`
// picks its script's stack as --font-hanzi and is set in it.
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { afterEach, describe, expect, it } from 'vitest';
import { cyrillicStack, hanziStack, installedFaces, ipaStack } from './hanzi';
import { applyHanziVars, hanziVars } from './hanziVars';

const css = readFileSync(join(__dirname, 'hanzi.css'), 'utf8');
const appCss = readFileSync(join(__dirname, '..', '..', 'app.css'), 'utf8');

/** The declarations of the rule whose selector list is exactly `selectors`. */
function rule(selectors: string): string {
	const rules = [...css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]+)\{([^}]*)\}/g)];
	const norm = (s: string) => s.replace(/\s+/g, ' ').trim();
	const hit = rules.find((m) => norm(m[1]) === norm(selectors));
	if (!hit) throw new Error(`no rule for ${selectors}`);
	return norm(hit[2]);
}

afterEach(() => document.documentElement.removeAttribute('style'));

describe('hanziVars', () => {
	it('one stack per script, from the choice and the installed faces', () => {
		const installed = installedFaces([{ face: 'kai', script: 'Hant' }]);
		expect(hanziVars('kai', installed)).toEqual({
			'--font-hanzi-hans': hanziStack('kai', 'zh-Hans', installed),
			'--font-hanzi-hant': hanziStack('kai', 'zh-Hant', installed),
			'--font-hanzi-jpan': hanziStack('kai', 'ja', installed),
			'--font-cyrl': cyrillicStack('sans', installed),
			'--font-ipa': ipaStack(installed)
		});
		expect(hanziVars('kai', installed)['--font-hanzi-hant']).toMatch(/^"qq-kai-Hant", /);
	});

	it('Russian study text (#713) is in the Cyrillic sans whatever the hanzi choice: the hanzi font is a CJK setting', () => {
		const installed = installedFaces([{ face: 'sans', script: 'Cyrl' }]);
		for (const face of ['sans', 'serif', 'kai'] as const) {
			expect(hanziVars(face, installed)['--font-cyrl']).toMatch(/^"qq-sans-Cyrl", "PT Sans", /);
		}
	});

	it('IPA readings (#739) are in the IPA face whatever the hanzi choice', () => {
		const installed = installedFaces([{ face: 'ipa', script: 'Latn' }]);
		for (const face of ['sans', 'serif', 'kai'] as const) {
			expect(hanziVars(face, installed)['--font-ipa']).toMatch(/^"qq-ipa-Latn", "Noto Sans", /);
		}
	});

	it('applyHanziVars sets them on the root', () => {
		const root = document.documentElement;
		applyHanziVars(hanziVars('serif', installedFaces([])), root);
		expect(root.style.getPropertyValue('--font-hanzi-hans')).toContain('"Songti SC"');
		expect(root.style.getPropertyValue('--font-hanzi-jpan')).toContain('"Yu Mincho"');
	});
});

describe('hanzi.css: study text by its lang', () => {
	it('each script picks its stack as --font-hanzi (simplified is the zh default)', () => {
		expect(rule("[lang|='zh']")).toBe('--font-hanzi: var(--font-hanzi-hans);');
		expect(rule("[lang|='zh-Hant'], [lang|='zh-TW'], [lang|='zh-HK'], [lang|='zh-MO'], [lang|='zh-Bopo']")).toBe(
			'--font-hanzi: var(--font-hanzi-hant);'
		);
		expect(rule("[lang|='ja']")).toBe('--font-hanzi: var(--font-hanzi-jpan);');
		// Later rules win at equal specificity: Hant after the zh default.
		expect(css.indexOf("[lang|='zh-Hant']")).toBeGreaterThan(css.indexOf("[lang|='zh'] {"));
	});

	it('Russian study text (#713) is set in --font-cyrl, the interface font until it is set; ru-Latn stays in the interface font', () => {
		expect(rule("body [lang|='ru']")).toBe('font-family: var(--font-cyrl, var(--font-ui));');
		expect(rule("body [lang|='ru-Latn']")).toBe('font-family: var(--font-ui);');
		const flat = css.replace(/\s+/g, ' ');
		expect(flat.indexOf("body [lang|='ru'] {")).toBeGreaterThan(flat.indexOf('body [lang] {'));
		expect(flat.indexOf("body [lang|='ru-Latn'] {")).toBeGreaterThan(flat.indexOf("body [lang|='ru'] {"));
	});

	it('IPA readings (#739, lang …-fonipa) are set in --font-ipa, after the Russian rule, so ru-fonipa is IPA too', () => {
		expect(rule("body [lang*='-fonipa']")).toBe('font-family: var(--font-ipa, var(--font-ui));');
		const flat = css.replace(/\s+/g, ' ');
		expect(flat.indexOf("body [lang*='-fonipa'] {")).toBeGreaterThan(flat.indexOf("body [lang|='ru-Latn'] {"));
	});

	it('elements in body with a hanzi lang are set in it; romanisations and other languages in the interface font', () => {
		expect(rule('body [lang]')).toBe('font-family: var(--font-ui);');
		expect(rule("body [lang|='zh'], body [lang|='ja']")).toBe('font-family: var(--font-hanzi);');
		expect(rule("body [lang|='zh-Latn'], body [lang|='ja-Latn']")).toBe('font-family: var(--font-ui);');
		// On the selectors with their line breaks folded, so a list split over lines is found as one.
		const flat = css.replace(/\s+/g, ' ');
		const order = ['body [lang] {', "body [lang|='zh'], body [lang|='ja'] {", "body [lang|='zh-Latn']"].map((s) =>
			flat.indexOf(s)
		);
		expect(order).toEqual([...order].sort((a, b) => a - b));
	});

	it('no font family is named in the stylesheet: the stacks come from hanzi.ts', () => {
		expect(css).not.toMatch(/PingFang|Noto|qq-|url\(/);
	});

	it('app.css carries the one --font-hanzi token (the simplified stack outside study text)', () => {
		expect(appCss.match(/--font-hanzi:[^;]*;/g)).toEqual(['--font-hanzi: var(--font-hanzi-hans, var(--font-ui));']);
	});

	it('the cascade in the DOM: a study lang element gets its script stack', () => {
		const style = document.createElement('style');
		// Computed values substitute var() (as browsers do), so the stacks hanzi.ts sets are stood in for by names.
		style.textContent = `:root { --font-ui: ui-stack; --font-hanzi-hans: hans-stack; --font-hanzi-hant: hant-stack; --font-hanzi-jpan: jpan-stack; --font-cyrl: cyrl-stack; --font-ipa: ipa-stack; }\n${css}`;
		document.head.append(style);
		document.body.innerHTML = `<p lang="zh-Hant">漢字</p><p lang="zh-TW">漢字</p><p lang="ja">漢字</p><p lang="zh-Latn-pinyin">hàn</p><p lang="ru">приве́т</p><p lang="pt-PT-fonipa">ɐ̃</p><p lang="de-fonipa">ʁ</p><p lang="ru-fonipa">ɨ</p><p lang="pt-PT">mãe</p>`;
		const [hant, tw, ja, pinyin, ru, pt, de, ruIpa, ptText] = [...document.body.querySelectorAll('p')].map((p) =>
			getComputedStyle(p)
		);
		expect(ru.getPropertyValue('font-family')).toBe('cyrl-stack');
		for (const ipa of [pt, de, ruIpa]) expect(ipa.getPropertyValue('font-family')).toBe('ipa-stack');
		expect(ptText.getPropertyValue('font-family')).toBe('ui-stack');
		expect(hant.getPropertyValue('--font-hanzi').trim()).toBe('hant-stack');
		expect(hant.getPropertyValue('font-family')).toBe('hant-stack');
		expect(tw.getPropertyValue('--font-hanzi').trim()).toBe('hant-stack');
		expect(ja.getPropertyValue('--font-hanzi').trim()).toBe('jpan-stack');
		expect(ja.getPropertyValue('font-family')).toBe('jpan-stack');
		expect(pinyin.getPropertyValue('font-family')).toBe('ui-stack');
		style.remove();
		document.body.innerHTML = '';
	});
});

describe('hanzi.css: Latin spacing (#234)', () => {
	it('carries the spacing as custom properties: on in body, off in study text, on again in romanisations and other languages', () => {
		const on =
			'--latin-letter-spacing: var(--reading-letter-spacing, 0em); --latin-word-spacing: var(--reading-word-spacing, 0em);';
		const off = '--latin-letter-spacing: normal; --latin-word-spacing: normal;';
		expect(rule('body')).toBe(on);
		expect(rule("html[lang|='ja'] body, body [lang|='zh'], body [lang|='ja']")).toBe(off);
		expect(
			rule("body [lang|='zh-Latn'], body [lang|='ja-Latn'], body [lang]:not([lang|='zh'], [lang|='ja'])")
		).toBe(on);
		expect(rule(':where(body, body *)')).toBe(
			'letter-spacing: var(--latin-letter-spacing); word-spacing: var(--latin-word-spacing);'
		);
	});

	// jsdom does not substitute var(); the computed spacing is checked in Chromium (e2e reading-settings.spec.ts).
});
