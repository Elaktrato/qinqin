import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import ActionPair from './ActionPair.svelte';

describe('ActionPair', () => {
	it('puts the quiet action first in muted text and the destructive one last in red text', async () => {
		const leave = vi.fn();
		const del = vi.fn();
		render(ActionPair, {
			quiet: { label: 'Leave group', onclick: leave },
			danger: { label: 'Delete group', onclick: del }
		});
		const [first, second] = screen.getAllByRole('button');
		expect(first.textContent).toBe('Leave group');
		expect(first.className).toContain('muted');
		expect(first.className).toContain('plain');
		expect(second.textContent).toBe('Delete group');
		expect(second.className).toContain('danger');
		await fireEvent.click(second);
		expect(del).toHaveBeenCalledOnce();
		expect(leave).not.toHaveBeenCalled();
	});

	it('keeps the destructive action at the end when it stands alone', () => {
		const { container } = render(ActionPair, { danger: { label: 'Delete deck', href: '#delete' } });
		expect(screen.getByRole('link', { name: 'Delete deck' })).toBeTruthy();
		expect(container.querySelector('.pair')!.firstElementChild!.tagName).toBe('SPAN');
	});
});
