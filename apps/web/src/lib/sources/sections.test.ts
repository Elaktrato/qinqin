import { describe, expect, it } from 'vitest';
import { coreFeatures } from '#lib/features/index.ts';
import { definedFeatures, featureDef } from '#lib/features/defs.ts';
import type { SourceCredit } from './credits';

// The reader's credits as its v0.3.0 manifest declared them (licensing first:
// moving them to the core credits changes no word).
const READER_V030_SOURCES: SourceCredit[] = [
	{
		name: 'Aozora Bunko',
		url: 'https://www.aozora.gr.jp/',
		license: 'Public domain works only; catalog CC BY 4.0',
		lang: 'ja',
		notice: 'Nothing from Aozora Bunko is bundled: the server fetches its catalog and, when a user imports one, a work from aozora.gr.jp. Only works in the public domain are listed or importable: the catalog’s work copyright flag and person copyright flag must both say no copyright, and a row that does not is skipped. The catalog is used under CC BY 4.0, as stated on aozora.gr.jp, and each book keeps its 底本 (source edition) credit.'
	},
	{
		name: 'Project Gutenberg',
		url: 'https://www.gutenberg.org/',
		license: 'Public domain in the USA',
		notice: "Nothing from Project Gutenberg is bundled: the server fetches its catalog and, when a user imports one, a text ebook in the workspace's language from gutenberg.org. The catalog has no rights column, so each imported book carries the note “Distributed by Project Gutenberg as public domain in the USA; copyright status elsewhere may differ.”"
	},
	{
		name: 'opencc-js',
		url: 'https://github.com/nk2028/opencc-js',
		license: 'MIT AND Apache-2.0',
		notice: 'Traditional/simplified conversion in the Reader uses opencc-js: the library is under the MIT License, and its conversion dictionaries, generated from [opencc-data](https://github.com/nk2028/opencc-data), under the Apache License, Version 2.0. Both license texts ship with this app.',
		licenseTexts: [
			{ label: 'MIT license text', path: '/OPENCC-JS-LICENSE.TXT' },
			{ label: 'Apache-2.0 license text', path: '/OPENCC-APACHE-2.0.TXT' }
		]
	}
];
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { coreCredits, speechCredits } from './coreCredits';
import { localLicensePath } from './credits';
import {
	componentsSection,
	creditView,
	fontsSection,
	lemmaSection,
	originsSection,
	glyphFormsSection,
	pitchSection,
	familiesSection,
	sayingsSection,
	collocationsSection,
	packTable,
	featureCredits,
	sentencePackSources,
	speechSection,
	strokesSection,
	themesSection
} from './sections';

