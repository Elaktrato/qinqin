import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Entry, SegmentMatch, Sentence } from '#lib/api/types.ts';
import type { FlowItem } from '../session/cardFlow';

vi.mock('#lib/api/segment.ts', () => ({ segmentWithReadings: vi.fn() }));
vi.mock('#lib/api/entries.ts', () => ({ putSentenceTranslation: vi.fn(), translateSentenceWithAI: vi.fn() }));
vi.mock('#lib/features/reader/PopupStackView.svelte', () => ({ default: () => ({}) }));

import { segmentWithReadings } from '#lib/api/segment.ts';
import { putSentenceTranslation, translateSentenceWithAI } from '#lib/api/entries.ts';
import ReadCard from './ReadCard.svelte';
import { setAi, testContext } from '#lib/testing/context.ts';
import CardHarness from '../face/testing/CardHarness.svelte';

function renderCard(props: Record<string, unknown>) {
	return render(CardHarness, { card: ReadCard, cardProps: props });
}

const sentence: Sentence = {
	id: 5,
	entryId: 7,
	sourcePack: '',
	userId: 1,
	hanzi: '我喜欢学习。',
	pinyin: '',
	translation: '',
	source: { kind: 'book', bookId: 3, title: 'Sample book', chapter: 0, paragraph: 2, start: 3, end: 5 }
};
const entry = {
	id: 7,
	language: 'zh',
	kind: 'word',
	written: '学习',
	readings: [],
	badges: [],
	variants: [],
	sentences: [sentence],
	senses: []
} as unknown as Entry;
const item: FlowItem = { cardId: 'c-read-7', kind: 'read', entryId: 7, virtual: false, card: null };
const known = { scores: new Map([[10, 95]]), carded: new Set([10, 11]), marks: new Set<number>() };
const matches: SegmentMatch[] = [
	{
		surface: '我',
		start: 0,
		end: 1,
		lemma: '我',
		reason: '',
		entries: [{ id: 10, kind: 'word' }],
		reading: { type: 'pinyin', value: 'wǒ' }
	},
	{
		surface: '喜欢',
		start: 1,
		end: 3,
		lemma: '喜欢',
		reason: '',
		entries: [{ id: 11, kind: 'word' }],
		reading: { type: 'pinyin', value: 'xǐhuan' }
	},
	{
		surface: '学习',
		start: 3,
		end: 5,
		lemma: '学习',
		reason: '',
		entries: [{ id: 7, kind: 'word' }],
		reading: { type: 'pinyin', value: 'xuéxí' }
	}
];

beforeEach(() => {
	vi.mocked(segmentWithReadings).mockResolvedValue(matches);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('ReadCard (#184)', () => {
	it('shows only the sentence before the meaning', () => {
		renderCard({ item, entry, sentence, revealed: false, language: 'zh', known, onDone: vi.fn() });
		expect(screen.getByText('我喜欢学习。')).toBeTruthy();
		expect(screen.queryByText('No translation yet.')).toBeNull();
		expect(screen.queryByText('xǐhuan')).toBeNull();
		expect(screen.queryByText(/Sample book/)).toBeNull();
	});

	it('Show meaning is the docked primary and finishes the card self-graded', async () => {
		const onDone = vi.fn();
		renderCard({ item, entry, sentence, revealed: false, language: 'zh', known, onDone });
		await fireEvent.click(screen.getByRole('button', { name: 'Show meaning' }));
		expect(onDone).toHaveBeenCalledWith({ suggested: null, meta: {} });
	});

	it('the back lists the words not known yet with their readings, the source as a link, and no translation yet', async () => {
		renderCard({ item, entry, sentence, revealed: true, language: 'zh', known, onDone: vi.fn() });
		await waitFor(() => expect(screen.getByText('xǐhuan')).toBeTruthy());
		expect(screen.getByText('xuéxí')).toBeTruthy();
		expect(screen.queryByText('wǒ')).toBeNull();
		expect(screen.getByText('No translation yet.')).toBeTruthy();
		const link = screen.getByRole('link', { name: 'From Sample book, chapter 1' });
		expect(link.getAttribute('href')).toBe('/reader/book/3/0?at=2:3-5');
		expect(segmentWithReadings).toHaveBeenCalledWith('zh', '我喜欢学习。', expect.anything());
	});

	it('a failed segmentation shows the back without words', async () => {
		vi.mocked(segmentWithReadings).mockRejectedValue(new Error('offline'));
		renderCard({ item, entry, sentence, revealed: true, language: 'zh', known, onDone: vi.fn() });
		await waitFor(() => expect(screen.queryByText('Looking up the words…')).toBeNull());
		expect(screen.queryByText('xǐhuan')).toBeNull();
	});

	it('a typed translation is saved and shown; the AI one is marked', async () => {
		const onTranslated = vi.fn();
		vi.mocked(putSentenceTranslation).mockResolvedValue({ ...sentence, translation: 'I like studying.' });
		const ctx = testContext();
		setAi(ctx.session);
		render(CardHarness, {
			props: {
				card: ReadCard,
				cardProps: {
					item,
					entry,
					sentence,
					revealed: true,
					language: 'zh',
					known,
					onDone: vi.fn(),
					onTranslated
				}
			},
			context: ctx.context
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Add a translation' }));
		const field = screen.getByLabelText('Translation') as HTMLTextAreaElement;
		await fireEvent.input(field, { target: { value: '  I like  studying. ' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(screen.getByText('I like studying.')).toBeTruthy());
		expect(putSentenceTranslation).toHaveBeenCalledWith(7, 5, 'I like studying.');
		expect(onTranslated).toHaveBeenCalledWith(expect.objectContaining({ translation: 'I like studying.' }));
		expect(screen.queryByText('Translated by AI')).toBeNull();

		vi.mocked(translateSentenceWithAI).mockResolvedValue({
			...sentence,
			translation: 'I love to study.',
			translationAi: { provider: 'anthropic', model: 'm' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Translate with AI' }));
		await waitFor(() => expect(screen.getByText('I love to study.')).toBeTruthy());
		expect(screen.getByText('Translated by AI')).toBeTruthy();
	});

	it("offers no AI translation while the learner's AI switch is off, nor without an AI key", () => {
		const off = testContext();
		setAi(off.session);
		off.session.features.set({ list: [{ id: 'ai', enabled: false }], status: 'ready' });
		render(CardHarness, {
			props: {
				card: ReadCard,
				cardProps: { item, entry, sentence, revealed: true, language: 'zh', known, onDone: vi.fn() }
			},
			context: off.context
		});
		expect(screen.queryByRole('button', { name: 'Translate with AI' })).toBeNull();
		cleanup();
		const ctx = testContext();
		setAi(ctx.session, false);
		render(CardHarness, {
			props: {
				card: ReadCard,
				cardProps: { item, entry, sentence, revealed: true, language: 'zh', known, onDone: vi.fn() }
			},
			context: ctx.context
		});
		expect(screen.getByRole('button', { name: 'Add a translation' })).toBeTruthy();
		expect(screen.queryByRole('button', { name: 'Translate with AI' })).toBeNull();
	});

	it('a translation over the limit is refused before it is sent', async () => {
		renderCard({ item, entry, sentence, revealed: true, language: 'zh', known, onDone: vi.fn() });
		await fireEvent.click(screen.getByRole('button', { name: 'Add a translation' }));
		await fireEvent.input(screen.getByLabelText('Translation'), { target: { value: 'a'.repeat(401) } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(screen.getByText('A translation can be at most 400 characters.')).toBeTruthy();
		expect(putSentenceTranslation).not.toHaveBeenCalled();
	});
});
