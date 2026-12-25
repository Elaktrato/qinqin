import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import type { Phrase } from './data';
import ShowThis from './ShowThis.svelte';

afterEach(() => cleanup());

const phrase = (text: string, reading: string): Phrase => ({
	text,
	reading,
	translation: { en: 'Hello.' },
	note: null,
	hear: false
});

describe('Show this', () => {
	it('draws the Russian stress in the big text and shows no separate reading', () => {
		const ctx = testContext();
		render(ShowThis, {
			context: ctx.context,
			props: { phrases: [phrase('Здравствуйте.', 'Здра́вствуйте.')], at: 0, language: 'ru', onclose: vi.fn() }
		});
		const dialog = screen.getByRole('dialog', { name: 'Show this' });
		expect(dialog.querySelector('.big .stress-mark')).not.toBeNull();
		expect(dialog.querySelector('.reading')).toBeNull();
	});

	it('shows the reading of a language written with characters under the big text', () => {
		const ctx = testContext();
		render(ShowThis, {
			context: ctx.context,
			props: { phrases: [phrase('こんにちは。', 'Konnichiwa.')], at: 0, language: 'ja', onclose: vi.fn() }
		});
		expect(screen.getByRole('dialog', { name: 'Show this' }).querySelector('.reading')?.textContent).toBe(
			'Konnichiwa.'
		);
	});

	it('keeps the step buttons focusable at the ends, so the arrow keys go on working', async () => {
		const ctx = testContext();
		render(ShowThis, {
			context: ctx.context,
			props: {
				phrases: [phrase('はい。', 'Hai.'), phrase('いいえ。', 'Iie.')],
				at: 1,
				language: 'ja',
				onclose: vi.fn()
			}
		});
		const next = screen.getByRole('button', { name: 'Next phrase' });
		expect(next.getAttribute('aria-disabled')).toBe('true');
		expect((next as HTMLButtonElement).disabled).toBe(false);
		expect(screen.getByRole('button', { name: 'Previous phrase' }).getAttribute('aria-disabled')).toBe('false');
	});
});