describe('packTable', () => {
	it('builds rows and a note per pack with a notice, with unique ids', () => {
		const table = packTable('levels', [
			{
				id: 3,
				name: 'HSK 3.0 (words)',
				language: 'zh',
				version: '2025-11',
				license: 'See CTI Legal Notice',
				attribution: 'CTI',
				notice: 'The official word list (HSK 词汇大纲).\n\nSource: [CTI](https://www.chinesetest.cn).'
			},
			{ id: 4, name: 'Mini', language: 'zh', version: '1', license: 'MIT', attribution: 'x', notice: '' },
			{ id: 5, name: 'No fields' }
		]);
		expect(table.rows).toEqual([
			{
				key: 3,
				name: 'HSK 3.0 (words)',
				language: 'zh',
				version: '2025-11',
				license: 'See CTI Legal Notice',
				attribution: 'CTI',
				noteId: 'note-levels-3'
			},
			{
				key: 4,
				name: 'Mini',
				language: 'zh',
				version: '1',
				license: 'MIT',
				attribution: 'x',
				noteId: undefined
			},
			{
				key: 5,
				name: 'No fields',
				language: '',
				version: '',
				license: '',
				attribution: '',
				noteId: undefined
			}
		]);
		expect(table.notes).toHaveLength(1);
		expect(table.notes[0]).toMatchObject({
			id: 'note-levels-3',
			name: 'HSK 3.0 (words)',
			lang: 'zh-Hans',
			sharedWith: []
		});
		expect(table.notes[0].paragraphs).toHaveLength(2);
		expect(table.notes[0].paragraphs[1].parts[1]).toEqual({
			type: 'link',
			text: 'CTI',
			href: 'https://www.chinesetest.cn/'
		});
	});

	it('tags notes of packs without a language as Japanese only when they have kana', () => {
		const table = packTable('dictionaries', [
			{ id: 1, name: 'A', notice: 'かな' },
			{ id: 2, name: 'B', notice: '漢字' }
		]);
		expect(table.notes.map((note) => note.lang)).toEqual(['ja', 'und']);
	});

	it('shows a paragraph shared word for word only in the first note that has it', () => {
		const terms = 'Source: [CTI](https://www.chinesetest.cn). No reuse licence is granted.';
		const table = packTable('levels', [
			{ id: 1, name: 'HSK chars', language: 'zh', notice: `Characters.\n\n${terms}` },
			{ id: 2, name: 'HSK words', language: 'zh', notice: `Words.\n\n${terms}` },
			{ id: 3, name: 'Copy', language: 'zh', notice: terms },
			{ id: 4, name: 'Near copy', language: 'zh', notice: `${terms} ` + 'Extra.' }
		]);
		const texts = (i: number) => table.notes[i].paragraphs.map((p) => p.parts.map((part) => part.text).join(''));
		expect(texts(0)).toEqual(['Characters.', 'Source: CTI. No reuse licence is granted.']);
		expect(texts(1)).toEqual(['Words.']);
		expect(table.notes[1].sharedWith).toEqual([{ id: 'note-levels-1', name: 'HSK chars' }]);
		// A note made only of shared paragraphs keeps its row link and points back.
		expect(table.rows[2].noteId).toBe('note-levels-3');
		expect(texts(2)).toEqual([]);
		expect(table.notes[2].sharedWith).toEqual([{ id: 'note-levels-1', name: 'HSK chars' }]);
		// Only identical paragraphs are merged.
		expect(texts(3)).toHaveLength(1);
		expect(table.notes[3].sharedWith).toEqual([]);
	});

	it('renders a paragraph a note repeats itself as written, without pointing at itself', () => {
		const table = packTable('levels', [
			{ id: 1, name: 'Twice', language: 'zh', notice: 'Same.\n\nOther.\n\nSame.' },
			{ id: 2, name: 'Later', language: 'zh', notice: 'Same.' }
		]);
		const texts = (i: number) => table.notes[i].paragraphs.map((p) => p.parts.map((part) => part.text).join(''));
		expect(texts(0)).toEqual(['Same.', 'Other.', 'Same.']);
		expect(table.notes[0].sharedWith).toEqual([]);
		expect(texts(1)).toEqual([]);
		expect(table.notes[1].sharedWith).toEqual([{ id: 'note-levels-1', name: 'Twice' }]);
	});

	it('does not merge across tables', () => {
		const a = packTable('levels', [{ id: 1, name: 'A', notice: 'Same.' }]);
		const b = packTable('frequency', [{ id: 1, name: 'B', notice: 'Same.' }]);
		expect(a.notes[0].paragraphs).toHaveLength(1);
		expect(b.notes[0].paragraphs).toHaveLength(1);
	});

	it('returns empty rows and notes for no packs', () => {
		expect(packTable('frequency', [])).toEqual({ rows: [], notes: [] });
	});
});

describe('creditView', () => {
	it('drops a non-https url and licence texts outside the static root', () => {
		const view = creditView({
			name: 'X',
			url: 'javascript:alert(1)',
			licenseTexts: [
				{ label: 'ok', path: '/LICENSE.TXT' },
				{ label: 'remote', path: 'https://evil.example/L' },
				{ label: 'proto-relative', path: '//evil.example/L' },
				{ label: 'traversal', path: '/../etc/passwd' },
				{ label: ' ', path: '/BLANK.TXT' }
			]
		});
		expect(view.href).toBeUndefined();
		expect(view.licenseTexts).toEqual([{ label: 'ok', path: '/LICENSE.TXT' }]);
		expect(view.license).toBe('');
		expect(view.paragraphs).toEqual([]);
	});

	it('keeps an https url, normalised', () => {
		expect(creditView({ name: 'Y', url: 'https://example.com' }).href).toBe('https://example.com/');
	});
});

