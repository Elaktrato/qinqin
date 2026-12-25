import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import UsageChart from './UsageChart.svelte';

describe('UsageChart', () => {
	it('draws one labelled bar a day, an empty day as a 1% stub in the quiet colour', () => {
		render(UsageChart, {
			label: 'Active users',
			testid: 'chart',
			bars: [
				{ day: '2026-12-01', value: 4, height: 1, label: '1 Dec: 4' },
				{ day: '2026-12-02', value: 0, height: 0, label: '2 Dec: 0' }
			]
		});
		const list = screen.getByRole('list', { name: 'Active users' });
		expect(list.dataset.testid).toBe('chart');
		const items = list.querySelectorAll('li');
		expect(items).toHaveLength(2);
		expect(items[0].title).toBe('1 Dec: 4');
		expect(items[1].textContent?.trim()).toBe('2 Dec: 0');
		const [full, empty] = [...list.querySelectorAll<HTMLElement>('.bar')];
		expect(full.style.height).toBe('100%');
		expect(full.classList.contains('some')).toBe(true);
		expect(empty.style.height).toBe('1%');
		expect(empty.classList.contains('some')).toBe(false);
	});
});
