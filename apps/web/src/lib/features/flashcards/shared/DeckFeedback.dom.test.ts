import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { installCatalogue, resetCatalogue } from '#lib/i18n/index.ts';
import en from '#lib/i18n/messages/en/index.ts';

vi.mock('#lib/api/sharedDecks.ts', () => ({
	deckComments: vi.fn(),
	addDeckComment: vi.fn(),
	editDeckComment: vi.fn(),
	deleteDeckComment: vi.fn(),
	rateSharedDeck: vi.fn(),
	unrateSharedDeck: vi.fn()
}));

import {
	addDeckComment,
	deckComments,
	deleteDeckComment,
	rateSharedDeck,
	unrateSharedDeck,
	type DeckComment
} from '#lib/api/sharedDecks.ts';
import DeckFeedback from './DeckFeedback.svelte';

const comment = (over: Partial<DeckComment> = {}): DeckComment => ({
	id: 1,
	userId: 2,
	username: 'ben',
	replyTo: null,
	text: 'Great\ndeck',
	createdAt: '2026-12-01T10:00:00Z',
	updatedAt: '2026-12-01T10:00:00Z',
	hidden: false,
	...over
});

const props = (over: Record<string, unknown> = {}) => ({
	deckId: 7,
	mine: false,
	imported: true,
	rating: { average: 4, count: 1 },
	imports: 2,
	myRating: null,
	...over
});

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext({ user: { id: 1 } });
	vi.mocked(deckComments).mockResolvedValue([
		comment({ replies: [comment({ id: 2, userId: 9, username: 'ann', replyTo: 1, text: 'Thanks' })] })
	]);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('DeckFeedback (#336; #364 DeckShared board)', () => {
	it('shows the average as stars, the importers and the comments with the author reply', async () => {
		render(DeckFeedback, { context: ctx.context, props: props() });
		expect(screen.getByRole('img', { name: '4 out of 5' })).toBeTruthy();
		expect(screen.getByText('1 rating · Imported by 2 people')).toBeTruthy();
		await screen.findByText('ann (author)', { exact: false });
		expect(screen.getByText('Thanks')).toBeTruthy();
		// Someone else's comment: report, no edit.
		expect(screen.getAllByRole('button', { name: 'Report' }).length).toBe(2);
		expect(screen.queryByRole('button', { name: 'Edit' })).toBeNull();
	});

	it('an importer rates, changes and removes their stars', async () => {
		vi.mocked(rateSharedDeck).mockResolvedValue({ rating: { average: 4.5, count: 2 }, myRating: 5 });
		vi.mocked(unrateSharedDeck).mockResolvedValue({ rating: { average: 4, count: 1 }, myRating: null });
		render(DeckFeedback, { context: ctx.context, props: props() });
		const stars = screen.getByRole('radiogroup', { name: 'Your rating' });
		await fireEvent.click(within(stars).getByRole('radio', { name: '5 stars' }));
		expect(rateSharedDeck).toHaveBeenCalledWith(7, 5);
		await screen.findByText('2 ratings · Imported by 2 people');
		expect(within(stars).getByRole('radio', { name: '5 stars' }).getAttribute('aria-checked')).toBe('true');
		await fireEvent.click(screen.getByRole('button', { name: 'Remove my rating' }));
		expect(unrateSharedDeck).toHaveBeenCalledWith(7);
		await screen.findByText('1 rating · Imported by 2 people');
	});

	it('formats the average in the format locale (#376)', () => {
		installCatalogue('en', en, 'de');
		try {
			render(DeckFeedback, { context: ctx.context, props: props({ rating: { average: 4.5, count: 2 } }) });
			expect(screen.getByText('4,5')).toBeTruthy();
			expect(screen.getByRole('img', { name: '4,5 out of 5' })).toBeTruthy();
		} finally {
			resetCatalogue();
		}
	});

	it('before an import there are no stars and no comment box', async () => {
		render(DeckFeedback, { context: ctx.context, props: props({ imported: false }) });
		expect(screen.getByText('Import this deck to rate it and comment on it.')).toBeTruthy();
		expect(screen.queryByRole('radiogroup', { name: 'Your rating' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Write a comment' })).toBeNull();
	});

	it('an importer posts a comment; a blank one cannot be sent', async () => {
		vi.mocked(addDeckComment).mockResolvedValue(comment({ id: 3, userId: 1 }));
		render(DeckFeedback, { context: ctx.context, props: props() });
		await fireEvent.click(screen.getByRole('button', { name: 'Write a comment' }));
		const box = screen.getByLabelText('Your comment');
		const post = screen.getByRole('button', { name: 'Post' });
		expect((post as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.input(box, { target: { value: '  Very\r\nuseful ' } });
		await fireEvent.click(post);
		await waitFor(() => expect(addDeckComment).toHaveBeenCalledWith(7, 'Very\nuseful'));
		expect(deckComments).toHaveBeenCalledTimes(2);
	});

	it("the deck's author replies to a comment and rates nothing", async () => {
		vi.mocked(addDeckComment).mockResolvedValue(comment({ id: 4, userId: 1, replyTo: 1 }));
		render(DeckFeedback, { context: ctx.context, props: props({ mine: true }) });
		await fireEvent.click(await screen.findByRole('button', { name: 'Reply' }));
		expect(screen.queryByRole('radiogroup', { name: 'Your rating' })).toBeNull();
		await fireEvent.input(screen.getByLabelText('Your reply'), { target: { value: 'Thank you' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Post' }));
		await waitFor(() => expect(addDeckComment).toHaveBeenCalledWith(7, 'Thank you', 1));
	});

	it('the writer deletes their own comment after a confirm sheet; a hidden one is marked', async () => {
		vi.mocked(deckComments).mockResolvedValue([comment({ userId: 1, hidden: true })]);
		vi.mocked(deleteDeckComment).mockResolvedValue();
		render(DeckFeedback, { context: ctx.context, props: props() });
		await screen.findByText('A moderator hid this comment. Only you can see it.');
		await fireEvent.click(screen.getByRole('button', { name: 'Delete' }));
		const sheet = await screen.findByRole('dialog', { name: 'Delete this comment and its replies?' });
		await fireEvent.click(within(sheet).getByRole('button', { name: 'Delete' }));
		await waitFor(() => expect(deleteDeckComment).toHaveBeenCalledWith(7, 1));
	});
});
