import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/characters.ts', () => ({ fetchCharacters: vi.fn() }));
vi.mock('#lib/api/schemes.ts', () => ({ fetchSchemeCharacters: vi.fn(), getSchemes: vi.fn() }));
vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyData: vi.fn()
}));
vi.mock('#lib/studycore/entriesCache.ts', () => ({
	fillMissingWrittenProgressively: vi.fn(async (cards: unknown[]) => ({ cards, unresolvedCards: 0 }))
}));
vi.mock('#lib/studycore/mastery.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/mastery.ts')>()),
	masteryForChars: vi.fn()
}));

import { fetchCharacters } from '#lib/api/characters.ts';
import { fetchSchemeCharacters, getSchemes } from '#lib/api/schemes.ts';
import { masteryForChars, type CharMastery } from '#lib/studycore/mastery.ts';
import { loadStudyData } from '#lib/studycore/data.ts';
import CharactersPage from './+page.svelte';
import charGrid from '#lib/stats/map/CharGrid.svelte?raw';
import cellTip from '#lib/stats/map/CellTip.svelte?raw';
import pageSource from './+page.svelte?raw';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const CHARS = [
	{ i: 1, c: '一', t: 1, r: 'yī', m: 'one' },
	{ i: 2, c: '二', t: 1, r: 'èr', m: 'two' },
	{ i: 3, c: '三', t: 1, r: 'sān', m: 'three' },
	{ i: 4, c: '四', t: 1, r: 'sì', m: 'four' },
	{ i: 5, c: '五', t: 1, r: 'wǔ', m: 'five' }
];

const SCORES = [0, 10, 30, 60, 90];

function mastery(): Map<string, CharMastery> {
	return new Map(CHARS.map((char, index) => [char.c, { score: SCORES[index], stage: 'none', reviewedCards: 0 }]));
}

function select(id: number | null, language = 'zh'): void {
	ctx.session.workspaces.set({
		list: [],
		current: id === null ? null : ({ id, language, name: `w${id}` } as never)
	});
}

beforeEach(() => {
	localStorage.clear();
	select(1);
	vi.mocked(fetchCharacters).mockResolvedValue({ chars: CHARS, count: CHARS.length });
	vi.mocked(getSchemes).mockResolvedValue([{ id: 7, name: 'HSK 3.0', unit: 'level', language: 'zh', levels: [] }]);
	vi.mocked(loadStudyData).mockResolvedValue({
		decks: [],
		cards: [],
		reviews: [],
		merged: 0,
		grammarRuns: [],
		courseEvents: []
	});
	vi.mocked(masteryForChars).mockReturnValue(mastery());
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
	select(null);
});

async function ready(): Promise<HTMLElement> {
	const { container } = render(CharactersPage, { context: ctx.context });
	await screen.findByRole('button', { name: 'Change' });
	await waitFor(() => expect(container.querySelectorAll('.cell').length).toBeGreaterThan(0));
	return container;
}

const HSK_SCHEMES = [
	{
		id: 7,
		name: 'HSK 3.0 (characters)',
		unit: 'character',
		language: 'zh',
		packId: 'hsk-chars',
		levels: [
			{ id: 70, name: 'HSK 1', ord: 0 },
			{ id: 71, name: 'HSK 2', ord: 1 }
		]
	},
	{
		id: 8,
		name: 'HSK 3.0 (words)',
		unit: 'word',
		language: 'zh',
		packId: 'hsk-words',
		levels: [{ id: 80, name: 'HSK 1 words', ord: 0 }]
	}
];
const HSK_MEMBERS = [
	{ levelId: 70, name: 'HSK 1', chars: new Set(['一', '二']) },
	{ levelId: 71, name: 'HSK 2', chars: new Set(['三']) }
];

/** A Chinese workspace with the HSK packs installed and these settings. */
function hsk(settings: Record<string, unknown> = {}, schemes = true): void {
	ctx.session.workspaces.set({ list: [], current: { id: 1, language: 'zh', name: 'w1', settings } as never });
	if (schemes) vi.mocked(getSchemes).mockResolvedValue(HSK_SCHEMES);
	vi.mocked(fetchSchemeCharacters).mockResolvedValue(HSK_MEMBERS);
}

function merge(target: unknown, patch: unknown): unknown {
	if (typeof patch !== 'object' || patch === null || Array.isArray(patch)) return patch;
	const out: Record<string, unknown> =
		typeof target === 'object' && target !== null && !Array.isArray(target)
			? { ...(target as Record<string, unknown>) }
			: {};
	for (const [key, value] of Object.entries(patch)) {
		if (value === null) delete out[key];
		else out[key] = merge(out[key], value);
	}
	return out;
}

