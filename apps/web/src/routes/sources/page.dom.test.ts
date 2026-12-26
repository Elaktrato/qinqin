import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

vi.mock('$app/state', () => import('#lib/testing/appState.svelte.ts'));
vi.mock('$app/navigation', () => ({ goto: vi.fn(() => Promise.resolve()) }));

import { primaryActions } from '#lib/ui/testing/primary.ts';
import Page from './+page.svelte';

const pack = {
	packId: 'kanjivg-components',
	name: 'KanjiVG components',
	version: 'r20260714',
	language: 'ja',
	license: 'CC BY-SA 3.0',
	attribution: 'KanjiVG © Ulrich Apel (https://kanjivg.tagaini.net)',
	notice: 'A component index derived from KanjiVG.'
};

let components: () => Response;
let originPacks: () => Response;
let pitchPacks: () => Response;
let familyPacks: () => Response;
let sayingPacks: () => Response;
let collocationPacks: () => Response;
let lemmaPacks: () => Response;
let strokes: () => Response;
let imagePacks: () => Response;
let themesAnswer: () => Response;
let fonts: () => Response;
const fontsAsked = vi.fn();
let speech: () => Response;
const speechAsked = vi.fn();

const fontList = {
	faces: [
		{
			packId: 'klee-one',
			face: 'kai',
			script: 'Jpan',
			original: 'Klee One',
			weight: '400',
			style: 'normal',
			license: 'OFL-1.1',
			attribution: 'Klee One by Fontworks',
			slices: []
		}
	],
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

const strokePack = {
	packId: 'hanzi-writer-strokes',
	name: 'Hanzi Writer stroke data',
	version: '0.2.0',
	languages: ['zh'],
	license: 'Arphic Public License',
	attribution: 'Make Me a Hanzi, hanzi-writer-data',
	notice: 'Stroke order data derived from Make Me a Hanzi.'
};

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });
}

beforeEach(() => {
	components = () => json([pack]);
	originPacks = () => json([]);
	pitchPacks = () => json([]);
	familyPacks = () => json([]);
	sayingPacks = () => json([]);
	collocationPacks = () => json([]);
	lemmaPacks = () =>
		json([
			{
				packId: 'ja-lemma',
				name: 'Japanese lemmatizer rules',
				version: '2026-11-22',
				language: 'ja',
				license: 'CC0-1.0',
				attribution: 'Rule table written for qinqin',
				notice: ''
			}
		]);
	strokes = () => json([strokePack]);
	imagePacks = () => json([]);
	themesAnswer = () =>
		json({
			themes: [],
			packs: [
				{
					packId: 'catppuccin',
					name: 'Catppuccin',
					version: '1.0',
					license: 'MIT',
					attribution: '© 2021 Catppuccin',
					notice: '',
					licenseText: 'MIT License\n\nPermission is hereby granted, free of charge',
					builtin: true,
					themes: ['catppuccin-latte']
				},
				{
					packId: 'paper-themes',
					name: 'Paper themes',
					version: '2',
					license: 'CC0-1.0',
					attribution: 'Paper',
					notice: '',
					builtin: false,
					themes: []
				}
			]
		});
	fonts = () => json(fontList);
	fontsAsked.mockClear();
	speech = () => json({ enabled: false, languages: [], maxTextRunes: 200 });
	speechAsked.mockClear();
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: RequestInfo | URL) => {
			const path = new URL(String(input), 'http://localhost').pathname;
			if (path === '/api/component-packs') return components();
			if (path === '/api/origin-packs') return originPacks();
			if (path === '/api/pitch-packs') return pitchPacks();
			if (path === '/api/family-packs') return familyPacks();
			if (path === '/api/saying-packs') return sayingPacks();
			if (path === '/api/collocation-packs') return collocationPacks();
			if (path === '/api/lemma-packs') return lemmaPacks();
			if (path === '/api/stroke-packs') return strokes();
			if (path === '/api/image-packs') return imagePacks();
			if (path === '/api/themes') return themesAnswer();
			if (path === '/api/speech') {
				speechAsked();
				return speech();
			}
			if (path === '/api/fonts') {
				fontsAsked();
				return fonts();
			}
			return json([]);
		})
	);
});

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
	localStorage.removeItem('qinqin.token');
});

