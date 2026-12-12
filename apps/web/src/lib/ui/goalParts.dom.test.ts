import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import BarRow from './BarRow.svelte';
import DayBars from './DayBars.svelte';
import RingMeter from './RingMeter.svelte';
import Stepper from './Stepper.svelte';

afterEach(cleanup);

describe('RingMeter', () => {
	it('is an image named in words, filled to the share, its percent inside', () => {
		const { container } = render(RingMeter, { label: 'Main goal: 34 of 50 reviews', value: 0.68 });
		expect(screen.getByRole('img', { name: 'Main goal: 34 of 50 reviews' })).toBeTruthy();
		expect(container.querySelector('text')?.textContent).toBe('68%');
		expect(container.querySelector('.fill')?.getAttribute('stroke-dasharray')).toMatch(/^188\.0 276\.5$/);
	});

	it('draws more than the goal as full, off as the track alone, small without text', () => {
		const { container } = render(RingMeter, { label: 'Today', value: 1.4, size: 's' });
		expect(container.querySelector('text')).toBeNull();
		const [len, all] = container.querySelector('.fill')!.getAttribute('stroke-dasharray')!.split(' ');
		expect(len).toBe(all);
		cleanup();
		const off = render(RingMeter, { label: 'Monday: on a break', value: 0.5, off: true, size: 's' });
		expect(off.container.querySelector('.fill')).toBeNull();
	});
});

describe('DayBars', () => {
	const days = [10, 0, 20].map((value, i) => ({
		key: `d${i}`,
		label: ['Mon', 'Tue', 'Wed'][i],
		tip: `Day ${i}: ${value} points`,
		value,
		today: i === 2
	}));

	it('is a list read day by day, the busiest full height, nothing a stub', () => {
		const { container } = render(DayBars, {
			label: 'Activity by day',
			days: [...days, { key: 'd3', label: 'Thu', tip: 'Thursday: to come', value: 0, future: true }]
		});
		const list = screen.getByRole('list', { name: 'Activity by day' });
		expect(
			within(list)
				.getAllByRole('listitem')
				.map((li) => li.querySelector('.visually-hidden')?.textContent)
		).toEqual(['Day 0: 10 points', 'Day 1: 0 points', 'Day 2: 20 points', 'Thursday: to come']);
		const bars = [...container.querySelectorAll<HTMLElement>('.bar')];
		expect(bars.map((b) => b.style.height)).toEqual(['50%', '3%', '100%']);
		expect(bars[1].classList.contains('none')).toBe(true);
		expect(container.querySelectorAll('li')[2].classList.contains('today')).toBe(true);
	});
});

describe('BarRow', () => {
	it('a button with its label and value, the bar decorative', async () => {
		let opened = 0;
		const { container } = render(BarRow, {
			label: 'Read 20 minutes',
			value: '12 of 20 min',
			share: 0.6,
			onclick: () => opened++
		});
		const button = screen.getByRole('button', { name: /Read 20 minutes\s*12 of 20 min/ });
		await fireEvent.click(button);
		expect(opened).toBe(1);
		expect(container.querySelector<HTMLElement>('.fill')?.style.width).toBe('60%');
		expect(container.querySelector('.track')?.getAttribute('aria-hidden')).toBe('true');
	});

	it('a link with a sub line; plain without an action', () => {
		render(BarRow, {
			label: 'HSK 4 by 21 December',
			value: '24 days left',
			share: 0.81,
			sub: '1,284 of 1,584 words',
			href: '/plan'
		});
		expect(screen.getByRole('link').getAttribute('href')).toBe('/plan');
		expect(screen.getByText('1,284 of 1,584 words')).toBeTruthy();
	});
});

describe('Stepper big', () => {
	it('names the group by its label, shows the unit under the number and steps with onstep', async () => {
		let value = 50;
		render(Stepper, {
			big: true,
			label: 'Reviews a day',
			sub: 'reviews',
			value,
			min: 1,
			max: 9999,
			lessLabel: 'Less',
			moreLabel: 'More',
			onstep: (dir: 1 | -1) => value + dir * 10,
			onchange: (v: number) => (value = v)
		});
		expect(screen.getByRole('group', { name: 'Reviews a day' })).toBeTruthy();
		expect(screen.getByText('reviews')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'More: Reviews a day' }));
		expect(value).toBe(60);
		expect(screen.getByRole('status').textContent).toBe('60');
	});
});