describe('featureCredits', () => {
	it('lists features that declare sources, skipping core duplicates and empty features', () => {
		const f = (id: string, sources?: SourceCredit[]) => ({ id, title: id.toUpperCase(), def: { sources } });
		const result = featureCredits(
			[f('a'), f('b', [{ name: 'Hanzi-Writer ' }]), f('c', [{ name: 'lib' }, { name: 'hanzi-writer' }])],
			[{ name: 'hanzi-writer' }]
		);
		expect(
			result.map((feature) => [feature.id, feature.name, feature.credits.map((credit) => credit.name)])
		).toEqual([['c', 'C', ['lib']]]);
	});

	it('credits the reader sources as core credits, not as a feature', () => {
		// The reader is a core feature (v0.4.0): its sources are "Built into the app".
		expect(coreCredits.map((credit) => credit.name)).toEqual(
			expect.arrayContaining(['Aozora Bunko', 'Project Gutenberg', 'opencc-js'])
		);
		expect(featureDef('reader').sources ?? []).toEqual([]);
		const opencc = coreCredits.find((credit) => credit.name === 'opencc-js')!;
		expect(opencc.license).toBe('MIT AND Apache-2.0');
		expect(opencc.licenseTexts).toEqual([
			{ label: 'MIT license text', path: '/OPENCC-JS-LICENSE.TXT' },
			{ label: 'Apache-2.0 license text', path: '/OPENCC-APACHE-2.0.TXT' }
		]);
		// The notices are the v0.3.0 reader manifest's, word for word.
		expect(coreCredits.find((c) => c.name === 'Aozora Bunko')).toEqual(READER_V030_SOURCES[0]);
		expect(coreCredits.find((c) => c.name === 'Project Gutenberg')).toEqual(READER_V030_SOURCES[1]);
		expect(opencc).toEqual(READER_V030_SOURCES[2]);
	});

	it('credits the bundled interface font (Figtree, SIL OFL 1.1) with its licence text', () => {
		const figtree = coreCredits.find((credit) => credit.name === 'Figtree')!;
		expect(figtree).toBeDefined();
		expect(figtree.url).toBe('https://github.com/erikdkennedy/figtree');
		expect(figtree.license).toBe('OFL-1.1');
		expect(figtree.attribution).toBe('Copyright 2022 The Figtree Project Authors');
		expect(figtree.licenseTexts).toEqual([{ label: 'OFL-1.1 license text', path: '/FIGTREE-OFL.TXT' }]);
		expect(figtree.notice).toMatch(/interface font/i);
	});

	it('credits the vendored icon set (Lucide, ISC; Feather-derived icons MIT) with its licence text', () => {
		const lucide = coreCredits.find((credit) => credit.name === 'Lucide')!;
		expect(lucide).toBeDefined();
		expect(lucide.url).toBe('https://lucide.dev');
		expect(lucide.license).toBe('ISC AND MIT');
		expect(lucide.attribution).toBe(
			'Copyright (c) 2026 Lucide Icons and Contributors; Copyright (c) 2013-present Cole Bemis (Feather)'
		);
		expect(lucide.licenseTexts).toEqual([{ label: 'ISC AND MIT license text', path: '/LUCIDE-LICENSE.TXT' }]);
		expect(lucide.notice).toMatch(/icons/i);
	});

	it('credits the compiled-in fallback palette (qinqin themes, CC BY-SA 4.0) with its licence text', () => {
		const house = coreCredits.find((credit) => credit.name === 'qinqin themes')!;
		expect(house).toBeDefined();
		expect(house.url).toBe('https://github.com/Elaktrato/qinqin');
		expect(house.license).toBe('CC BY-SA 4.0');
		expect(house.attribution).toBe('qinqin contributors, CC BY-SA 4.0');
		expect(house.licenseTexts).toEqual([{ label: 'CC BY-SA 4.0 license text', path: '/QINQIN-LICENSE.TXT' }]);
		expect(house.notice).toMatch(/Day and qinqin Night/);
	});

	it('credits the Starter words (CC BY-SA 4.0) and says who reviewed them (#275)', () => {
		const starter = coreCredits.find((credit) => credit.name === 'qinqin Starter words')!;
		expect(starter).toBeDefined();
		expect(starter.url).toBe('https://github.com/Elaktrato/qinqin');
		expect(starter.license).toBe('CC BY-SA 4.0');
		expect(starter.attribution).toBe('qinqin contributors, CC BY-SA 4.0');
		expect(starter.notice).toMatch(/reviewed by agents acting as native-speaker teachers/);
	});

	it('credits the Korean topic labels under the Basic Korean Dictionary licence and says only agents reviewed them (#209)', () => {
		const ko = coreCredits.find((credit) => credit.name === 'qinqin Korean topic labels')!;
		expect(ko).toBeDefined();
		expect(ko.license).toBe('CC BY-SA 2.0 KR');
		expect(ko.attribution).toMatch(/Basic Korean Dictionary/);
		expect(ko.notice).toMatch(
			/suggested labels, checked in samples by agents acting as Korean teachers, not yet by a person/
		);
	});

	it('credits the feature sources from the real features', () => {
		const result = featureCredits(definedFeatures(), coreCredits);
		expect(result.map((feature) => feature.id)).toEqual(['journal', 'scripts', 'practice']);
		expect(result[0].credits.map((credit) => credit.name)).toEqual([
			'Tesseract OCR',
			'Leptonica',
			'Anthropic Go SDK'
		]);
		expect(result[1].credits.map((credit) => credit.name)).toEqual(['qinqin script charts']);
		// The counters table and the measure-word corrections of the Practice drills (#179), the look-alike sets (#228),
		// the Russian grammar drills' data (#722), the Portuguese ones' (#746), the Spanish ones' (#207), the French
		// ones', the Italian ones', the Malay ones', the Korean ones' (#209) and the German ones'.
		expect(result[2].credits.map((credit) => credit.name)).toEqual([
			'qinqin counters and measure words',
			'qinqin look-alike sets',
			'qinqin Russian grammar drills',
			'qinqin Portuguese grammar drills',
			'qinqin Spanish grammar drills',
			'qinqin French grammar drills',
			'qinqin Italian grammar drills',
			'qinqin Malay grammar drills',
			'qinqin Korean grammar drills',
			'qinqin German grammar drills',
			'qinqin sound pairs',
			'qinqin similar words'
		]);
	});
});