/** setSettings as the server answers it: the patch merged into the workspace (RFC 7396). */
function saving() {
	return vi.spyOn(ctx.session.workspaces, 'setSettings').mockImplementation(async (id, patch) => {
		const current = ctx.session.workspaces.current!;
		const next = { ...current, settings: merge(current.settings ?? {}, patch) } as typeof current;
		ctx.session.workspaces.set({ list: [], current: next });
		return next;
	});
}

const cells = (container: HTMLElement) => [...container.querySelectorAll('.cell')].map((c) => c.textContent?.trim());
const groupLabels = (container: HTMLElement) => [...container.querySelectorAll('.group h3')].map((h) => h.textContent);
const head = (container: HTMLElement) => container.querySelector('.head h2')?.textContent;

async function openSheet(): Promise<HTMLElement> {
	await fireEvent.click(screen.getByRole('button', { name: 'Change' }));
	return screen.findByRole('dialog', { name: 'Which characters the map shows' });
}

describe('Progress → Characters (#363)', () => {
	it('cells are stage marks with the st-* class per stage, and their accessible name says the stage', async () => {
		const container = await ready();
		const marks = [...container.querySelectorAll<HTMLElement>('.cell')];
		const stages = marks.map((cell) => [...cell.classList].find((name) => name.startsWith('st-')));
		expect(stages).toEqual(['st-none', 'st-new', 'st-learning', 'st-young', 'st-mastered']);
		expect(marks.map((cell) => cell.getAttribute('aria-label'))).toEqual([
			'一, not studied',
			'二, new',
			'三, learning',
			'四, young',
			'五, mastered'
		]);
		expect(marks.every((cell) => cell.querySelector('.bar')?.getAttribute('aria-hidden') === 'true')).toBe(true);
	});

	it("a cell opens the character's stats page (#399; the tip is a tooltip and holds no link)", async () => {
		const container = await ready();
		const marks = [...container.querySelectorAll<HTMLAnchorElement>('.cell')];
		expect(marks.every((cell) => /^\/entry\/\d+\/stats$/.test(cell.getAttribute('href') ?? ''))).toBe(true);
	});

	it('the key names every stage, not yet studied first', async () => {
		await ready();
		const key = screen.getByRole('list', { name: 'Stages' });
		expect([...key.querySelectorAll('li')].map((li) => li.textContent?.trim())).toEqual([
			'Not studied',
			'New',
			'Learning',
			'Young',
			'Mature',
			'Mastered'
		]);
	});

	it('goes by HSK in a Chinese workspace: the head counts Mature or better, groups by level (#163)', async () => {
		hsk();
		const container = await ready();
		await waitFor(() => expect(cells(container)).toEqual(['一', '二', '三']));
		expect(head(container)).toBe('HSK 3.0 (characters) · 0 of 3 down');
		expect(groupLabels(container)).toEqual(['HSK 1', 'HSK 2']);
		const sheet = await openSheet();
		const by = within(sheet).getByRole('radiogroup', { name: 'Group by' });
		expect(
			within(by)
				.getAllByRole('radio')
				.map((r) => r.textContent?.trim())
		).toEqual(['Common', 'HK primary grade', 'Strokes', 'HSK 3.0 (characters)', 'HSK 3.0 (words)']);
		expect(within(by).getByRole('radio', { name: 'HSK 3.0 (characters)' }).getAttribute('aria-checked')).toBe(
			'true'
		);
		expect(
			within(sheet)
				.getByRole('switch', { name: /Include characters outside HSK 3.0 \(characters\)/ })
				.getAttribute('aria-checked')
		).toBe('false');
	});

	it('Include characters outside adds an Outside group and is saved in the workspace settings', async () => {
		hsk();
		const save = saving();
		const container = await ready();
		await waitFor(() => expect(cells(container)).toHaveLength(3));
		const sheet = await openSheet();
		await fireEvent.click(within(sheet).getByRole('switch', { name: /Include characters outside/ }));
		expect(save).toHaveBeenCalledWith(1, { masteryMap: { includeOutside: true } });
		await waitFor(() => expect(cells(container)).toEqual(['一', '二', '三', '四', '五']));
		expect(groupLabels(container)).toEqual(['HSK 1', 'HSK 2', 'Outside HSK 3.0 (characters)']);
		expect(head(container)).toBe('HSK 3.0 (characters) · 1 of 5 down');
	});

	it('the study levels limit the map and name the set; the last one cannot be switched off', async () => {
		hsk();
		const save = saving();
		const container = await ready();
		const sheet = await openSheet();
		const levels = within(sheet).getByRole('group', { name: 'Study levels' });
		const one = within(levels).getByRole('checkbox', { name: 'HSK 1' }) as HTMLInputElement;
		const two = within(levels).getByRole('checkbox', { name: 'HSK 2' }) as HTMLInputElement;
		expect([one.checked, two.checked]).toEqual([true, true]);
		await fireEvent.click(one);
		expect(save).toHaveBeenCalledWith(1, { masteryMap: { levels: { 'hsk-chars': [1] } } });
		await waitFor(() => expect(cells(container)).toEqual(['三']));
		expect(head(container)).toBe('HSK 2 · 0 of 1 down');
		await waitFor(() => expect(two.disabled).toBe(true));
		await fireEvent.click(one);
		expect(save).toHaveBeenLastCalledWith(1, { masteryMap: { levels: { 'hsk-chars': null } } });
		await waitFor(() => expect(cells(container)).toEqual(['一', '二', '三']));
	});

	it('a built-in grading shows every character, without study levels or the outside switch', async () => {
		hsk({ masteryMap: { grading: 'strokes', includeOutside: false } });
		const container = await ready();
		await waitFor(() => expect(cells(container)).toHaveLength(5));
		const sheet = await openSheet();
		expect(within(sheet).getByRole('radio', { name: 'Strokes' }).getAttribute('aria-checked')).toBe('true');
		expect(within(sheet).queryByRole('group', { name: 'Study levels' })).toBeNull();
		expect(within(sheet).queryByRole('switch')).toBeNull();
	});

	it('choosing a grading saves it; an uninstalled one falls back to HSK, no HSK to Common', async () => {
		hsk({ masteryMap: { grading: 'pack:gone' } });
		const save = saving();
		const container = await ready();
		const sheet = await openSheet();
		expect(within(sheet).getByRole('radio', { name: 'HSK 3.0 (characters)' }).getAttribute('aria-checked')).toBe(
			'true'
		);
		await fireEvent.click(within(sheet).getByRole('radio', { name: 'Common' }));
		expect(save).toHaveBeenCalledWith(1, { masteryMap: { grading: 'common' } });
		await waitFor(() => expect(cells(container)).toHaveLength(5));
		cleanup();
		vi.mocked(getSchemes).mockResolvedValue([]);
		hsk({ masteryMap: { grading: 'pack:hsk-chars' } }, false);
		await ready();
		const again = await openSheet();
		expect(within(again).getByRole('radio', { name: 'Common' }).getAttribute('aria-checked')).toBe('true');
	});

	it('a Japanese workspace goes by JLPT', async () => {
		select(1, 'ja');
		vi.mocked(getSchemes).mockResolvedValue([
			{
				id: 9,
				name: 'Jōyō kanji by school grade',
				unit: 'character',
				language: 'ja',
				packId: 'joyo-grades',
				levels: [{ id: 90, name: 'Grade 1', ord: 0 }]
			},
			{
				id: 10,
				name: 'JLPT kanji (approximate)',
				unit: 'character',
				language: 'ja',
				packId: 'jlpt-kanji',
				levels: [{ id: 100, name: 'N5', ord: 0 }]
			}
		]);
		vi.mocked(fetchSchemeCharacters).mockResolvedValue([{ levelId: 100, name: 'N5', chars: new Set(['一']) }]);
		const container = await ready();
		expect(cells(container)).toEqual(['一']);
		const sheet = await openSheet();
		expect(
			within(sheet).getByRole('radio', { name: 'JLPT kanji (approximate)' }).getAttribute('aria-checked')
		).toBe('true');
		expect(within(sheet).queryByRole('radio', { name: 'Jōyō kanji by school grade' })).toBeNull();
	});

	it('a failed save says so in the sheet and puts the choice back', async () => {
		hsk();
		vi.spyOn(ctx.session.workspaces, 'setSettings').mockRejectedValue(new Error('offline'));
		const container = await ready();
		await waitFor(() => expect(cells(container)).toHaveLength(3));
		const sheet = await openSheet();
		const outside = within(sheet).getByRole('switch', { name: /Include characters outside/ });
		await fireEvent.click(outside);
		expect((await within(sheet).findByRole('alert')).textContent).toContain('Could not save the map settings.');
		await waitFor(() => expect(outside.getAttribute('aria-checked')).toBe('false'));
		expect(cells(container)).toHaveLength(3);
	});

	it('a late level answer never replaces a newer grading', async () => {
		hsk();
		const seven = HSK_MEMBERS;
		const eight = [{ levelId: 80, name: 'HSK 1 words', chars: new Set(['四', '五']) }];
		let releaseSeven!: (levels: typeof seven) => void;
		const firstSeven = new Promise<typeof seven>((resolve) => (releaseSeven = resolve));
		let calls = 0;
		vi.mocked(fetchSchemeCharacters).mockImplementation((_cache, id) => {
			if (id === 8) return Promise.resolve(eight);
			calls += 1;
			return calls === 1 ? firstSeven : Promise.resolve(seven);
		});
		saving();
		const { container } = render(CharactersPage, { context: ctx.context });
		await screen.findByRole('button', { name: 'Change' });
		const sheet = await openSheet();
		await fireEvent.click(within(sheet).getByRole('radio', { name: 'HSK 3.0 (words)' }));
		await waitFor(() => expect(cells(container)).toEqual(['四', '五']));
		releaseSeven(seven);
		await new Promise((resolve) => setTimeout(resolve, 0));
		expect(cells(container)).toEqual(['四', '五']);
	});

	it('a group shows its first two rows until Show all', async () => {
		const many = Array.from({ length: 25 }, (_, i) => ({
			i: 100 + i,
			c: String.fromCodePoint(0x4e00 + 100 + i),
			t: 1
		}));
		vi.mocked(fetchCharacters).mockResolvedValue({ chars: many, count: many.length });
		vi.mocked(masteryForChars).mockReturnValue(new Map());
		const container = await ready();
		expect(cells(container)).toHaveLength(20);
		const more = screen.getByRole('button', { name: 'Show all 25' });
		expect(more.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(more);
		await waitFor(() => expect(cells(container)).toHaveLength(25));
		await fireEvent.click(screen.getByRole('button', { name: 'Show fewer' }));
		await waitFor(() => expect(cells(container)).toHaveLength(20));
	});

	it('the stage choice and the search narrow every group', async () => {
		const container = await ready();
		const choice = screen.getByRole('radiogroup', { name: 'Show stage' });
		await fireEvent.click(within(choice).getByRole('radio', { name: 'Not studied' }));
		await waitFor(() => expect(cells(container)).toEqual(['一']));
		await fireEvent.click(within(choice).getByRole('radio', { name: 'All' }));
		await waitFor(() => expect(cells(container)).toHaveLength(5));
		expect(screen.getByRole('searchbox', { name: 'Search' })).toBeTruthy();
	});

	it('a direct visit outside Han languages keeps the not-Han note and the Overview link', async () => {
		select(1, 'es');
		render(CharactersPage, { context: ctx.context });

		expect(await screen.findByText('The character map is for Chinese and Japanese workspaces.')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'See the Overview' }).getAttribute('href')).toBe('/stats');
		expect(fetchCharacters).not.toHaveBeenCalled();
		expect(loadStudyData).not.toHaveBeenCalled();
	});
});

