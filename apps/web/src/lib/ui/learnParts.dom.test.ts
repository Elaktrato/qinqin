// The parts #360 adds for the Study pages: the page head, the action bar of a selection, a step on the course stream
// and the answer list (v0.11.0 design §5, §7, §9; Decks, DeckMine, DeckSelect, Course, LessonStep boards).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import ActionBar from './ActionBar.svelte';
import ChoiceList from './ChoiceList.svelte';
import PageHead from './PageHead.svelte';
import DeckRow from './DeckRow.svelte';
import StreamStep from './StreamStep.svelte';

describe('PageHead', () => {
	it('is the page heading with a named back link and the actions at the end', () => {
		const actions = createRawSnippet(() => ({ render: () => '<a href="#import">Import</a>' }));
		render(PageHead, { title: 'Cards', back: '/study', actions });
		expect(screen.getByRole('heading', { level: 1, name: 'Cards' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Back' }).getAttribute('href')).toBe('/study');
		expect(screen.getByRole('link', { name: 'Import' })).toBeTruthy();
	});

	it('big: the title and its sub line under the bar; no back link without back', () => {
		const { container } = render(PageHead, { title: 'HSK 3 words', big: true, sub: '600 words', lang: 'zh-Hans' });
		const h1 = screen.getByRole('heading', { level: 1, name: 'HSK 3 words' });
		expect(h1.getAttribute('lang')).toBe('zh-Hans');
		expect(container.querySelector('.bar')!.contains(h1)).toBe(false);
		expect(container.querySelector('.sub')?.textContent).toBe('600 words');
		expect(screen.queryByRole('link')).toBeNull();
	});

	it('big with a kicker: the kicker in the bar is no heading, the title stays the h1', () => {
		const { container } = render(PageHead, {
			title: 'At the market',
			big: true,
			kicker: 'Unit 4 · lesson 6',
			back: '/courses'
		});
		expect(container.querySelector('.bar')?.textContent).toContain('Unit 4 · lesson 6');
		expect(screen.getAllByRole('heading').map((h) => h.textContent)).toEqual(['At the market']);
	});

	it('big with a lead: the face before the title and its sub line (#364, Profile board)', () => {
		const lead = createRawSnippet(() => ({ render: () => '<span class="face-mark">M</span>' }));
		const { container } = render(PageHead, { title: 'Mei', big: true, sub: '@mei', lead });
		const who = container.querySelector('.who')!;
		expect(who.firstElementChild?.classList.contains('face-mark')).toBe(true);
		expect(who.querySelector('h1')?.textContent).toBe('Mei');
		expect(who.querySelector('.sub')?.textContent).toBe('@mei');
	});
});

describe('ActionBar', () => {
	it('is a named toolbar of labelled buttons; disabled ones do not act', async () => {
		const move = vi.fn();
		const reset = vi.fn();
		render(ActionBar, {
			label: '4 selected',
			actions: [
				{ id: 'move', label: 'Move', icon: 'move', onclick: move },
				{ id: 'reset', label: 'Reset', icon: 'reset', onclick: reset, disabled: true },
				{ id: 'delete', label: 'Delete', icon: 'delete', onclick: vi.fn(), danger: true }
			]
		});
		const bar = screen.getByRole('toolbar', { name: '4 selected' });
		expect([...bar.querySelectorAll('button')].map((b) => b.textContent?.trim())).toEqual([
			'Move',
			'Reset',
			'Delete'
		]);
		await fireEvent.click(screen.getByRole('button', { name: 'Move' }));
		expect((screen.getByRole('button', { name: 'Reset' }) as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Reset' }));
		expect(move).toHaveBeenCalledOnce();
		expect(reset).not.toHaveBeenCalled();
		expect(screen.getByRole('button', { name: 'Delete' }).classList.contains('danger')).toBe(true);
	});
});

describe('StreamStep', () => {
	it('a step that opens is a link named with its state; the current one is the step', () => {
		render(StreamStep, { label: 'New words', state: 'current', stateLabel: 'next', href: '/courses/play/x' });
		const link = screen.getByRole('link', { name: 'New words, next' });
		expect(link.getAttribute('aria-current')).toBe('step');
	});

	it('a locked step is an image with its state in words', () => {
		render(StreamStep, { label: 'Reading', state: 'locked', stateLabel: 'locked' });
		expect(screen.getByRole('img', { name: 'Reading, locked' })).toBeTruthy();
		expect(screen.queryByRole('link')).toBeNull();
	});
});

describe('ChoiceList', () => {
	it('picks a choice; once answered the right and the wrong pick say so in words', async () => {
		const onpick = vi.fn();
		const { rerender } = render(ChoiceList, {
			label: 'Which one is right?',
			choices: ['A', 'B', 'C'],
			lang: 'zh-Hans',
			onpick
		});
		const list = screen.getByRole('list', { name: 'Which one is right?' });
		expect(list.querySelectorAll('button')).toHaveLength(3);
		await fireEvent.click(screen.getByRole('button', { name: 'B' }));
		expect(onpick).toHaveBeenCalledWith('B');
		await rerender({
			label: 'Which one is right?',
			choices: ['A', 'B', 'C'],
			answered: true,
			right: 'A',
			picked: 'B',
			onpick
		});
		expect(screen.getByRole('button', { name: 'A Right' })).toHaveProperty('disabled', true);
		const wrong = screen.getByRole('button', { name: 'B Not quite' });
		expect(wrong.getAttribute('aria-pressed')).toBe('true');
		expect(screen.getByRole('button', { name: 'C' }).classList.contains('right')).toBe(false);
	});
});

describe('DeckRow', () => {
	it('links the deck with its due value, its stage bar named by the deck and its sub line', () => {
		const { container } = render(DeckRow, {
			name: 'HSK 3',
			href: '/flashcards/deck/d1',
			value: '31 due',
			due: true,
			counts: { new: 2, young: 1 },
			sub: '3 words'
		});
		const link = screen.getByRole('link', { name: /^HSK 3 31 due/ });
		expect(link.getAttribute('href')).toBe('/flashcards/deck/d1');
		expect(container.querySelector('.value.due')?.textContent).toBe('31 due');
		expect(screen.getByRole('img').getAttribute('aria-label')).toMatch(/^HSK 3/);
		expect(container.querySelector('.sub')?.textContent).toBe('3 words');
	});
});
