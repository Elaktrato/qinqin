// The session-done board (#359): the done check, the lines, HOW IT WENT, GAVE YOU TROUBLE, the next line, one
// primary and the quiet follow-ups.
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SessionDone from './SessionDone.svelte';

afterEach(cleanup);

function done(props: Record<string, unknown> = {}) {
	const handlers = {
		onhome: vi.fn((e: MouseEvent) => e.preventDefault()),
		onmore: vi.fn(),
		onhard: vi.fn(),
		onback: vi.fn()
	};
	render(SessionDone, {
		line: '20 cards in 14 minutes · day 24 of your streak',
		xpLine: '+86 XP · level 10, 62 % to 11',
		split: { 1: 2, 2: 3, 3: 12, 4: 3 },
		goal: { text: '20 of 20 reviews', fraction: 1 },
		trouble: [
			{ cardId: 'a', word: '故乡', lang: 'zh', gloss: 'hometown', grade: 'Again twice', href: '/entry/1' },
			{ cardId: 'b', word: '突然', lang: 'zh', gloss: 'suddenly', grade: 'Hard', href: '/entry/2' }
		],
		next: '12 cards in 3 hours · 46 tomorrow',
		leeches: 1,
		leechHref: '/flashcards/cards?leech=1',
		homeLabel: 'Back home',
		homeHref: '/',
		...handlers,
		...props
	});
	return handlers;
}

describe('SessionDone (#359)', () => {
	it('the title, the lines and the sections in the board order', () => {
		done();
		expect(screen.getByRole('heading', { level: 1, name: 'Done for now' })).toBeTruthy();
		expect(screen.getByText('20 cards in 14 minutes · day 24 of your streak')).toBeTruthy();
		expect(screen.getByText('+86 XP · level 10, 62 % to 11')).toBeTruthy();
		const headings = [...document.querySelectorAll('section [id]')].map((el) => el.textContent);
		expect(headings).toEqual(['How it went', 'Gave you trouble']);
		expect(screen.getByRole('img', { name: /Again 2, Hard 3, Good 12 and Easy 3/ })).toBeTruthy();
		expect(screen.getByRole('progressbar', { name: 'Today’s goal' }).getAttribute('aria-valuenow')).toBe('100');
	});

	it('each trouble card links to its entry with its grades', () => {
		done();
		const link = screen.getByRole('link', { name: /故乡/ });
		expect(link.getAttribute('href')).toBe('/entry/1');
		expect(link.textContent).toContain('Again twice');
		expect(link.querySelector('[lang="zh"]')).toBeTruthy();
	});

	it('the next line names the new leech and links to the leeches', () => {
		done();
		const next = document.querySelector('[data-new-leeches]')!;
		expect(next.textContent).toBe('Next: 12 cards in 3 hours · 46 tomorrow · 1 new leech, see it');
		expect(screen.getByRole('link', { name: 'see it' }).getAttribute('href')).toBe('/flashcards/cards?leech=1');
	});

	it('one primary, then the follow-ups as plain buttons', async () => {
		const handlers = done();
		const primary = screen.getByRole('link', { name: 'Back home' });
		expect(primary.classList.contains('primary')).toBe(true);
		expect(document.querySelectorAll('.session-done .primary')).toHaveLength(1);
		await fireEvent.click(primary);
		await fireEvent.click(screen.getByRole('button', { name: '10 more cards' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Practise the hard ones' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Change the last grade' }));
		expect(
			[handlers.onhome, handlers.onmore, handlers.onhard, handlers.onback].map((fn) => fn.mock.calls.length)
		).toEqual([1, 1, 1, 1]);
	});

	it('nothing graded and no trouble: no sections, no hard ones, no Back', () => {
		done({ split: null, trouble: [], next: '', leeches: 0, onhard: undefined, onback: undefined, goal: null });
		expect(document.querySelectorAll('section')).toHaveLength(0);
		expect(document.querySelector('.next')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Practise the hard ones' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Change the last grade' })).toBeNull();
	});
});
