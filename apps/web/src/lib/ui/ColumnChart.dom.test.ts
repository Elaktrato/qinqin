import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import ColumnChart from './ColumnChart.svelte';

const columns = [
	{ key: 'a', value: 2, tip: 'Mon: 2', axis: 'Mon' },
	{ key: 'b', value: 8, tip: 'Tue: 8', axis: '' },
	{ key: 'c', value: 0, tip: 'Wed: 0', axis: 'Wed', current: true }
];

describe('ColumnChart', () => {
	it('is a slider over the columns: the arrows pick one and the line says it, Escape returns to the caption', async () => {
		const { container } = render(ColumnChart, {
			columns,
			label: 'Reviews per day',
			caption: 'Best day: Tue, 8',
			format: String
		});
		const slider = screen.getByRole('slider', { name: 'Reviews per day' });
		const line = container.querySelector('.readout')!;
		expect(line.textContent).toBe('Best day: Tue, 8');
		expect(slider.getAttribute('aria-valuetext')).toBe('Best day: Tue, 8');
		// Unpicked, the slider reports the best column; the arrows move from it.
		expect(slider.getAttribute('aria-valuenow')).toBe('2');
		await fireEvent.keyDown(slider, { key: 'ArrowRight' });
		expect(slider.getAttribute('aria-valuetext')).toBe('Wed: 0');
		expect(slider.getAttribute('aria-valuenow')).toBe('3');
		await fireEvent.keyDown(slider, { key: 'ArrowLeft' });
		expect(line.textContent).toBe('Tue: 8');
		await fireEvent.keyDown(slider, { key: 'PageUp' });
		expect(line.textContent).toBe('Wed: 0');
		await fireEvent.keyDown(slider, { key: 'Home' });
		expect(line.textContent).toBe('Mon: 2');
		await fireEvent.keyDown(slider, { key: 'Escape' });
		expect(line.textContent).toBe('Best day: Tue, 8');
	});

	it('draws the best column in the accent, the current one outlined, and the given axis texts only', () => {
		const { container } = render(ColumnChart, { columns, label: 'x', caption: 'y', format: String });
		const bars = container.querySelectorAll('.bar');
		expect(bars[1].classList.contains('best')).toBe(true);
		expect(bars[2].classList.contains('current')).toBe(true);
		expect(bars[2].classList.contains('none')).toBe(true);
		expect([...container.querySelectorAll('.axis span')].map((s) => s.textContent)).toEqual(['Mon', 'Wed']);
	});
});