describe("the map's stage marks (source checks)", () => {
	const COLOUR_TOKEN = /^--(accent|bad|warn|good|raised|chrome|grade|primary|highlight)/;
	const tokens = (source: string): string[] => [
		...new Set([...source.matchAll(/var\((--[\w-]+)/g)].map((m) => m[1]))
	];

	it.each([
		['CharGrid', charGrid],
		['CellTip', cellTip]
	])('%s paints with the stage colours and neutral tokens only', (_name, source) => {
		expect(tokens(source).filter((token) => COLOUR_TOKEN.test(token))).toEqual([]);
	});

	it('a cell is the glyph in --text over its stage bar; not studied is a muted glyph with no bar', () => {
		expect(charGrid).toMatch(/\.cell\s*\{[^}]*color:\s*var\(--text\)/);
		expect(charGrid).toMatch(/\.st-none\s*\{[^}]*color:\s*var\(--readable-muted\)/);
		expect(charGrid).toMatch(/\.st-new \.bar,\s*\.st-learning \.bar\s*\{[^}]*var\(--stage-learning\)/);
		expect(charGrid).not.toMatch(/\.st-none \.bar/);
	});

	it('has a forced-colours block where the bar’s length tells the stage', () => {
		expect(charGrid).toMatch(/@media \(forced-colors: active\)/);
		expect(charGrid).toMatch(/color:\s*CanvasText/);
	});

	it('the page’s text weights follow the design (800 at most)', () => {
		for (const source of [pageSource, charGrid, cellTip]) {
			const css = source.slice(source.indexOf('<style>'));
			expect(css).not.toMatch(/font-weight:\s*(bolder|900)/);
		}
	});
});
