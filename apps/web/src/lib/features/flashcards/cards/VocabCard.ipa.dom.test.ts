import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry, Workspace } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import VocabCard from './VocabCard.svelte';
import ReverseCard from './ReverseCard.svelte';
import { testContext } from '#lib/testing/context.ts';
import CardHarness from '../face/testing/CardHarness.svelte';

// Show IPA on cards (#745, docs/contracts/settings/ipa-cards.json): a Portuguese word's IPA shows with the answer by
// default and not at all when the workspace says never; a noun's gender mark comes from its grammar attr.
const casa = {
	id: 31,
	language: 'pt',
	kind: 'word',
	written: 'casa',
	readings: [{ type: 'ipa', value: '[ˈka.zɐ]', plain: '', ord: 0 }],
	attrs: { grammar: '{"pos":"noun","gender":"f","plural":["casas"]}' },
	badges: [],
	variants: [],
	sentences: [],
	senses: [
		{ dictionaryId: 1, dictionaryName: 'Wiktionary', packId: 'p', license: 'x', attribution: 'x', gloss: 'house' }
	]
} as unknown as Entry;

const item: FlowItem = { cardId: 'c:31', kind: 'vocab', entryId: 31, virtual: true, card: null };

function mount(card: typeof VocabCard | typeof ReverseCard, settings: Record<string, unknown>, revealed = true) {
	const ctx = testContext();
	const current = { id: 1, language: 'pt', name: '', settings, updatedAt: 't' } as Workspace;
	ctx.session.workspaces.set({ list: [current], current });
	return render(CardHarness, {
		props: { card, cardProps: { item, entry: casa, revealed, language: 'pt', onDone: vi.fn() } },
		context: ctx.context
	});
}

afterEach(cleanup);

describe('Show IPA on cards (#745)', () => {
	it('shows the IPA with the answer by default, in the IPA face', () => {
		mount(VocabCard, {});
		const table = screen.getByRole('table', { name: 'Readings' });
		expect(table.textContent).toContain('[ˈka.zɐ]');
		expect(table.querySelector('[lang="pt-PT-fonipa"]')).not.toBeNull();
	});

	it('shows no IPA on a card when the workspace says never', () => {
		mount(VocabCard, { ipaCards: 'never' });
		expect(screen.queryByRole('table', { name: 'Readings' })).toBeNull();
		expect(screen.queryByText('[ˈka.zɐ]')).toBeNull();
	});

	it('follows the setting on a reverse card too', () => {
		mount(ReverseCard, { ipaCards: 'never' });
		expect(screen.queryByText('[ˈka.zɐ]')).toBeNull();
		cleanup();
		mount(ReverseCard, {});
		expect(screen.getByText('[ˈka.zɐ]')).toBeTruthy();
	});

	it('marks a Portuguese noun with its gender on the front', () => {
		mount(VocabCard, {}, false);
		const mark = screen.getByTestId('card-grammar');
		expect(mark.getAttribute('title')).toBe('feminine');
		expect(screen.queryByText('[ˈka.zɐ]')).toBeNull();
	});
});