describe('sources in the lighter look (#106)', () => {
	// The page and the components it draws its tables, notes and credits with (lib/sources, #477).
	const files = [
		join(__dirname, '+page.svelte'),
		...['PackTableView', 'PackNotes', 'CreditList', 'NoticeParagraphs'].map((name) =>
			join(__dirname, '../../lib/sources', `${name}.svelte`)
		)
	].map((file) => readFileSync(file, 'utf8'));
	const source = files.join('\n');
	const css = files.map((text) => text.slice(text.indexOf('<style>'))).join('\n');

	it('every table is a .ui-table inside a named scroll region, and no view has a primary action', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		render(Page);
		await screen.findByRole('heading', { name: 'Themes' });
		await waitFor(() => expect(document.querySelectorAll('table').length).toBeGreaterThan(2));
		for (const table of document.querySelectorAll('table')) {
			expect(table.classList.contains('ui-table')).toBe(true);
			expect(table.querySelector('th[scope="col"]')).toBeTruthy();
		}
		const wraps = document.querySelectorAll('.ui-table-scroll');
		expect(wraps.length).toBe(document.querySelectorAll('table').length);
		for (const wrap of wraps) {
			expect(wrap.getAttribute('tabindex')).toBe('0');
			expect(wrap.getAttribute('role')).toBe('region');
			expect(wrap.getAttribute('aria-labelledby')).toBeTruthy();
		}
		expect(primaryActions(document.body)).toHaveLength(0);
	});

	it("keeps the sections and their ids in today's order", async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		const ids = [...document.querySelectorAll('section h2[id]')].map((h) => h.id);
		const order = [
			'sources-dictionaries',
			'sources-frequency',
			'sources-levels',
			'sources-grammar',
			'sources-core'
		];
		const seen = ids.filter((id) => order.includes(id));
		expect(seen).toEqual(order);
	});

	it('links are underlined reading-colour text links, tables have no box, credits are hairline rows', () => {
		expect(css).toMatch(/a\s*\{[^}]*color:\s*var\(--reading-accent\)/);
		expect(css).toMatch(/a\s*\{[^}]*text-decoration:\s*underline/);
		expect(css).not.toMatch(/text-transform:\s*uppercase/);
		// The tables scroll in the shared .ui-table-scroll box (app.css, #296), which has no border of its own.
		expect(source).toMatch(/class="ui-table-scroll"/);
		expect(css).not.toMatch(/\.ui-table-scroll\s*\{[^}]*border:/);
		expect(css).toMatch(/\.credit\s*\+\s*\.credit\s*\{[^}]*border-top:\s*1px solid var\(--hair\)/);
		expect(css).toMatch(/\.notes dd\s*\{[^}]*border-inline-start:\s*1px solid var\(--hair\)/);
	});

	it('table cells read alike: the row header keeps the cell size, licences get a line, attributions wrap', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		render(Page);
		await screen.findByRole('heading', { name: 'Themes' });
		await waitFor(() => expect(document.querySelectorAll('tbody tr').length).toBeGreaterThan(2));
		// Every pack row marks its licence and attribution cells, whole text kept.
		for (const row of document.querySelectorAll('tbody tr')) {
			if (!row.querySelector('th[scope="row"].name')) continue;
			expect(row.querySelectorAll('td.licence')).toHaveLength(1);
			expect(row.querySelectorAll('td.attribution')).toHaveLength(1);
		}
		const credit = [...document.querySelectorAll('td')].find((td) => td.textContent?.trim() === pack.attribution);
		expect(credit?.classList.contains('attribution')).toBe(true);
		// The row header drops the column header's label size and colour, and no longer refuses to wrap.
		expect(css).toMatch(/\.name\s*\{[^}]*font-size:\s*inherit/);
		expect(css).toMatch(/\.name\s*\{[^}]*color:\s*inherit/);
		expect(css).not.toMatch(/\.name\s*\{[^}]*white-space:\s*nowrap/);
		expect(css).toMatch(/\.name\s*\{[^}]*min-inline-size:/);
		expect(css).toMatch(/\.licence\s*\{[^}]*min-inline-size:/);
		expect(css).toMatch(/\.attribution\s*\{[^}]*overflow-wrap:\s*anywhere/);
	});
});

