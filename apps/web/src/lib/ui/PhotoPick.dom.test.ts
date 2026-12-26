import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import PhotoPick from './PhotoPick.svelte';

describe('PhotoPick', () => {
	it('offers the camera first and the gallery second, both for images, and hands either change on', async () => {
		const onPick = vi.fn();
		render(PhotoPick, { takeLabel: 'Take a photo', chooseLabel: 'Choose a photo', onPick });
		const take = screen.getByLabelText('Take a photo') as HTMLInputElement;
		const choose = screen.getByLabelText('Choose a photo') as HTMLInputElement;
		expect(take.getAttribute('capture')).toBe('environment');
		expect(choose.hasAttribute('capture')).toBe(false);
		for (const input of [take, choose]) {
			expect(input.type).toBe('file');
			expect(input.accept).toBe('image/jpeg,image/png,image/webp');
		}
		expect(take.closest('label')!.className).toContain('primary');
		expect(choose.closest('label')!.className).not.toContain('primary');
		await fireEvent.change(choose);
		await fireEvent.change(take);
		expect(onPick).toHaveBeenCalledTimes(2);
		expect((onPick.mock.calls[0][0] as Event).target).toBe(choose);
	});
});
