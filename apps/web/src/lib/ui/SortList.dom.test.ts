// SortList (#366; the workspace order #398, the dictionary order #397): Move up / Move down, named and disabled at
// the ends, call onmove with the new index, keep focus and announce the new place; a failed save is announced.
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SortList from './SortList.svelte';

const items = [
	{ id: 1, name: 'Chinese' },
	{ id: 2, name: 'Japanese' },
	{ id: 3, name: 'Korean' }
];
const row = createRawSnippet((item: () => { name: string }) => ({ render: () => `<span>${item().name}</span>` }));

afterEach(() => cleanup());

function mount(onmove: (key: number | string, index: number) => void | Promise<void>, list = items) {
	return render(SortList, {
		props: {
			items: list,
			key: (i: { id: number }) => i.id,
			name: (i: { name: string }) => i.name,
			label: 'Workspaces',
			onmove,
			row
		} as never
	});
}

describe('SortList', () => {
	it('is a named ordered list with the rows in order', () => {
		mount(() => {});
		const list = screen.getByRole('list', { name: 'Workspaces' });
		expect([...list.querySelectorAll(':scope > li')].map((li) => li.querySelector('span')?.textContent)).toEqual([
			'Chinese',
			'Japanese',
			'Korean'
		]);
	});

	it('names Move up and Move down per row; the first cannot go up, the last cannot go down', () => {
		mount(() => {});
		expect((screen.getByRole('button', { name: 'Move Chinese up' }) as HTMLButtonElement).disabled).toBe(true);
		expect((screen.getByRole('button', { name: 'Move Korean down' }) as HTMLButtonElement).disabled).toBe(true);
		expect((screen.getByRole('button', { name: 'Move Japanese up' }) as HTMLButtonElement).disabled).toBe(false);
	});

	it('moves by button: onmove gets the new index, the place is announced, focus moves to the other button at an end', async () => {
		const onmove = vi.fn();
		mount(onmove);
		await fireEvent.click(screen.getByRole('button', { name: 'Move Japanese up' }));
		expect(onmove).toHaveBeenCalledWith(2, 0);
		expect(screen.getByRole('status').textContent).toBe('Japanese is now 1 of 3.');
		await waitFor(() =>
			expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Move Japanese down' }))
		);
	});

	it('announces a failed save', async () => {
		mount(() => Promise.reject(new Error('offline')));
		await fireEvent.click(screen.getByRole('button', { name: 'Move Chinese down' }));
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('Couldn’t save the order. Try again.'));
	});

	it('one row has no move buttons and no grip', () => {
		const { container } = mount(() => {}, [items[0]]);
		expect(screen.queryByRole('button')).toBeNull();
		expect(container.querySelector('.grip')).toBeNull();
	});

	it('keepSlot: a lone row keeps the controls’ space as an empty, hidden slot', () => {
		const { container } = render(SortList, {
			props: {
				items: [items[0]],
				key: (i: { id: number }) => i.id,
				name: (i: { name: string }) => i.name,
				label: 'Workspaces',
				onmove: () => {},
				row,
				keepSlot: true
			} as never
		});
		const slot = container.querySelector('li > .controls');
		expect(slot?.getAttribute('aria-hidden')).toBe('true');
		expect(slot?.childElementCount).toBe(0);
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('the grip is hidden from assistive tech (the buttons do the same)', () => {
		const { container } = mount(() => {});
		for (const grip of container.querySelectorAll('.grip')) expect(grip.getAttribute('aria-hidden')).toBe('true');
	});
});