describe('sources page: character components', () => {
	it('lists the pack with its licence, attribution and notice', async () => {
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Character components' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getAllByText('KanjiVG components').length).toBeGreaterThan(0));
		expect(within(section).getByText('CC BY-SA 3.0')).toBeTruthy();
		expect(within(section).getByText(/Ulrich Apel/)).toBeTruthy();
		expect(within(section).getByText('A component index derived from KanjiVG.')).toBeTruthy();
	});

	it('shows an error line with a retry on failure', async () => {
		components = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Character components' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		components = () => json([pack]);
		await fireEvent.click(within(section).getByRole('button', { name: 'Retry' }));
		await waitFor(() => {
			const again = screen.getByRole('heading', { name: 'Character components' }).closest('section')!;
			expect(within(again).getAllByText('KanjiVG components').length).toBeGreaterThan(0);
		});
	});

	it('is hidden when no components pack is installed', async () => {
		components = () => json([]);
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Character components' })).toBeNull();
	});
});

describe('sources page: character origins (#230)', () => {
	const origins = {
		packId: 'han-origins-wiktionary',
		name: 'Wiktionary character origins',
		version: '2026-11-29',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'Wiktionary contributors',
		notice: 'Character origins from the Chinese entries of Wiktionary.'
	};

	it("lists the pack with its licence, attribution and the pack's notice", async () => {
		originPacks = () => json([origins]);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Character origins' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('Wiktionary character origins').length).toBeGreaterThan(0)
		);
		expect(within(section).getByText('CC BY-SA 4.0')).toBeTruthy();
		expect(within(section).getByText('Wiktionary contributors')).toBeTruthy();
		expect(within(section).getByText('Character origins from the Chinese entries of Wiktionary.')).toBeTruthy();
	});

	it('is hidden when no origins pack is installed', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Character origins' })).toBeNull();
	});
});

describe('sources page: pitch accent (#182)', () => {
	const unidic = {
		packId: 'unidic-pitch',
		name: 'UniDic accent types',
		version: '2.1.2',
		language: 'ja',
		license: 'BSD-3-Clause',
		attribution: 'UniDic 2.1.2, © The UniDic Consortium (NINJAL)',
		notice: 'The accent types of UniDic 2.1.2.'
	};

	it("lists the pack with its licence, attribution and the pack's notice", async () => {
		pitchPacks = () => json([unidic]);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Pitch accent' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getAllByText('UniDic accent types').length).toBeGreaterThan(0));
		expect(within(section).getByText('BSD-3-Clause')).toBeTruthy();
		expect(within(section).getByText('UniDic 2.1.2, © The UniDic Consortium (NINJAL)')).toBeTruthy();
		expect(within(section).getByText('The accent types of UniDic 2.1.2.')).toBeTruthy();
	});

	it('is hidden when no pitch pack is installed', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Pitch accent' })).toBeNull();
	});
});

describe('sources page: word families', () => {
	const de = {
		packId: 'de-families',
		name: 'German word families (Wiktionary)',
		version: '2026-12-24',
		language: 'de',
		license: 'CC BY-SA 4.0',
		attribution: 'English Wiktionary contributors, extracted by wiktextract via kaikki.org',
		notice: 'Which German word is made from which.'
	};

	it("lists the pack with its licence, attribution and the pack's notice", async () => {
		familyPacks = () => json([de]);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Word families' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('German word families (Wiktionary)').length).toBeGreaterThan(0)
		);
		expect(within(section).getByText('CC BY-SA 4.0')).toBeTruthy();
		expect(within(section).getByText('Which German word is made from which.')).toBeTruthy();
	});

	it('is hidden when no word family pack is installed', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Word families' })).toBeNull();
	});
});

