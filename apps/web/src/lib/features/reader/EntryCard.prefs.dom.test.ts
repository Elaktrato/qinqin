// The popup in the person's own dictionary view (#397): their names for the dictionaries, the first meaning from
// their first dictionary, and a dictionary they keep out of lookups left out (the full entry still has it).
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LookupResult, Workspace } from '#lib/api/types.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn(async () => ({ cards: [], reviews: [], decks: [] })),
	onStudyChange: vi.fn(() => () => {})
}));

import EntryCard from './EntryCard.svelte';

const sense = (dictionaryId: number, dictionaryName: string, gloss: string) => ({
	dictionaryId,
	dictionaryName,
	pos: [],
	tags: [],
	glosses: [gloss],
	xrefs: []
});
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
	senses: [sense(1, 'CC-CEDICT', 'hello'), sense(2, 'Notes v3', 'a greeting'), sense(4, 'Wiktionary', 'hi there')],
	pri: 0
} as unknown as LookupResult;

let ctx: TestContext;
beforeEach(() => (ctx = testContext()));
afterEach(() => cleanup());

function mount(settings: Record<string, unknown>) {
	const ws = { id: 3, language: 'zh', name: '', settings, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [ws], current: ws });
	return render(EntryCard, {
		props: { result, lang: 'zh', textLang: 'zh-Hans', study: { workspaceId: 3, paragraph: null, hold: () => {} } },
		context: ctx.context
	});
}

describe('the popup in the person’s dictionary view (#397)', () => {
	it('names the sources by the person’s names, in their order; the first meaning is their first dictionary’s', async () => {
		const { container } = mount({ dictionaryOrder: [2, 1], dictionaryNames: { '2': 'My notes' } });
		expect(screen.getByText(/My notes · CC-CEDICT · Wiktionary/)).toBeTruthy();
		// Only the first dictionary shows at first (#503); the rest follow in the order.
		expect(container.textContent).toContain('a greeting');
		expect(container.textContent).not.toContain('hello');
		await fireEvent.click(screen.getByRole('button', { name: 'Show 2 more senses' }));
		expect(container.textContent!.indexOf('a greeting')).toBeLessThan(container.textContent!.indexOf('hello'));
		expect(container.textContent!.indexOf('hello')).toBeLessThan(container.textContent!.indexOf('hi there'));
		expect(container.textContent).not.toContain('Notes v3');
	});

	it('leaves a dictionary that is off in lookups out of the popup', () => {
		const { container } = mount({ lookupHiddenDictionaries: [4] });
		expect(container.textContent).not.toContain('hi there');
		expect(container.textContent).not.toContain('Wiktionary');
		expect(container.textContent).toContain('hello');
	});
});
