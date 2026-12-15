// The answer choices and the grade split (v0.11.0 design §9; #359): states in words, never colour alone.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import ChoiceGrid from './ChoiceGrid.svelte';
import GradeSplit from './GradeSplit.svelte';

const choices = [
	{ value: '故乡', key: { key: '1', text: '1' } },
	{ value: '家乡', key: { key: '2', text: '2' } },
	{ value: '故事' },
	{ value: '乡下' }
];

describe('ChoiceGrid', () => {
	it('a named list of choices with their keys; a pick is reported', async () => {
		const onpick = vi.fn();
		render(ChoiceGrid, { label: 'Choices', choices, lang: 'zh-Hans', big: true, onpick });
		const list = screen.getByRole('list', { name: 'Choices' });
		expect(list.className).toContain('big');
		const buttons = screen.getAllByRole('button');
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['1 故乡', '2 家乡', '故事', '乡下']);
		expect(buttons[0].getAttribute('aria-keyshortcuts')).toBe('1');
		expect(buttons[0].getAttribute('lang')).toBe('zh-Hans');
		await fireEvent.click(buttons[1]);
		expect(onpick).toHaveBeenCalledWith('家乡');
	});

	it('answered: disabled, the right one and a wrong pick say so in their names', () => {
		render(ChoiceGrid, {
			label: 'Choices',
			choices,
			answered: true,
			right: '故乡',
			picked: '家乡',
			onpick: vi.fn()
		});
		const buttons = screen.getAllByRole('button');
		expect(buttons.every((b) => (b as HTMLButtonElement).disabled)).toBe(true);
		expect(buttons[0].getAttribute('aria-label')).toBe('故乡, right answer');
		expect(buttons[1].getAttribute('aria-label')).toBe('家乡, your answer, wrong');
		expect(buttons[2].hasAttribute('aria-label')).toBe(false);
		expect(buttons[0].className).toContain('right');
		expect(buttons[1].className).toContain('wrong');
		expect(buttons[0].querySelector('kbd')).toBeNull();
		expect(buttons[0].querySelector('svg')).not.toBeNull();
	});

	it('three columns on request', () => {
		render(ChoiceGrid, { label: 'Choices', choices: choices.slice(0, 3), columns: 3, onpick: vi.fn() });
		expect(screen.getByRole('list').className).toContain('three');
	});
});

describe('GradeSplit', () => {
	const items = [
		{ tone: 'again' as const, label: 'Again', count: 2 },
		{ tone: 'hard' as const, label: 'Hard', count: 0 },
		{ tone: 'good' as const, label: 'Good', count: 12 },
		{ tone: 'easy' as const, label: 'Easy', count: 3 }
	];

	it('an image named with every count; a grade nobody got takes no part of the bar', () => {
		const { container } = render(GradeSplit, { items });
		expect(screen.getByRole('img').getAttribute('aria-label')).toBe('Again 2, Hard 0, Good 12 and Easy 3');
		const parts = [...container.querySelectorAll('.part')] as HTMLElement[];
		expect(parts.map((p) => p.classList[1])).toEqual(['again', 'good', 'easy']);
		expect(parts.map((p) => Number(p.style.flexGrow))).toEqual([2, 12, 3]);
		expect(container.querySelector('.key')!.textContent).toContain('Good 12');
	});
});