describe('sources page: words that go together', () => {
	const zh = {
		packId: 'zh-collocations',
		name: 'Chinese words that go together (Wiktionary)',
		version: '2026-12-25',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'English Wiktionary contributors, extracted by wiktextract via kaikki.org',
		notice: 'Typical phrases of Chinese words.'
	};

	it("lists the pack with its licence, attribution and the pack's notice", async () => {
		collocationPacks = () => json([zh]);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Words that go together' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('Chinese words that go together (Wiktionary)').length).toBeGreaterThan(
				0
			)
		);
		expect(within(section).getByText('CC BY-SA 4.0')).toBeTruthy();
		expect(within(section).getByText('Typical phrases of Chinese words.')).toBeTruthy();
	});

	it('shows an error line with a retry on failure', async () => {
		collocationPacks = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Words that go together' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		expect(within(section).getByRole('button', { name: 'Retry' })).toBeTruthy();
	});

	it('is hidden when no collocation pack is installed', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Words that go together' })).toBeNull();
	});
});

describe('sources page: sayings and idioms', () => {
	const zh = {
		packId: 'zh-sayings',
		name: 'Chinese sayings and idioms (Wiktionary)',
		version: '2026-12-25',
		language: 'zh',
		license: 'CC BY-SA 4.0',
		attribution: 'English Wiktionary contributors, extracted by wiktextract via kaikki.org',
		notice: 'Chengyu and proverbs with their meanings.'
	};

	it("lists the pack with its licence and the pack's notice", async () => {
		sayingPacks = () => json([zh]);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Sayings and idioms' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('Chinese sayings and idioms (Wiktionary)').length).toBeGreaterThan(0)
		);
		expect(within(section).getByText('CC BY-SA 4.0')).toBeTruthy();
		expect(within(section).getByText('Chengyu and proverbs with their meanings.')).toBeTruthy();
	});

	it('shows an error line with a retry on failure', async () => {
		sayingPacks = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Sayings and idioms' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		expect(within(section).getByRole('button', { name: 'Retry' })).toBeTruthy();
	});

	it('is hidden when no saying pack is installed', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Sayings and idioms' })).toBeNull();
	});
});

describe('sources page: lemmatizer rules', () => {
	it('lists each rule-table pack with its licence and attribution', async () => {
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Lemmatizer rules' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('Japanese lemmatizer rules').length).toBeGreaterThan(0)
		);
		expect(within(section).getByText('CC0-1.0')).toBeTruthy();
		expect(within(section).getByText('Rule table written for qinqin')).toBeTruthy();
	});

	it('shows an error line with a retry on failure', async () => {
		lemmaPacks = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Lemmatizer rules' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		lemmaPacks = () => json([]);
		await fireEvent.click(within(section).getByRole('button', { name: 'Retry' }));
		await waitFor(() => expect(screen.queryByRole('heading', { name: 'Lemmatizer rules' })).toBeNull());
	});

	it('is hidden when no rule-table pack is installed', async () => {
		lemmaPacks = () => json([]);
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Lemmatizer rules' })).toBeNull();
	});
});

describe('sources page: stroke packs', () => {
	it('lists each stroke pack with licence, attribution, notice and the Arphic text link', async () => {
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Stroke data' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getAllByText('Hanzi Writer stroke data').length).toBeGreaterThan(0));
		expect(within(section).getByText(/Make Me a Hanzi, hanzi-writer-data/)).toBeTruthy();
		expect(within(section).getByText('Stroke order data derived from Make Me a Hanzi.')).toBeTruthy();
		expect(within(section).getByRole('link', { name: 'Arphic Public License' }).getAttribute('href')).toBe(
			'/ARPHICPL.TXT'
		);
	});

	it('no longer lists the stroke data under Built into the app', async () => {
		render(Page);
		const core = screen.getByRole('list', { name: 'Built into the app' });
		expect(within(core).queryByRole('heading', { name: 'hanzi-writer-data' })).toBeNull();
		expect(within(core).getByRole('heading', { name: 'hanzi-writer' })).toBeTruthy();
	});

	it('shows an error with a retry, and hides when no pack is installed', async () => {
		strokes = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const section = (await screen.findByRole('heading', { name: 'Stroke data' })).closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		cleanup();
		strokes = () => json([]);
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Stroke data' })).toBeNull();
	});
});

