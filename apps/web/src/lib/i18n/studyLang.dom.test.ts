import { testContext, type TestContext } from '#lib/testing/context.ts';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, beforeEach } from 'vitest';
import type { Entry, Workspace } from '#lib/api/types.ts';
import type { FlowItem } from '#lib/features/flashcards/session/cardFlow.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import BrowseList from '#lib/features/flashcards/browse/BrowseList.svelte';
import { makeRow } from '#lib/features/flashcards/browse/browseRows.ts';
import { romanisationView } from '#lib/languages/useRomanisation.ts';
import { ROMANISATION_DEFAULTS } from '#lib/languages/romanisation.ts';
import ToneCard from '#lib/features/flashcards/cards/ToneCard.svelte';
import CardHarness from '#lib/features/flashcards/face/testing/CardHarness.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

// Study text carries the study language, interface text the document's (spec "lang and dir attributes"): the
// closest [lang] of a written form is the workspace's; interface text has none of its own.

const src = resolve(__dirname, '../..');
const read = (rel: string) => readFileSync(resolve(src, rel), 'utf8');

function workspace(language: string): Workspace {
	return { id: 1, language, name: '', createdAt: 't' } as unknown as Workspace;
}

afterEach(() => {
	cleanup();
	ctx.session.workspaces.set({ list: [], current: null });
});

describe('the card browser list (the lang="zh" bug)', () => {
	it('a Japanese workspace tags its words ja, and the interface text has no lang of its own', async () => {
		const card: StudyCard = {
			id: 'c-vocab-1',
			kind: 'vocab',
			entryId: 1,
			written: '食べる',
			deckIds: ['general'],
			createdAt: '2026-01-01T00:00:00.000Z'
		};
		const row = makeRow({ card, base: null, schedule: null, lastMs: null, lapses: 0, reviews: 0, buried: false });
		render(BrowseList, {
			props: {
				rows: [row],
				wide: false,
				selecting: false,
				selected: new Set<string>(),
				language: 'ja',
				roman: romanisationView(() => ROMANISATION_DEFAULTS),
				dayEnv: { today: '2026-01-01', dayOf: () => '2026-01-01' },
				deckName: () => 'General',
				sort: 'added',
				dir: 'desc',
				showReading: true,
				onsort: () => {},
				onopen: () => {},
				ontoggle: () => {},
				onlongpress: () => {}
			},
			context: ctx.context
		});
		const word = screen.getByText('食べる');
		expect(word.closest('[lang]')?.getAttribute('lang')).toBe('ja');
		expect(screen.getByText(/Vocab/).closest('[lang]')).toBeNull();
	});
});

describe('ToneCard', () => {
	const entry = {
		id: 1,
		language: 'zh',
		kind: 'word',
		written: '你好',
		readings: [{ type: 'pinyin', value: 'nǐ hǎo', plain: 'ni3hao3', ord: 0 }],
		attrs: {},
		radicalId: null
	} as unknown as Entry;
	const item = { cardId: 'c', entryId: 1, kind: 'tone', virtual: true } as unknown as FlowItem;

	it('follows a traditional-script workspace (zh-Hant), not a fixed zh', () => {
		ctx.session.workspaces.set({ list: [workspace('zh-Hant')], current: workspace('zh-Hant') });
		// A card renders inside the study face (#101).
		render(CardHarness, {
			props: { card: ToneCard, cardProps: { item, entry, done: false, onDone: () => {} } },
			context: ctx.context
		});
		expect(screen.getByText('你好').closest('[lang]')?.getAttribute('lang')).toBe('zh-Hant');
	});

	it('a simplified workspace reads zh-Hans', () => {
		ctx.session.workspaces.set({ list: [workspace('zh')], current: workspace('zh') });
		// A card renders inside the study face (#101).
		render(CardHarness, {
			props: { card: ToneCard, cardProps: { item, entry, done: false, onDone: () => {} } },
			context: ctx.context
		});
		expect(screen.getByText('你好').closest('[lang]')?.getAttribute('lang')).toBe('zh-Hans');
	});
});

// Every audited component of study text takes its `lang` from lib/i18n/lang.ts (no third source).
const AUDITED = [
	'lib/features/flashcards/browse/BrowseList.svelte',
	'lib/features/flashcards/cards/ToneCard.svelte',
	'lib/features/flashcards/cards/VocabCard.svelte',
	// ReverseCard's study text is drawn by AnswerWord (with the reverse card's workspace language).
	'lib/features/flashcards/cards/AnswerWord.svelte',
	'lib/features/flashcards/cards/WritingCard.svelte',
	'lib/entry/Readings.svelte',
	'lib/entry/Senses.svelte',
	'lib/entry/Sentences.svelte',
	'lib/components/ReadingText.svelte',
	'lib/entry/EntryView.svelte',
	'routes/stats/characters/+page.svelte',
	'lib/stats/map/CellTip.svelte',
	'lib/features/flashcards/decks/DeckDetail.svelte',
	'lib/features/flashcards/decks/ReadyDeckBody.svelte',
	'lib/features/flashcards/decks/SystemDeckDetail.svelte',
	'routes/lookups/+page.svelte',
	'lib/features/reader/bookReader.svelte.ts',
	'lib/features/grammar/lessonData.ts'
];

describe('the audited components', () => {
	it.each(AUDITED)('%s uses studyLang/readingLang', (rel) => {
		expect(read(rel)).toMatch(/\b(studyLang|readingLang|glossLang)\(/);
	});
});

describe('the shell', () => {
	// The footer and its brand hanzi line went with the frame (#99); the bar's
	// logo links carry no lang (interface text).
	it('the bar brand links carry no lang (interface text)', () => {
		for (const file of ['routes/+layout.svelte', 'lib/frame/TopBar.svelte']) {
			const src = read(file);
			const brand = src.slice(src.indexOf('class="brand'), src.indexOf('>', src.indexOf('class="brand')));
			expect(brand, file).not.toMatch(/\slang=/);
			expect(src, file).not.toMatch(/\slang="(?!ts")/);
		}
	});
});