describe('declared credits', () => {
	const all = [...coreCredits, ...coreFeatures.flatMap((feature) => featureDef(feature.id).sources ?? [])];

	it('use only https upstream links and notices that parse to https links', () => {
		for (const credit of all) {
			const view = creditView(credit);
			if (credit.url) expect(view.href, credit.name).toBeDefined();
			for (const paragraph of view.paragraphs) {
				for (const part of paragraph.parts) {
					if (part.type === 'link') expect(part.href.startsWith('https://')).toBe(true);
					else expect(part.text, credit.name).not.toMatch(/\]\(/);
				}
			}
		}
	});

	it('point licence texts at files that ship in apps/web/static', async () => {
		const shipped = import.meta.glob('../../../static/*', { query: '?url', import: 'default' });
		const names = new Set(Object.keys(shipped).map((path) => `/${path.split('/').pop()}`));
		const paths = all.flatMap((credit) => (credit.licenseTexts ?? []).map((text) => text.path));
		expect(paths.sort()).toEqual([
			'/ANTHROPIC-SDK-GO-LICENSE.TXT',
			'/FIGTREE-OFL.TXT',
			'/LEPTONICA-LICENSE.TXT',
			'/LUCIDE-LICENSE.TXT',
			'/OPENCC-APACHE-2.0.TXT',
			'/OPENCC-JS-LICENSE.TXT',
			'/OPENJPEG-LICENSE.TXT',
			'/PDFIUM-JBIG2-LICENSE.TXT',
			'/PDFJS-CMAPS-LICENSE.TXT',
			'/PDFJS-LICENSE.TXT',
			'/PDFJS-OPENJPEG-LICENSE.TXT',
			'/QINQIN-LICENSE.TXT',
			'/TESSERACT-APACHE-2.0.TXT',
			'/UQR-LICENSE.TXT'
		]);
		for (const path of paths) {
			expect(localLicensePath(path)).toBe(path);
			expect(names.has(path), path).toBe(true);
		}
	});

	it('credit each piece of material once', () => {
		const names = all.map((credit) => credit.name.toLowerCase());
		expect(new Set(names).size).toBe(names.length);
	});
});

describe('sentencePackSources', () => {
	it('turns the public list into pack rows with the stated credits', () => {
		const rows = packTable(
			'sentences',
			sentencePackSources([
				{
					packId: 'a',
					name: 'A',
					version: '1',
					language: 'es',
					license: 'CC BY 4.0',
					attribution: 'X',
					notice: 'Careful.'
				},
				{ packId: 'b', name: 'B', version: '2', language: 'es', license: 'MIT', attribution: 'Y', notice: '' }
			])
		);
		expect(rows.rows.map((r) => [r.key, r.name, r.license, r.attribution])).toEqual([
			[0, 'A', 'CC BY 4.0', 'X'],
			[1, 'B', 'MIT', 'Y']
		]);
		expect(rows.notes.map((n) => n.id)).toEqual(['note-sentences-0']);
	});
	it('is empty for no packs', () => {
		expect(sentencePackSources([])).toEqual([]);
	});
});

describe('componentsSection', () => {
	const pack = {
		packId: 'kanjivg-components',
		name: 'KanjiVG components',
		version: 'r20260714',
		language: 'ja',
		license: 'CC BY-SA 3.0',
		attribution: 'KanjiVG © Ulrich Apel',
		notice: 'Derived from [KanjiVG](https://kanjivg.tagaini.net).'
	};
	it('is hidden without packs and without an error', () => {
		expect(componentsSection([], '').show).toBe(false);
	});
	it('shows the stated credits and the notice of each pack', () => {
		const s = componentsSection([pack], '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['KanjiVG components', 'ja', 'r20260714', 'CC BY-SA 3.0', 'KanjiVG © Ulrich Apel']
		]);
		expect(s.table.notes).toHaveLength(1);
		expect(s.table.notes[0].id).toBe('note-components-0');
	});
	it('shows on an error so the retry is reachable', () => {
		expect(componentsSection([], 'down').show).toBe(true);
	});
});

