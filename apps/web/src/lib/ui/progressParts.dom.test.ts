// The parts #363 adds for Progress: the trend line, the share bar, the month as dots and the stacked day bars
// (v0.11.0 design §6, §9; Progress and ProgressForecast boards).
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import DayStack from './DayStack.svelte';
import MonthDots from './MonthDots.svelte';
import ShareBar from './ShareBar.svelte';
import TrendLine, { niceMax } from './TrendLine.svelte';

describe('TrendLine', () => {
	it('is one image named by the caller, with a title for every day and the scale values', () => {
		const { container } = render(TrendLine, {
			label: 'Reviews a day over 3 days, 41 on average',
			average: 41,
			points: [
				{ value: 38, tip: '1 Dec: 38 reviews' },
				{ value: 0, tip: '2 Dec: no reviews' },
				{ value: 81, tip: 'Today: 81 reviews' }
			]
		});
		expect(screen.getByRole('img', { name: 'Reviews a day over 3 days, 41 on average' })).toBeTruthy();
		expect([...container.querySelectorAll('title')].map((t) => t.textContent)).toEqual([
			'1 Dec: 38 reviews',
			'2 Dec: no reviews',
			'Today: 81 reviews'
		]);
		expect([...container.querySelectorAll('.tick')].map((t) => t.textContent)).toEqual(['100', '50']);
		expect(container.querySelector('.average')).not.toBeNull();
		expect(container.querySelector('.last')).not.toBeNull();
	});

	it('scales to 1, 2 or 5 times a power of ten, at least 10', () => {
		expect(niceMax(0)).toBe(10);
		expect(niceMax(1)).toBe(10);
		expect(niceMax(7)).toBe(10);
		expect(niceMax(11)).toBe(20);
		expect(niceMax(81)).toBe(100);
		expect(niceMax(120)).toBe(200);
		expect(niceMax(400)).toBe(500);
		expect(niceMax(500)).toBe(500);
	});
});

describe('ShareBar', () => {
	it('names each part in its legend, in the chart colours by order; an empty part is left out', () => {
		const { container } = render(ShareBar, {
			label: 'Time this week by area',
			parts: [
				{ label: 'Flashcards', value: 118, text: '1 h 58 min' },
				{ label: 'Reading', value: 0, text: '0 min' },
				{ label: 'Grammar', value: 28, text: '28 min' }
			]
		});
		const list = screen.getByRole('list', { name: 'Time this week by area' });
		expect([...list.querySelectorAll('li')].map((li) => li.textContent!.replace(/\s+/g, ' ').trim())).toEqual([
			'Flashcards 1 h 58 min',
			'Grammar 28 min'
		]);
		expect([...container.querySelectorAll('.bar .part')].map((p) => p.className.match(/c\d/)![0])).toEqual([
			'c1',
			'c3'
		]);
		expect(container.querySelector('.bar')!.getAttribute('aria-hidden')).toBe('true');
	});
});

describe('ShareBar as a pie', () => {
	it('draws the shown parts as slices in the same colours, clockwise from the top', () => {
		const { container } = render(ShareBar, {
			label: 'Time this week by area',
			shape: 'pie',
			parts: [
				{ label: 'Flashcards', value: 3, text: '3 min' },
				{ label: 'Reading', value: 0, text: '0 min' },
				{ label: 'Grammar', value: 1, text: '1 min' }
			]
		});
		expect(container.querySelector('.bar')).toBeNull();
		const disc = container.querySelector('svg.disc')!;
		expect(disc.getAttribute('aria-hidden')).toBe('true');
		const slices = [...disc.querySelectorAll('path.slice')];
		expect(slices.map((p) => p.getAttribute('class')!.match(/c\d/)![0])).toEqual(['c1', 'c3']);
		// Flashcards: 3/4 of the circle from 12 o'clock round to 9 o'clock (the large arc).
		expect(slices[0].getAttribute('d')).toBe('M 50 50 L 50.00 2.00 A 48 48 0 1 1 2.00 50.00 Z');
		expect(slices.map((p) => p.querySelector('title')!.textContent)).toEqual([
			'Flashcards: 3 min',
			'Grammar: 1 min'
		]);
		expect(screen.getByRole('list', { name: 'Time this week by area' }).querySelectorAll('li')).toHaveLength(2);
	});

	it('a single part is a whole circle', () => {
		const { container } = render(ShareBar, {
			label: 'Time this week by area',
			shape: 'pie',
			parts: [{ label: 'Flashcards', value: 5, text: '5 min' }]
		});
		expect(container.querySelectorAll('path.slice')).toHaveLength(0);
		expect(container.querySelectorAll('circle.slice.c1')).toHaveLength(1);
	});
});