describe('sources page: pictures (#216)', () => {
	const openmoji = {
		packId: 'images-openmoji',
		name: 'OpenMoji pictures (black outline)',
		version: '17.0.0',
		languages: ['ja', 'zh'],
		license: 'CC BY-SA 4.0',
		attribution:
			'All emojis designed by OpenMoji – the open-source emoji and icon project. License: CC BY-SA 4.0 (https://openmoji.org)',
		notice: 'Pictures: the black-outline SVG files of OpenMoji.',
		pictureCount: 962,
		mappingCount: 3172
	};

	it('credits each images pack with the licence text link and the pack credit line', async () => {
		imagePacks = () => json([openmoji]);
		render(Page);
		const section = (await screen.findByRole('heading', { name: 'Pictures' })).closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('OpenMoji pictures (black outline)').length).toBeGreaterThan(0)
		);
		expect(within(section).getByText(/All emojis designed by OpenMoji/)).toBeTruthy();
		expect(within(section).getByRole('link', { name: 'CC BY-SA 4.0' }).getAttribute('href')).toBe(
			'https://creativecommons.org/licenses/by-sa/4.0/'
		);
		expect(within(section).getByText('Pictures: the black-outline SVG files of OpenMoji.')).toBeTruthy();
	});

	it('shows an error with a retry, and hides when no pack is installed', async () => {
		imagePacks = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const section = (await screen.findByRole('heading', { name: 'Pictures' })).closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		cleanup();
		imagePacks = () => json([]);
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Pictures' })).toBeNull();
	});
});

describe('sources page: font packs', () => {
	it('credits each installed font pack for a signed-in visitor, with the face it modifies', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Fonts' });
		const section = heading.closest('section')!;
		await waitFor(() =>
			expect(within(section).getAllByText('qinqin Kai JP (Klee One, subset)').length).toBeGreaterThan(0)
		);
		expect(within(section).getByRole('link', { name: 'OFL-1.1' }).getAttribute('href')).toBe(
			'https://openfontlicense.org/'
		);
		expect(within(section).getByText('qinqin Kai JP is a modified version of Klee One.')).toBeTruthy();
		expect(within(section).getByText(/a modified \(subset, renamed\) version of Klee One/)).toBeTruthy();
	});

	it('asks nothing and shows nothing when signed out (the list needs a session)', async () => {
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await new Promise((r) => setTimeout(r, 0));
		expect(fontsAsked).not.toHaveBeenCalled();
		expect(screen.queryByRole('heading', { name: 'Fonts' })).toBeNull();
	});

	it('is hidden when no font pack is installed', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		fonts = () => json({ faces: [], packs: [] });
		render(Page);
		await screen.findByRole('heading', { name: 'Frequency lists' });
		await waitFor(() => expect(fontsAsked).toHaveBeenCalled());
		await new Promise((r) => setTimeout(r, 0));
		expect(screen.queryByRole('heading', { name: 'Fonts' })).toBeNull();
	});
});

describe('sources page: the reader sources are core credits (v0.4.0)', () => {
	it('lists Aozora Bunko, Project Gutenberg and opencc-js under Built into the app, with both opencc licence texts', async () => {
		render(Page);
		const core = screen.getByRole('list', { name: 'Built into the app' });
		for (const name of ['Aozora Bunko', 'Project Gutenberg', 'opencc-js']) {
			expect(within(core).getByRole('heading', { name })).toBeTruthy();
		}
		const mit = within(core)
			.getAllByRole('link', { name: 'MIT license text' })
			.map((a) => a.getAttribute('href'));
		expect(mit).toContain('/OPENCC-JS-LICENSE.TXT');
		expect(within(core).getByRole('link', { name: 'Apache-2.0 license text' }).getAttribute('href')).toBe(
			'/OPENCC-APACHE-2.0.TXT'
		);
		// No plugin section for the reader any more.
		expect(screen.queryByRole('list', { name: 'Reader sources' })).toBeNull();
	});
});