describe('lemmaSection', () => {
	const pack = {
		packId: 'ja-lemma',
		name: 'Japanese lemmatizer rules',
		version: '2026-11-22',
		language: 'ja',
		license: 'CC0-1.0',
		attribution: 'Written for qinqin',
		notice: 'Written for qinqin, [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).'
	};
	it('is hidden without packs and without an error', () => {
		expect(lemmaSection([], '').show).toBe(false);
	});
	it('shows the stated credits and the notice of each pack', () => {
		const s = lemmaSection([pack], '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['Japanese lemmatizer rules', 'ja', '2026-11-22', 'CC0-1.0', 'Written for qinqin']
		]);
		expect(s.table.notes[0].id).toBe('note-lemma-0');
	});
	it('shows on an error so the retry is reachable', () => {
		expect(lemmaSection([], 'down').show).toBe(true);
	});
});

describe('fontsSection', () => {
	const kai = (weight: string) => ({
		packId: 'klee-one',
		face: 'kai' as const,
		script: 'Jpan' as const,
		original: 'Klee One',
		weight,
		style: 'normal',
		license: 'OFL-1.1',
		attribution: 'Klee One by Fontworks',
		slices: [{ url: `/fonts/${'a'.repeat(64)}.woff2`, unicodeRange: 'U+4E00' }]
	});
	const list = {
		faces: [kai('400'), kai('600')],
		packs: [
			{
				packId: 'klee-one',
				name: 'qinqin Kai JP (Klee One, subset)',
				version: '1.100-q1',
				license: 'OFL-1.1',
				attribution: 'Klee One by Fontworks (SIL OFL 1.1)',
				notice: 'qinqin Kai JP is a modified version of Klee One.'
			}
		]
	};
	it('is hidden without packs and without an error, shown on an error', () => {
		expect(fontsSection({ faces: [], packs: [] }, '').show).toBe(false);
		expect(fontsSection({ faces: [], packs: [] }, 'down').show).toBe(true);
	});
	it('credits each pack with its licence link, notice and the face it modifies', () => {
		const s = fontsSection(list, '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['qinqin Kai JP (Klee One, subset)', 'ja', '1.100-q1', 'OFL-1.1', 'Klee One by Fontworks (SIL OFL 1.1)']
		]);
		expect(s.table.notes).toHaveLength(1);
		expect(s.licenseHref[0]).toBe('https://openfontlicense.org/');
		expect(s.modified).toEqual([
			'qinqin Kai JP (Klee One, subset): a modified (subset, renamed) version of Klee One'
		]);
		expect(s.latinPacks).toBe(false);
	});
	it('a Latin reading font pack (#234) is unmodified: no "modified" line, no study language, the reading note', () => {
		const legible = {
			...kai('400'),
			packId: 'atkinson-hyperlegible',
			face: 'legible' as const,
			script: 'Latn' as const,
			original: 'Atkinson Hyperlegible'
		};
		const s = fontsSection(
			{
				faces: [...list.faces, legible],
				packs: [
					...list.packs,
					{
						packId: 'atkinson-hyperlegible',
						name: 'Atkinson Hyperlegible',
						version: '1.006',
						license: 'OFL-1.1',
						attribution: 'Braille Institute',
						notice: ''
					}
				]
			},
			''
		);
		expect(s.table.rows.map((r) => [r.name, r.language])).toEqual([
			['qinqin Kai JP (Klee One, subset)', 'ja'],
			['Atkinson Hyperlegible', '']
		]);
		expect(s.modified).toHaveLength(1);
		expect(s.latinPacks).toBe(true);
	});
	it('a Cyrillic font pack (#713) is not a modified version and is not a Latin reading font; its language is Russian', () => {
		const ptSans = {
			...kai('400'),
			packId: 'pt-sans',
			face: 'sans' as const,
			script: 'Cyrl' as const,
			original: 'PT Sans'
		};
		const s = fontsSection(
			{
				faces: [...list.faces, ptSans, { ...ptSans, style: 'italic' }],
				packs: [
					...list.packs,
					{
						packId: 'pt-sans',
						name: 'PT Sans',
						version: '2.003',
						license: 'OFL-1.1',
						attribution: 'ParaType',
						notice: ''
					}
				]
			},
			''
		);
		expect(s.table.rows.map((r) => [r.name, r.language])).toEqual([
			['qinqin Kai JP (Klee One, subset)', 'ja'],
			['PT Sans', 'ru']
		]);
		expect(s.modified).toHaveLength(1);
		expect(s.latinPacks).toBe(false);
	});
	it('the IPA font pack (#739) is a modified version, not a Latin reading font, and of no one language', () => {
		const ipa = {
			...kai('100 900'),
			packId: 'noto-sans-ipa',
			face: 'ipa' as const,
			script: 'Latn' as const,
			original: 'Noto Sans'
		};
		const s = fontsSection(
			{
				faces: [...list.faces, ipa],
				packs: [
					...list.packs,
					{
						packId: 'noto-sans-ipa',
						name: 'qinqin IPA (Noto Sans, subset)',
						version: '2.015-q1',
						license: 'OFL-1.1',
						attribution: 'Noto Sans by The Noto Project Authors',
						notice: ''
					}
				]
			},
			''
		);
		expect(s.table.rows.map((r) => [r.name, r.language])).toEqual([
			['qinqin Kai JP (Klee One, subset)', 'ja'],
			['qinqin IPA (Noto Sans, subset)', '']
		]);
		expect(s.modified).toEqual([
			expect.stringContaining('Klee One'),
			'qinqin IPA (Noto Sans, subset): a modified (subset, renamed) version of Noto Sans'
		]);
		expect(s.latinPacks).toBe(false);
	});
});