describe('MonthDots', () => {
	const cell = (
		day: string | null,
		over: Partial<{ future: boolean; today: boolean; vacation: boolean; share: number }> = {}
	) => ({
		day,
		future: false,
		today: false,
		vacation: false,
		share: 0,
		tip: day ?? '',
		...over
	});

	it('one named image; a dot for each day so far, sized by its share, the rest empty', () => {
		const { container } = render(MonthDots, {
			label: 'December: goal met on 1 of 2 days',
			weekdays: ['M', 'T', 'W', 'T', 'F', 'S', 'S'],
			cells: [
				cell(null),
				cell('2026-12-01', { share: 1 }),
				cell('2026-12-02', { vacation: true }),
				cell('2026-12-03', { share: 0 }),
				cell('2026-12-04', { today: true, share: 0.5 }),
				cell('2026-12-05', { future: true }),
				cell('2026-12-06', { future: true })
			]
		});
		expect(screen.getByRole('img', { name: 'December: goal met on 1 of 2 days' })).toBeTruthy();
		const dots = [...container.querySelectorAll('.dot')] as HTMLElement[];
		expect(dots).toHaveLength(4);
		expect(dots[0].style.width).toBe('22px');
		expect(dots[1].classList.contains('vacation')).toBe(true);
		expect(dots[2].classList.contains('none')).toBe(true);
		expect(dots[3].classList.contains('today')).toBe(true);
		expect(dots[3].style.width).toBe('16px');
	});
});

describe('DayStack', () => {
	const day = (key: string, over: Partial<Record<string, unknown>> = {}) => ({
		key,
		label: key.slice(-2),
		tip: key,
		today: false,
		vacation: false,
		mature: 0,
		young: 0,
		learning: 0,
		fresh: 0,
		...over
	});

	it('one named image with a key naming every colour; the busiest day carries its number, vacation says off, the marker its label', () => {
		const { container } = render(DayStack, {
			label: 'Reviews due a day for the next 4 days; busiest 30',
			offLabel: 'off',
			keyLabel: 'Key',
			names: { mature: 'Mature', young: 'Young', learning: 'Learning', fresh: 'New' },
			marker: { key: 'd4', label: 'Exam' },
			days: [
				day('d1', { today: true, mature: 10, young: 5, fresh: 5 }),
				day('d2', { mature: 20, learning: 10 }),
				day('d3', { vacation: true, mature: 99 }),
				day('d4', { young: 3 })
			]
		});
		expect(screen.getByRole('img', { name: 'Reviews due a day for the next 4 days; busiest 30' })).toBeTruthy();
		expect(container.querySelector('.peak')!.textContent).toBe('30');
		expect(container.querySelector('.column.vacation .off')!.textContent).toBe('off');
		expect(container.querySelector('.column.vacation .part')).toBeNull();
		expect(container.querySelector('.marker-label')!.textContent).toBe('Exam');
		expect(container.querySelector('.axis .today')!.textContent).toBe('d1');
		expect(container.querySelectorAll('.column')[0].querySelectorAll('.part')).toHaveLength(3);
		const key = screen.getByRole('list', { name: 'Key' });
		expect([...key.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'Mature',
			'Young',
			'Learning',
			'New'
		]);
		expect([...key.querySelectorAll('.swatch')].map((s) => s.classList[1])).toEqual([
			'mature',
			'young',
			'learning',
			'fresh'
		]);
	});
});