describe('sources page: themes', () => {
	it('credits every theme pack, the built-in ones marked', async () => {
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Themes' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByText('Paper themes')).toBeTruthy());
		const builtin = within(section).getByRole('row', { name: /Catppuccin/ });
		expect(within(builtin).getByText('Built into the app')).toBeTruthy();
		const installed = within(section).getByRole('row', { name: /Paper themes/ });
		expect(within(installed).getByText('Installed on this server')).toBeTruthy();
		expect(within(installed).getByText('CC0-1.0')).toBeTruthy();
		// The built-in pack's full licence text, behind a disclosure.
		const summary = within(section).getByText('Catppuccin: MIT license text');
		expect(summary.tagName).toBe('SUMMARY');
		expect(summary.closest('details')!.textContent).toContain('Permission is hereby granted, free of charge');
		expect(within(section).queryByText(/Paper themes: .* license text/)).toBeNull();
	});

	it('shows an error line with a retry on failure', async () => {
		themesAnswer = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Themes' });
		await waitFor(() => expect(within(heading.closest('section')!).getByRole('alert')).toBeTruthy());
	});
});

describe('sources page: the natural voice', () => {
	const offered = {
		enabled: true,
		maxTextRunes: 200,
		languages: [
			{
				lang: 'ja',
				voices: ['female', 'male'],
				pack: {
					id: 'kokoro-ja',
					version: '1.0-1939ad2a',
					licence: 'Apache-2.0 AND BSD-3-Clause',
					attribution: 'Kokoro-82M v1.0 by hexgrad (ONNX: onnx-community); naist-jdic (NAIST) via jpreprocess'
				}
			}
		]
	};

	it('lists the speech packs the server offers, with their licence and attribution as stated, at #sources-speech', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		speech = () => json(offered);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Natural voice' });
		expect(heading.id).toBe('sources-speech');
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByText('kokoro-ja')).toBeTruthy());
		expect(within(section).getByText('Apache-2.0 AND BSD-3-Clause')).toBeTruthy();
		expect(within(section).getByText(offered.languages[0].pack.attribution)).toBeTruthy();
	});

	it('credits the models, the front ends and the engine, and none of them under Built into the app', async () => {
		render(Page);
		const list = await screen.findByRole('list', { name: 'Models, front ends and engine' });
		for (const name of [
			'Kokoro-82M',
			'misaki',
			'PaddleSpeech',
			'cutlet',
			'jpreprocess',
			'naist-jdic',
			'ONNX Runtime',
			'ort'
		]) {
			expect(within(list).getByRole('heading', { name })).toBeTruthy();
		}
		expect(within(list).getByRole('link', { name: 'Koniwa' }).getAttribute('href')).toBe(
			'https://github.com/koniwa/koniwa'
		);
		const core = screen.getByRole('list', { name: 'Built into the app' });
		expect(within(core).queryByRole('heading', { name: 'misaki' })).toBeNull();
	});

	it('says so when the server offers no natural voice, and asks nothing when signed out', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		render(Page);
		await waitFor(() => expect(speechAsked).toHaveBeenCalled());
		expect(await screen.findByText('This server offers no natural voice at the moment.')).toBeTruthy();
		cleanup();
		localStorage.removeItem('qinqin.token');
		speechAsked.mockClear();
		render(Page);
		expect(await screen.findByText('Sign in to see the speech packs this server uses.')).toBeTruthy();
		expect(speechAsked).not.toHaveBeenCalled();
	});

	it('shows an error line with a retry on failure', async () => {
		localStorage.setItem('qinqin.token', 'tok');
		speech = () => json({ error: 'x', message: 'down' }, 500);
		render(Page);
		const heading = await screen.findByRole('heading', { name: 'Natural voice' });
		const section = heading.closest('section')!;
		await waitFor(() => expect(within(section).getByRole('alert')).toBeTruthy());
		speech = () => json(offered);
		await fireEvent.click(within(section).getByRole('button', { name: 'Retry' }));
		await waitFor(() => expect(within(section).getByText('kokoro-ja')).toBeTruthy());
	});
});
