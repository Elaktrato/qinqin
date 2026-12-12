import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import ClozeChoice from './ClozeChoice.svelte';
import { testContext } from '#lib/testing/context.ts';
import { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';

afterEach(cleanup);

const choices = ['喜欢', '朋友', '学习'];

describe('ClozeChoice', () => {
	it('renders before, a labelled gap and after, with lang', () => {
		const { container } = render(ClozeChoice, {
			before: '我',
			after: '茶。',
			choices,
			answer: '喜欢',
			onResult: vi.fn(),
			language: 'zh'
		});
		const sentence = container.querySelector('.sentence') as HTMLElement;
		expect(sentence.getAttribute('lang')).toBe('zh');
		expect(sentence.textContent).toContain('我');
		expect(sentence.textContent).toContain('茶。');
		expect(container.querySelectorAll('.gap')).toHaveLength(1);
		expect(container.querySelector('.gap .sr-only')?.textContent).toBe('blank');
	});

	it('renders every extra gap of a parts list as a gap with its hidden label', () => {
		const { container } = render(ClozeChoice, {
			before: ['我'],
			after: ['喝茶，他也', { gap: true }, '。'],
			choices,
			answer: '喜欢',
			onResult: vi.fn(),
			gapLabel: 'gap'
		});
		const gaps = container.querySelectorAll('.gap');
		expect(gaps).toHaveLength(2);
		for (const gap of gaps) expect(gap.querySelector('.sr-only')?.textContent).toBe('gap');
	});

	it('key 2 picks the second choice once, prevents the default, and a second key does nothing', async () => {
		const onResult = vi.fn();
		render(ClozeChoice, { before: '我', after: '茶。', choices, answer: '喜欢', onResult });
		const down = new KeyboardEvent('keydown', { key: '2', cancelable: true, bubbles: true });
		window.dispatchEvent(down);
		expect(down.defaultPrevented).toBe(true);
		expect(onResult).toHaveBeenCalledTimes(1);
		expect(onResult).toHaveBeenCalledWith({ correct: false });
		const second = new KeyboardEvent('keydown', { key: '1', cancelable: true, bubbles: true });
		window.dispatchEvent(second);
		expect(onResult).toHaveBeenCalledTimes(1);
		// Answered: the digit is left to the runner's grading.
		expect(second.defaultPrevented).toBe(false);
	});

	it('announces the result in a status region and reveals the answer', async () => {
		render(ClozeChoice, { before: '我', after: '茶。', choices, answer: '喜欢', onResult: vi.fn() });
		await fireEvent.click(screen.getByRole('button', { name: /朋友/ }));
		const status = screen.getByRole('status');
		expect(status.textContent).toContain('Not quite');
		expect(status.textContent).toContain('喜欢');
	});

	it('after answering, an extra gap shows its own surface form', async () => {
		const { container } = render(ClozeChoice, {
			before: [],
			after: ['、', { gap: true, answer: '食べた' }, '。'],
			choices: ['食べて', '飲んで'],
			answer: '食べて',
			onResult: vi.fn()
		});
		await fireEvent.click(screen.getByRole('button', { name: /食べて/ }));
		const gaps = [...container.querySelectorAll('.gap')].map((g) => g.textContent);
		expect(gaps[0]).toContain('食べて');
		expect(gaps[1]).toContain('食べた');
		expect(gaps[1]).not.toContain('食べて');
	});

	it('picks with the learner’s own choice keys and shows them (#306)', async () => {
		const store = new ShortcutStore({
			loadRow: async () => ({ version: 1, keys: { 'choice.2': 'W' } }),
			saveRow: async () => {}
		});
		await store.setUser(1);
		const ctx = testContext({ user: { id: 1 } });
		Object.defineProperty(ctx.app, 'shortcuts', { value: store });
		const onResult = vi.fn();
		render(ClozeChoice, {
			props: { before: '我', after: '茶。', choices, answer: '朋友', onResult },
			context: ctx.context
		});
		const second = screen.getByRole('button', { name: /朋友/ });
		expect(second.getAttribute('aria-keyshortcuts')).toBe('W');
		expect(second.querySelector('kbd')?.textContent).toBe('W');
		expect(store.activeScopes).toEqual(['choice']);
		await fireEvent.keyDown(window, { key: '2', code: 'Digit2' });
		expect(onResult).not.toHaveBeenCalled();
		await fireEvent.keyDown(window, { key: 'w', code: 'KeyW' });
		expect(onResult).toHaveBeenCalledWith({ correct: true });
	});
});
