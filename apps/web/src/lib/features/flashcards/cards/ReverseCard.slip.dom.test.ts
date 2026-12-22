import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import ReverseCard from './ReverseCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';

// The correction's label on a typed Portuguese card (#745; plan rulings 8.6 and P1.9): a slip that P1 grades right says
// what was corrected; an exact answer and a wrong one say nothing more.
const acao = {
	id: 5,
	language: 'pt',
	kind: 'word',
	written: 'ação',
	readings: [],
	badges: [],
	variants: [],
	sentences: [],
	senses: [
		{ dictionaryId: 1, dictionaryName: 'Wiktionary', packId: 'p', license: 'x', attribution: 'x', gloss: 'action' }
	]
} as unknown as Entry;

const item: FlowItem = { cardId: 'c:5', kind: 'reverse', entryId: 5, virtual: true, card: null };

async function answer(typed: string, entry: Entry = acao) {
	const onDone = vi.fn();
	const view = render(CardHarness, {
		card: ReverseCard,
		cardProps: { item, entry, revealed: false, language: 'pt', onDone }
	});
	await fireEvent.input(screen.getByLabelText('Type the word'), { target: { value: typed } });
	await view.rerender({ card: ReverseCard, cardProps: { item, entry, revealed: true, language: 'pt', onDone } });
	return screen.getByRole('status').textContent?.replace(/\s+/g, ' ').trim();
}

afterEach(cleanup);

describe('ReverseCard: a typed slip says what was corrected (#745)', () => {
	it('accents', async () => {
		expect(await answer('acao')).toBe('Correct! Mind the accents.');
	});

	it('a spelling from before 1990', async () => {
		expect(await answer('acção')).toBe('Correct! That is the spelling from before the 1990 agreement.');
	});

	it('hyphens', async () => {
		const corDeRosa = { ...acao, written: 'cor-de-rosa' } as Entry;
		expect(await answer('cor de rosa', corDeRosa)).toBe('Correct! Mind the hyphens.');
	});

	it('nothing more for an exact answer or a wrong one', async () => {
		expect(await answer('ação')).toBe('Correct!');
		cleanup();
		expect(await answer('acto')).toBe('Not quite.');
	});
});
