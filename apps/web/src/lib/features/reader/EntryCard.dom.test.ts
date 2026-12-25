import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import source from './EntryCard.svelte?raw';
import EntryCard from './EntryCard.svelte';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import type { Workspace } from '#lib/api/types.ts';

function sense(dictionaryId: number, gloss: string) {
	return { dictionaryId, dictionaryName: `d${dictionaryId}`, pos: [], tags: [], glosses: [gloss], xrefs: [] };
}

const result = {
	entryId: 5,
	kind: 'word',
	term: '你好',
	reading: 'nǐ hǎo',
	forms: [],
	readings: [],
	matched: '你好',
	start: 0,
	end: 2,
	reasons: [],
	tags: [],
	frequencies: [],
	levels: [],
	senses: [sense(1, 'hello'), sense(2, 'greeting')],
	pri: 0
} as unknown as LookupResult;

afterEach(cleanup);

describe('EntryCard folded senses (#789)', () => {
	it('"Show more senses" names the strongest mark it hides', () => {
		const rude = {
			...result,
			senses: [
				sense(1, 'to finish, to end'),
				sense(1, '(vulgar, slang) to come, to cum'),
				sense(1, '(derogatory, ethnic slur) Russian (person)')
			]
		} as unknown as LookupResult;
		render(EntryCard, { result: rude, lang: 'ru', textLang: 'ru' });
		expect(screen.getByRole('button', { name: 'Show 2 more senses · slur' })).toBeTruthy();
	});

	it('names nothing when only plain senses are behind it', () => {
		render(EntryCard, { result, lang: 'zh', textLang: 'zh' });
		expect(screen.getByRole('button', { name: 'Show 1 more sense' })).toBeTruthy();
	});
});