describe('strokesSection', () => {
	const pack = {
		packId: 'hanzi-writer-strokes',
		name: 'Hanzi Writer stroke data',
		version: '0.2.0',
		languages: ['zh'],
		license: 'Arphic Public License',
		attribution: 'Make Me a Hanzi, hanzi-writer-data',
		notice: 'Derived from [Make Me a Hanzi](https://github.com/skishore/makemeahanzi).'
	};
	it('is hidden without packs and without an error, shown on an error', () => {
		expect(strokesSection([], '').show).toBe(false);
		expect(strokesSection([], 'down').show).toBe(true);
	});
	it('shows licence, attribution and notice, and links the Arphic text that ships with the app', async () => {
		const s = strokesSection([pack], '');
		expect(s.table.rows.map((r) => [r.name, r.license, r.attribution])).toEqual([
			['Hanzi Writer stroke data', 'Arphic Public License', 'Make Me a Hanzi, hanzi-writer-data']
		]);
		expect(s.table.notes[0].id).toBe('note-strokes-0');
		expect(s.licenseHref).toEqual({ 0: '/ARPHICPL.TXT' });
		const shipped = import.meta.glob('../../../static/*', { query: '?url', import: 'default' });
		expect(Object.keys(shipped).map((p) => `/${p.split('/').pop()}`)).toContain('/ARPHICPL.TXT');
		expect(localLicensePath('/ARPHICPL.TXT')).toBe('/ARPHICPL.TXT');
	});
	it('takes the typography language from the first of the pack languages', () => {
		const s = strokesSection([{ ...pack, languages: ['ja', 'zh'] }], '');
		expect(s.table.rows[0].language).toBe('ja');
		expect(strokesSection([{ ...pack, languages: [] }], '').table.rows[0].language).toBe('');
	});
	it('links nothing for another licence', () => {
		expect(strokesSection([{ ...pack, license: 'MIT' }], '').licenseHref).toEqual({});
	});
});

describe('the app credits no longer carry the stroke data', () => {
	it('lists no hanzi-writer-data credit (the stroke packs are credited from the server)', () => {
		expect(coreCredits.map((c) => c.name)).not.toContain('hanzi-writer-data');
		expect(coreCredits.map((c) => c.name)).toContain('hanzi-writer');
	});
});

