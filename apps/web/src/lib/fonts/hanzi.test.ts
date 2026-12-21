import { describe, expect, it } from 'vitest';
import {
	CYRILLIC_FACES,
	HANZI_FACES,
	cyrillicStack,
	hanziScript,
	hanziStack,
	installedFaces,
	ipaStack,
	packFamily,
	studyScript,
	type HanziFace
} from './hanzi';

const GENERIC = ['serif', 'sans-serif'];
const parts = (stack: string) => stack.split(',').map((p) => p.trim());

describe('hanziScript: the study lang picks the script', () => {
	it.each([
		['zh', 'Hans'],
		['zh-Hans', 'Hans'],
		['zh-CN', 'Hans'],
		['zh-SG', 'Hans'],
		['zh-Hans-CN', 'Hans'],
		['zh-Hant', 'Hant'],
		['zh-Hant-TW', 'Hant'],
		['zh-TW', 'Hant'],
		['zh-HK', 'Hant'],
		['zh-MO', 'Hant'],
		['ZH-hant', 'Hant'],
		['ja', 'Jpan'],
		['ja-JP', 'Jpan']
	])('%s -> %s', (lang, script) => {
		expect(hanziScript(lang)).toBe(script);
	});
	it.each(['', 'en', 'ko', 'zh-Latn-pinyin', 'ja-Latn', 'zhx'])('%s has no hanzi script', (lang) => {
		expect(hanziScript(lang)).toBeNull();
	});
});

describe('hanziStack', () => {
	const none = installedFaces([]);
	for (const face of HANZI_FACES) {
		for (const lang of ['zh', 'zh-Hant', 'ja', 'en']) {
			it(`${face} ${lang}: system families only, ending with a generic family`, () => {
				const stack = hanziStack(face, lang, none);
				expect(GENERIC).toContain(parts(stack).at(-1));
				expect(stack).not.toMatch(/url\(|@font-face|https?:|qq-/);
			});
		}
	}

	it('simplified and traditional get their own regional families', () => {
		expect(hanziStack('sans', 'zh', none)).toContain('"PingFang SC"');
		expect(hanziStack('sans', 'zh-TW', none)).toContain('"PingFang TC"');
		expect(hanziStack('serif', 'zh-Hant', none)).toContain('"Noto Serif CJK TC"');
		expect(hanziStack('kai', 'zh-Hant', none)).toMatch(/BiauKai/);
		expect(hanziStack('kai', 'zh', none)).toMatch(/^"Kaiti SC"/);
	});

	it('Japanese Kai has its own textbook stack, then the serif stack', () => {
		const kai = hanziStack('kai', 'ja', none);
		expect(kai.startsWith('"UD Digi Kyokasho N-R", "YuKyokasho"')).toBe(true);
		expect(kai.endsWith(hanziStack('serif', 'ja', none))).toBe(true);
	});

	it('an unknown language gets the generic families', () => {
		expect(hanziStack('sans', 'en', none)).toBe('sans-serif');
		expect(hanziStack('serif', 'en', none)).toBe('serif');
		expect(hanziStack('kai', 'en', none)).toBe('serif');
	});

	it('an installed pack face comes first, for its script only', () => {
		const installed = installedFaces([
			{ face: 'kai', script: 'Hans' },
			{ face: 'sans', script: 'Jpan' }
		]);
		expect(parts(hanziStack('kai', 'zh', installed))[0]).toBe('"qq-kai-Hans"');
		expect(hanziStack('kai', 'zh', installed).endsWith(hanziStack('kai', 'zh', none))).toBe(true);
		expect(hanziStack('kai', 'zh-Hant', installed)).toBe(hanziStack('kai', 'zh-Hant', none));
		expect(parts(hanziStack('sans', 'ja', installed))[0]).toBe('"qq-sans-Jpan"');
		expect(hanziStack('serif', 'ja', installed)).toBe(hanziStack('serif', 'ja', none));
		expect(hanziStack('sans', 'en', installed)).toBe('sans-serif');
	});

	it('packFamily names the FontFace family of a face and script', () => {
		const faces: HanziFace[] = ['sans', 'serif', 'kai'];
		expect(faces.map((f) => packFamily(f, 'Hant'))).toEqual(['qq-sans-Hant', 'qq-serif-Hant', 'qq-kai-Hant']);
	});
});

describe('the Cyrillic faces (#713)', () => {
	const none = installedFaces([]);

	it.each([
		['ru', 'Cyrl'],
		['ru-RU', 'Cyrl'],
		['RU', 'Cyrl'],
		['zh-Hant', 'Hant'],
		['ja', 'Jpan'],
		['ru-Latn', null],
		['en', null],
		['uk', null]
	])('studyScript(%s) -> %s', (lang, script) => {
		expect(studyScript(lang)).toBe(script);
	});

	it('Russian is not a hanzi script', () => {
		expect(hanziScript('ru')).toBeNull();
	});

	for (const face of CYRILLIC_FACES) {
		it(`${face}: system families only without a pack, ending with a generic family`, () => {
			const stack = cyrillicStack(face, none);
			expect(['serif', 'sans-serif', 'cursive']).toContain(parts(stack).at(-1));
			expect(stack).not.toMatch(/url\(|@font-face|https?:|qq-/);
		});
	}

	it('each face names the original of its pack on the device first, then a fallback of the same kind', () => {
		expect(parts(cyrillicStack('sans', none))[0]).toBe('"PT Sans"');
		expect(parts(cyrillicStack('serif', none))[0]).toBe('"PT Serif"');
		expect(parts(cyrillicStack('hand', none))[0]).toBe('"Marck Script"');
	});

	it('an installed Cyrillic face comes first, for its face only', () => {
		const installed = installedFaces([
			{ face: 'sans', script: 'Cyrl' },
			{ face: 'hand', script: 'Cyrl' },
			{ face: 'serif', script: 'Hans' }
		]);
		expect(cyrillicStack('sans', installed)).toBe(`"qq-sans-Cyrl", ${cyrillicStack('sans', none)}`);
		expect(cyrillicStack('hand', installed)).toBe(`"qq-hand-Cyrl", ${cyrillicStack('hand', none)}`);
		expect(cyrillicStack('serif', installed)).toBe(cyrillicStack('serif', none));
	});

	it('hanziStack for Russian: Sans the Cyrillic sans, Serif and Kai the Cyrillic serif (there is no Cyrillic Kai)', () => {
		const installed = installedFaces([{ face: 'serif', script: 'Cyrl' }]);
		expect(hanziStack('sans', 'ru', installed)).toBe(cyrillicStack('sans', installed));
		expect(hanziStack('serif', 'ru', installed)).toBe(cyrillicStack('serif', installed));
		expect(hanziStack('kai', 'ru', installed)).toBe(cyrillicStack('serif', installed));
	});
});

describe('ipaStack (#739)', () => {
	const none = installedFaces([]);
	it('without the pack: a device copy of Noto Sans or an IPA face of SIL, then the system sans', () => {
		expect(parts(ipaStack(none))[0]).toBe('"Noto Sans"');
		expect(ipaStack(none)).toMatch(/"Charis SIL"/);
		expect(parts(ipaStack(none)).at(-1)).toBe('sans-serif');
		expect(ipaStack(none)).not.toMatch(/qq-/);
	});
	it('the installed IPA face comes first', () => {
		expect(ipaStack(installedFaces([{ face: 'ipa', script: 'Latn' }]))).toBe(`"qq-ipa-Latn", ${ipaStack(none)}`);
		expect(ipaStack(installedFaces([{ face: 'legible', script: 'Latn' }]))).toBe(ipaStack(none));
	});
});
