import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Entry } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';
import { starterFront } from '#lib/starter/starter.ts';

vi.mock('#lib/components/PlayButton.svelte', () => ({ default: () => ({}) }));

import VocabCard from './VocabCard.svelte';
import CardHarness from '../face/testing/CardHarness.svelte';

// Starter mode (#214): the front of a vocab card at each stage of one word, and the picture as a hint or always.
const entry = {
	id: 1,
	language: 'ja',
	kind: 'word',
	written: '林檎',
	readings: [
		{ type: 'kana', value: 'りんご', plain: 'ringo', ord: 0 },
		{ type: 'romaji', value: 'ringo', plain: 'ringo', ord: 1 }
	],
	badges: [],
	variants: [],
	sentences: [],
	senses: [{ dictionaryId: 1, dictionaryName: 'JMdict', packId: 'j', license: 'x', attribution: 'x', gloss: 'apple' }]
} as unknown as Entry;
const item: FlowItem = { cardId: 'c-vocab-1', kind: 'vocab', entryId: 1, virtual: false, card: null };
const plain = { usuallyKana: false };

afterEach(cleanup);

function setup(stage: number, extra: Record<string, unknown> = {}, props: Record<string, unknown> = {}) {
	const front = starterFront('ja', stage, plain, entry);
	return render(CardHarness, {
		card: VocabCard,
		cardProps: { item, entry, revealed: false, onDone: vi.fn(), starter: { front, note: null }, ...props },
		...extra
	});
}

describe('the Starter front of a Japanese word', () => {
	it('stage 1: romaji only, no kana and no kanji', () => {
		setup(1);
		const front = screen.getByTestId('starter-front');
		expect(front.textContent?.trim()).toBe('ringo');
		expect(front.querySelector('[lang="ja-Latn"]')).not.toBeNull();
		expect(screen.queryByText('りんご')).toBeNull();
		expect(screen.queryByText('林檎')).toBeNull();
	});

	it('stage 2: kana large with the romaji under it', () => {
		setup(2);
		expect(screen.getByTestId('starter-front').textContent?.trim()).toBe('りんご');
		expect(screen.getByText('ringo').closest('.starter-below')).not.toBeNull();
	});

	it('stage 3: kana only', () => {
		setup(3);
		expect(screen.getByTestId('starter-front').textContent?.trim()).toBe('りんご');
		expect(document.querySelector('.starter-below')).toBeNull();
	});

	it('stage 5: the word with its reading above as ruby', () => {
		setup(5);
		const ruby = screen.getByTestId('starter-front').querySelector('ruby')!;
		expect(ruby.querySelector('rt')?.textContent).toBe('りんご');
		expect(ruby.textContent).toContain('林檎');
	});

	it('the normal card (no front) shows the written word', () => {
		render(CardHarness, {
			card: VocabCard,
			cardProps: { item, entry, revealed: false, onDone: vi.fn(), starter: { front: null, note: null } }
		});
		expect(screen.queryByTestId('starter-front')).toBeNull();
		expect(document.querySelector('.fp-word')?.textContent?.trim()).toBe('林檎');
	});

	it('shows the "New" note once, as a status', () => {
		const front = starterFront('ja', 2, plain, entry);
		render(CardHarness, {
			card: VocabCard,
			cardProps: {
				item,
				entry,
				revealed: false,
				onDone: vi.fn(),
				starter: { front, note: 'New: now with hiragana' }
			}
		});
		const note = screen.getByTestId('starter-note');
		expect(note.getAttribute('role')).toBe('status');
		expect(note.textContent).toBe('New: now with hiragana');
	});

	it('still shows the meaning only in the answer', async () => {
		setup(1);
		expect(screen.queryByText('apple')).toBeNull();
		cleanup();
		setup(1, {}, { revealed: true });
		expect(screen.getByText('apple')).toBeTruthy();
	});
});

describe('the Starter card of a Chinese word at its pinyin stage', () => {
	const tea = {
		...entry,
		language: 'zh',
		written: '茶',
		readings: [{ type: 'pinyin', value: 'chá', plain: 'cha2', ord: 0 }],
		senses: [{ ...entry.senses[0], dictionaryName: 'CC-CEDICT', gloss: 'tea' }]
	} as unknown as Entry;
	const show = (revealed: boolean) =>
		render(CardHarness, {
			card: VocabCard,
			cardProps: {
				item,
				entry: tea,
				revealed,
				onDone: vi.fn(),
				starter: { front: starterFront('zh', 1, plain, tea), note: null }
			}
		});

	it('asks with the pinyin alone and shows the character with the answer', () => {
		show(false);
		expect(screen.getByTestId('starter-front').textContent?.trim()).toBe('chá');
		expect(screen.queryByText('茶')).toBeNull();
		cleanup();
		show(true);
		const written = screen.getByTestId('starter-written');
		expect(written.textContent?.trim()).toBe('茶');
		expect(written.getAttribute('lang')).toMatch(/^zh/);
	});
});

describe('the Starter front of a Lithuanian noun', () => {
	const lt = {
		...entry,
		language: 'lt',
		written: 'vanduo',
		readings: [{ type: 'stress', value: 'vanduõ', plain: 'vanduo', ord: 0 }],
		attrs: { grammar: '{"pos":"noun","gender":"m"}' }
	} as unknown as Entry;

	it('shows the gender beside the word, as on the normal card', () => {
		const front = starterFront('lt', 1, plain, lt);
		render(CardHarness, {
			card: VocabCard,
			cardProps: { item, entry: lt, revealed: false, onDone: vi.fn(), starter: { front, note: null } }
		});
		const shown = screen.getByTestId('starter-front');
		expect(shown.textContent).toContain('vanduõ');
		expect(shown.querySelector('[data-gender]')).not.toBeNull();
	});
});