describe('EntryCard hidden dictionaries', () => {
	it('hides senses of hidden dictionaries until revealed by button', async () => {
		render(EntryCard, { result, lang: 'zh', textLang: 'zh', hidden: new Set([2]) });
		expect(screen.queryByText(/greeting/)).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 from hidden dictionaries' }));
		expect(screen.getByText(/greeting/)).toBeTruthy();
	});

	it('shows senses with a note when every dictionary is hidden', () => {
		render(EntryCard, { result, lang: 'zh', textLang: 'zh', hidden: new Set([1, 2]) });
		expect(screen.getByText(/hello/)).toBeTruthy();
		expect(screen.getByText('Shown although its dictionaries are hidden in this workspace')).toBeTruthy();
	});

	it('shows the top dictionary, the next one behind "more", named once both show (#503)', async () => {
		const { container } = render(EntryCard, { result, lang: 'zh', textLang: 'zh' });
		expect(screen.getByText(/hello/)).toBeTruthy();
		expect(screen.queryByText(/greeting/)).toBeNull();
		expect(container.querySelector('.dictionary')).toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 more sense' }));
		const items = [...container.querySelectorAll('ol.senses > li')].map((li) =>
			li.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(items).toEqual(['d1 hello', 'd2 greeting']);
	});
});

describe('EntryCard in the lighter style (#102)', () => {
	const rich = {
		...result,
		levels: [{ scheme: 'HSK', level: '3' }],
		frequencies: [{ packId: 1, packName: 'SUBTLEX', rank: 1200 }]
	} as unknown as LookupResult;

	it('shows the term, the reading in the accent class, the tags (level before frequency), numbered glosses and the source line (#362)', () => {
		const { container } = render(EntryCard, { result: rich, lang: 'zh', textLang: 'zh-Hans' });
		const term = container.querySelector('.term')!;
		expect(term.textContent?.trim()).toBe('你好');
		expect(term.getAttribute('lang')).toBe('zh-Hans');
		expect(container.querySelector('.reading')?.classList.contains('accent')).toBe(true);
		const tags = within(screen.getByRole('list', { name: 'Tags' }))
			.getAllByRole('listitem')
			.map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(tags[0]).toBe('HSK 3');
		expect(tags[1]).toContain('1,200');
		expect(container.querySelector('ol.senses')).toBeTruthy();
		// The top dictionary's sense; the second dictionary's behind "more" (#503).
		expect(container.querySelectorAll('ol.senses > li')).toHaveLength(1);
		expect(screen.getByRole('button', { name: 'Show 1 more sense' })).toBeTruthy();
		expect(container.querySelector('.source')?.textContent).toContain('d1 · d2');
	});

	it('the source line comes after the glosses', () => {
		const { container } = render(EntryCard, { result: rich, lang: 'zh', textLang: 'zh-Hans' });
		const senses = container.querySelector('ol.senses')!;
		const source = container.querySelector('.source')!;
		expect(senses.compareDocumentPosition(source) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});
});

describe('EntryCard Japanese word (#102)', () => {
	it('shows the reading as ruby in the reading accent and weight 500', () => {
		const word = {
			...result,
			term: '食べる',
			reading: 'たべる',
			readings: [],
			levels: []
		} as unknown as LookupResult;
		const { container } = render(EntryCard, { result: word, lang: 'ja', textLang: 'ja' });
		const rt = container.querySelector('rt')!;
		expect(rt.textContent).toBe('たべる');
		// A Japanese word has no separate reading line: the ruby is the reading.
		expect(container.querySelector('.reading')).toBeNull();
		const style = source.slice(source.indexOf('<style>'));
		expect(style).toMatch(/rt\s*\{[^}]*color:\s*var\(--reading-accent\)/);
		expect(style).toMatch(/rt\s*\{[^}]*font-weight:\s*var\(--weight-medium\)/);
	});
});

describe('EntryCard and hidden romanisation (#284)', () => {
	function withWorkspace(language: string, settings: Record<string, unknown>) {
		const ctx = testContext();
		const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
		updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
		return ctx.context;
	}

	it('shows no pinyin in the popup while pinyin is hidden', () => {
		const { container } = render(EntryCard, {
			props: { result, lang: 'zh', textLang: 'zh' },
			context: withWorkspace('zh', { romanisation: { pinyin: 'never' } })
		});
		expect(container.querySelector('.reading')).toBeNull();
		expect(container.textContent).not.toContain('nǐ hǎo');
		expect(screen.getByText(/hello/)).toBeTruthy();
	});

	it('shows the pinyin when the switch is Always', () => {
		const { container } = render(EntryCard, {
			props: { result, lang: 'zh', textLang: 'zh' },
			context: withWorkspace('zh', {})
		});
		expect(container.querySelector('.reading')?.textContent).toBe('nǐ hǎo');
	});
});

// #345: 鸡's slang gloss is listed last and only after "Show 1 more sense", marked.
describe('EntryCard folds slang and vulgar senses', () => {
	const ji = {
		...result,
		term: '鸡',
		senses: [
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				pos: [],
				tags: [],
				glosses: ['fowl', 'chicken', '(slang) prostitute'],
				xrefs: []
			},
			{
				dictionaryId: 1,
				dictionaryName: 'CC-CEDICT',
				pos: [],
				tags: [],
				glosses: ['variant of 雞|鸡[ji1]'],
				xrefs: []
			}
		]
	} as unknown as LookupResult;

	it('shows the everyday senses first and the vulgar one behind the button, which names it (#789)', async () => {
		const { container } = render(EntryCard, { result: ji, lang: 'zh', textLang: 'zh' });
		const items = () =>
			[...container.querySelectorAll('ol.senses > li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(items()).toEqual(['fowl; chicken', 'variant of 雞|鸡[ji1]']);
		await fireEvent.click(screen.getByRole('button', { name: 'Show 1 more sense · vulgar' }));
		expect(items()).toEqual(['fowl; chicken', 'variant of 雞|鸡[ji1]', 'vulgar (slang) prostitute']);
	});
});

describe('EntryCard rich glosses and nested lookups', () => {
	// A monolingual dictionary (大辞林 as a Yomitan zip) writes structured glosses: their Japanese text is what a
	// learner looks up next, with Shift, inside the popup.
	const mono = {
		...result,
		term: '様子',
		reading: 'ようす',
		matched: '様子',
		senses: [
			{
				...sense(7, '物事の状態やありさま'),
				rich: {
					glosses: [
						[
							'物事の',
							{ tag: 'ruby', content: ['状態', { tag: 'rt', content: ['じょうたい'] }] },
							'やありさま'
						]
					]
				}
			},
			{ ...sense(8, 'appearance'), rich: { glosses: [['appearance']] } }
		]
	} as unknown as LookupResult;

	it('marks a rich gloss with Han or kana as a scan region in the lookup language', () => {
		const { container } = render(EntryCard, { result: mono, lang: 'ja', textLang: 'ja' });
		const regions = [...container.querySelectorAll('[data-scan]')];
		const region = regions.find((r) => r.textContent?.includes('ありさま'));
		expect(region?.getAttribute('data-scan')).toBe('ja');
		expect(region?.getAttribute('lang')).toBe('ja');
		expect(region?.querySelector('rt')?.textContent).toBe('じょうたい');
	});

	it('leaves a rich gloss without Han or kana unscannable, as a plain English gloss', () => {
		const { container } = render(EntryCard, { result: mono, lang: 'ja', textLang: 'ja' });
		const regions = [...container.querySelectorAll('[data-scan]')];
		expect(regions.some((r) => r.textContent?.includes('appearance'))).toBe(false);
	});
});

describe('EntryCard of a word without a meaning (#710)', () => {
	it('says that the word has no meaning yet', () => {
		const word = {
			...result,
			term: 'замок',
			reading: 'замо́к',
			senses: [
				{ dictionaryId: 7, dictionaryName: 'Russian words', pos: ['noun'], tags: [], glosses: [], xrefs: [] }
			]
		} as unknown as LookupResult;
		const { container } = render(EntryCard, { result: word, lang: 'ru', textLang: 'ru' });
		expect(screen.getByText('No meaning in English yet.')).toBeTruthy();
		expect(container.querySelector('ol.senses')).toBeNull();
	});
});

describe('EntryCard of a Russian word (#719)', () => {
	const A = '\u0301';
	const ru = (patch: Partial<LookupResult>) =>
		({
			...result,
			term: 'книга',
			reading: `кни${A}га`,
			readings: [{ type: 'stress', value: `кни${A}га`, plain: 'книга', flags: [] }],
			matched: 'книгами',
			reasons: ['instrumental plural'],
			stressed: [{ text: `кни${A}гами`, reason: 'instrumental plural' }],
			senses: [sense(1, 'book')],
			...patch
		}) as LookupResult;

	it('draws the stress over the headword and the inflected form; the text stays as written', () => {
		const { container } = render(EntryCard, { result: ru({}), lang: 'ru', textLang: 'ru' });
		const term = container.querySelector('.term');
		expect(term?.textContent?.trim()).toBe('книга');
		expect(term?.querySelector('.stress-mark')?.textContent).toBe('и');
		const inflected = container.querySelector('.inflected');
		expect(inflected?.textContent?.replace(/\s+/g, ' ').trim()).toBe('книгами instrumental plural');
		expect(inflected?.querySelector('.stress-mark')?.textContent).toBe('и');
		expect(container.textContent).not.toContain(A);
		// The form is named once: not again as a tag.
		expect(screen.getAllByText(/instrumental plural/)).toHaveLength(1);
	});

	it('lists the stressed spellings of an ambiguous headword and draws none in it', () => {
		const { container } = render(EntryCard, {
			result: ru({
				term: 'замок',
				matched: 'замок',
				reasons: [],
				stressed: undefined,
				readings: [
					{ type: 'stress', value: `за${A}мок`, plain: 'замок', flags: [] },
					{ type: 'stress', value: `замо${A}к`, plain: 'замок', flags: [] }
				]
			}),
			lang: 'ru',
			textLang: 'ru'
		});
		expect(container.querySelector('.term .stress-mark')).toBeNull();
		const line = container.querySelector('.reading');
		expect(line?.textContent?.replace(/\s+/g, ' ').trim()).toBe('замок · замок');
		expect([...(line?.querySelectorAll('.stress-mark') ?? [])].map((m) => m.textContent)).toEqual(['а', 'о']);
	});
});

describe('EntryCard German nouns (usability run 2026-12-24)', () => {
	const noun = (readings: { type: string; value: string }[]) =>
		({
			...result,
			term: 'Abteil',
			matched: 'Abteil',
			readings,
			senses: [sense(1, 'compartment')]
		}) as unknown as LookupResult;

	it('shows the article before the noun', () => {
		render(EntryCard, {
			result: noun([{ type: 'article', value: 'das Abteil, die Abteile' }]),
			lang: 'de',
			textLang: 'de'
		});
		expect(document.querySelector('.term')?.textContent?.replace(/\s+/gu, ' ').trim()).toBe('das Abteil');
	});

	it('names both articles of a noun of two genders, and none without an article line', () => {
		render(EntryCard, {
			result: noun([
				{ type: 'article', value: 'der Gehalt, die Gehalte' },
				{ type: 'article', value: 'das Gehalt, die Gehälter' }
			]),
			lang: 'de',
			textLang: 'de'
		});
		expect(document.querySelector('.lead-article')?.textContent).toBe('der/das');
		cleanup();
		render(EntryCard, { result: noun([]), lang: 'de', textLang: 'de' });
		expect(document.querySelector('.lead-article')).toBeNull();
	});
});
