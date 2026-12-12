// The parts #364 part 2 adds for Community: a person's progress row, the stars and a comment
// (v0.11.0 design §5, §9; ChallengePage, ClassProgress and DeckShared boards).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import CommentRow from './CommentRow.svelte';
import ProgressRow from './ProgressRow.svelte';
import StarRating from './StarRating.svelte';

describe('ProgressRow', () => {
	it('names its bar by the label and says the value in words, capped at the end', () => {
		render(ProgressRow, { label: 'Jonas', sub: 'Reviews', value: 140, max: 120, valueText: 'Done', done: true });
		const bar = screen.getByRole('progressbar', { name: 'Jonas' });
		expect(bar.getAttribute('aria-valuenow')).toBe('120');
		expect(bar.getAttribute('aria-valuetext')).toBe('Done');
		expect(screen.getByText('Reviews')).toBeTruthy();
	});
	it('is a link when it opens something', () => {
		render(ProgressRow, { label: 'Mei', value: 1, max: 2, valueText: '1 of 2', href: '/people/7' });
		expect(screen.getByRole('link').getAttribute('href')).toBe('/people/7');
	});
});

describe('StarRating', () => {
	it('as a choice: five named radios, the arrows move and choose', async () => {
		const onchange = vi.fn();
		render(StarRating, { label: 'Your rating', value: 3, starLabel: (n: number) => `${n} stars`, onchange });
		const group = screen.getByRole('radiogroup', { name: 'Your rating' });
		const radios = screen.getAllByRole('radio');
		expect(radios.map((r) => r.getAttribute('aria-label'))).toEqual([
			'1 stars',
			'2 stars',
			'3 stars',
			'4 stars',
			'5 stars'
		]);
		expect(radios[2].getAttribute('aria-checked')).toBe('true');
		expect(radios.filter((r) => r.tabIndex === 0)).toEqual([radios[2]]);
		await fireEvent.keyDown(radios[2], { key: 'ArrowRight' });
		expect(onchange).toHaveBeenLastCalledWith(4);
		await fireEvent.keyDown(radios[0], { key: 'ArrowLeft' });
		expect(onchange).toHaveBeenLastCalledWith(5);
		await fireEvent.click(radios[0]);
		expect(onchange).toHaveBeenLastCalledWith(1);
		expect(group).toBeTruthy();
	});
	it('as a display: one image named by the caller', () => {
		render(StarRating, { label: '4.6 of 5', value: 4.6 });
		expect(screen.getByRole('img', { name: '4.6 of 5' })).toBeTruthy();
		expect(screen.queryByRole('radio')).toBeNull();
	});
});

describe('CommentRow', () => {
	it('shows the text as plain text, never HTML', () => {
		const { container } = render(CommentRow, { name: 'Sam', meta: 'today', text: '<b>hi</b>\nthere' });
		expect(container.querySelector('b')).toBeNull();
		expect(container.querySelector('.text')!.textContent).toBe('<b>hi</b>\nthere');
	});
	it('draws its actions and replies', () => {
		const actions = createRawSnippet(() => ({ render: () => '<button type="button">Reply</button>' }));
		render(CommentRow, { name: 'Mei', text: 'Good', actions, note: 'Hidden until an admin looks at it' });
		expect(screen.getByRole('button', { name: 'Reply' })).toBeTruthy();
		expect(screen.getByText('Hidden until an admin looks at it')).toBeTruthy();
	});
});