describe('themesSection', () => {
	const themes = [
		{ id: 'catppuccin-latte', name: 'Latte', family: 'Catppuccin' },
		{ id: 'catppuccin-mocha', name: 'Mocha', family: 'Catppuccin' },
		{ id: 'paper', name: 'Paper', family: '' }
	];
	const packs = [
		{
			packId: 'catppuccin',
			name: 'Catppuccin',
			version: '1.0',
			license: 'MIT',
			attribution: '© 2021 Catppuccin',
			notice: 'Colours from [the palette](https://github.com/catppuccin/palette).',
			licenseText: 'MIT License\n\nCopyright (c) 2021 Catppuccin\n',
			builtin: true,
			themes: ['catppuccin-latte', 'catppuccin-mocha']
		},
		{
			packId: 'paper-themes',
			name: 'Paper themes',
			version: '2',
			license: 'MIT',
			attribution: 'Paper',
			notice: '',
			licenseText: '',
			builtin: false,
			themes: ['paper', 'gone']
		}
	];

	it('lists every pack in the answer order with its theme names and whether it is built in', () => {
		const out = themesSection({ themes, packs }, '');
		expect(out.show).toBe(true);
		expect(out.table.rows.map((r) => [r.name, r.license, r.attribution])).toEqual([
			['Catppuccin', 'MIT', '© 2021 Catppuccin'],
			['Paper themes', 'MIT', 'Paper']
		]);
		expect(out.themeNames).toEqual({ 0: 'Latte, Mocha', 1: 'Paper' });
		expect(out.builtin).toEqual({ 0: true, 1: false });
		// The full licence texts the answer carries (built-in packs).
		expect(out.licenseTexts).toEqual([
			{ key: 0, label: 'Catppuccin: MIT license text', text: 'MIT License\n\nCopyright (c) 2021 Catppuccin\n' }
		]);
		expect(out.table.notes).toHaveLength(1);
	});

	it('shows on an error so the retry is reachable, and hides with nothing listed', () => {
		expect(themesSection({ themes: [], packs: [] }, 'down').show).toBe(true);
		expect(themesSection({ themes: [], packs: [] }, '').show).toBe(false);
	});
});

describe('originsSection', () => {
	const pack = {
		packId: 'han-origins-wiktionary',
		name: 'Wiktionary character origins',
		version: '2026-11-29',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'Wiktionary contributors',
		notice: 'Character origins from [Wiktionary](https://en.wiktionary.org).'
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(originsSection([], '').show).toBe(false);
		expect(originsSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice", () => {
		const s = originsSection([pack], '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['Wiktionary character origins', 'zh', '2026-11-29', 'CC BY-SA 4.0', 'Wiktionary contributors']
		]);
		expect(s.table.notes).toHaveLength(1);
		expect(s.table.notes[0].id).toBe('note-origins-0');
	});
});

describe('glyphFormsSection (#312)', () => {
	const pack = {
		packId: 'glyph-forms',
		name: 'Historical character forms',
		version: '2026-12-16',
		license: 'Per file: public domain, CC0, CC BY or CC BY-SA',
		attribution: 'Ancient Chinese characters project, Wikimedia Commons',
		notice: 'Drawings from [Wikimedia Commons](https://commons.wikimedia.org).',
		forms: 3,
		characters: 2
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(glyphFormsSection([], '').show).toBe(false);
		expect(glyphFormsSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice, without a language", () => {
		const s = glyphFormsSection([pack], '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license])).toEqual([
			['Historical character forms', '', '2026-12-16', pack.license]
		]);
		expect(s.table.notes[0].id).toBe('note-glyph-forms-0');
	});
});

describe('pitchSection (#182)', () => {
	const pack = {
		packId: 'unidic-pitch',
		name: 'UniDic accent types',
		version: '2.1.2',
		language: 'ja',
		license: 'BSD-3-Clause',
		attribution: 'UniDic 2.1.2, © The UniDic Consortium (NINJAL)',
		notice: 'The accent types of [UniDic](https://clrd.ninjal.ac.jp/unidic/).'
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(pitchSection([], '').show).toBe(false);
		expect(pitchSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice", () => {
		const s = pitchSection([pack], '');
		expect(s.show).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['UniDic accent types', 'ja', '2.1.2', 'BSD-3-Clause', 'UniDic 2.1.2, © The UniDic Consortium (NINJAL)']
		]);
		expect(s.table.notes[0].id).toBe('note-pitch-0');
	});
});

describe('familiesSection', () => {
	const pack = {
		packId: 'de-families',
		name: 'German word families (Wiktionary)',
		version: '2026-12-24',
		language: 'de',
		license: 'CC BY-SA 4.0',
		attribution: 'English Wiktionary contributors',
		notice: 'Which German word is made from which, from [English Wiktionary](https://en.wiktionary.org).'
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(familiesSection([], '').show).toBe(false);
		expect(familiesSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice", () => {
		const s = familiesSection([pack], '');
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['German word families (Wiktionary)', 'de', '2026-12-24', 'CC BY-SA 4.0', 'English Wiktionary contributors']
		]);
		expect(s.table.notes[0].id).toBe('note-families-0');
	});
});

describe('collocationsSection', () => {
	const pack = {
		packId: 'ja-collocations',
		name: 'Japanese words that go together (JMdict)',
		version: '2026-12-25',
		language: 'ja',
		license: 'CC BY-SA 4.0',
		attribution: 'EDRDG',
		notice: 'Phrases like 電話を切る.'
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(collocationsSection([], '').show).toBe(false);
		expect(collocationsSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice", () => {
		const s = collocationsSection([pack], '');
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['Japanese words that go together (JMdict)', 'ja', '2026-12-25', 'CC BY-SA 4.0', 'EDRDG']
		]);
		expect(s.table.notes[0].id).toBe('note-collocations-0');
	});
});

