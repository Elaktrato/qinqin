// The selection popup's highlight bar: the colour circles carry a visible word, so they read as highlight colours
// and not as a choice already made; assistive tech hears the group's name and each colour's name instead.
import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import HighlightBar from './HighlightBar.svelte';
import type { HighlightActions } from './highlightUi';

afterEach(cleanup);

function actions(): HighlightActions {
	return { color: 'yellow', ready: true, notice: '', pick: vi.fn(async () => true), note: vi.fn() };
}

describe('HighlightBar', () => {
	it('shows the word Highlight before the colours, hidden from assistive tech', () => {
		render(HighlightBar, { props: { actions: actions() }, context: testContext().context });
		const bar = screen.getByRole('group', { name: 'Highlight the selection' });
		const caption = within(bar).getByText('Highlight');
		expect(caption.getAttribute('aria-hidden')).toBe('true');
		expect(caption.nextElementSibling?.getAttribute('aria-label')).toBe('Highlight in yellow (last used, key H)');
		expect(within(bar).getByRole('button', { name: 'Highlight in pink' })).toBeTruthy();
	});
});