describe('sayingsSection', () => {
	const pack = {
		packId: 'zh-sayings',
		name: 'Chinese sayings and idioms (Wiktionary)',
		version: '2026-12-25',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'English Wiktionary contributors',
		notice: 'Chengyu and proverbs from [English Wiktionary](https://en.wiktionary.org).'
	};
	it('is hidden without packs and without an error, and shown on an error', () => {
		expect(sayingsSection([], '').show).toBe(false);
		expect(sayingsSection([], 'Could not load.').show).toBe(true);
	});
	it("shows each pack's credits and its notice", () => {
		const s = sayingsSection([pack], '');
		expect(s.table.rows.map((r) => [r.name, r.language, r.license])).toEqual([
			['Chinese sayings and idioms (Wiktionary)', 'zh', 'CC BY-SA 4.0']
		]);
		expect(s.table.notes[0].id).toBe('note-sayings-0');
	});
});

describe('speechSection (the natural voice)', () => {
	const status = {
		enabled: true,
		maxTextRunes: 200,
		languages: [
			{
				lang: 'ja',
				voices: ['female' as const, 'male' as const],
				pack: {
					id: 'kokoro-ja',
					version: '1.0-1939ad2a',
					licence: 'Apache-2.0 AND BSD-3-Clause',
					attribution: 'Kokoro-82M v1.0 by hexgrad'
				},
				packs: {}
			},
			{
				lang: 'de',
				voices: ['female' as const, 'male' as const],
				pack: {
					id: 'piper-de-kerstin',
					version: '1',
					licence: 'CC0-1.0 AND CC-BY-4.0',
					attribution: 'Kerstin'
				},
				packs: {
					female: {
						id: 'piper-de-kerstin',
						version: '1',
						licence: 'CC0-1.0 AND CC-BY-4.0',
						attribution: 'Kerstin'
					},
					male: { id: 'piper-de-thorsten', version: '1', licence: 'CC0-1.0', attribution: 'Thorsten' }
				}
			}
		]
	};
	it('lists each pack the server speaks with (one per Piper voice), its licence and attribution as stated', () => {
		const s = speechSection(status, speechCredits);
		expect(s.offered).toBe(true);
		expect(s.table.rows.map((r) => [r.name, r.language, r.version, r.license, r.attribution])).toEqual([
			['kokoro-ja', 'ja', '1.0-1939ad2a', 'Apache-2.0 AND BSD-3-Clause', 'Kokoro-82M v1.0 by hexgrad'],
			['piper-de-kerstin', 'de', '1', 'CC0-1.0 AND CC-BY-4.0', 'Kerstin'],
			['piper-de-thorsten', 'de', '1', 'CC0-1.0', 'Thorsten']
		]);
	});
	it('offers no table when the voice is off or unknown, and always keeps the credits', () => {
		for (const off of [null, { ...status, enabled: false }, { ...status, languages: [] }]) {
			const s = speechSection(off, speechCredits);
			expect(s.offered).toBe(false);
			expect(s.table.rows).toEqual([]);
			expect(s.credits.map((c) => c.name)).toEqual(speechCredits.map((c) => c.name));
		}
	});
	it('credits the models, the front ends and the engine, each with a licence, and none under Built into the app', () => {
		expect(speechCredits.map((c) => c.name)).toEqual([
			'Kokoro-82M',
			'misaki',
			'PaddleSpeech',
			'cutlet',
			'jpreprocess',
			'naist-jdic',
			'espeak-ng',
			'ONNX Runtime',
			'ort'
		]);
		for (const c of speechCredits) {
			expect(c.license, c.name).toBeTruthy();
			expect(c.attribution, c.name).toBeTruthy();
			expect(c.notice, c.name).toBeTruthy();
		}
		const core = new Set(coreCredits.map((c) => c.name));
		for (const c of speechCredits) expect(core.has(c.name), c.name).toBe(false);
	});
	it('agrees with docs/sources.md: its "Speech packs" section names every credit', () => {
		const doc = readFileSync(join(__dirname, '../../../../../docs/sources.md'), 'utf8');
		const start = doc.indexOf('## Speech packs');
		expect(start).toBeGreaterThan(-1);
		const rest = doc.slice(start + 3);
		const section = rest.slice(0, rest.search(/^## /m));
		for (const c of speechCredits) expect(section, c.name).toContain(c.name);
	});
});
