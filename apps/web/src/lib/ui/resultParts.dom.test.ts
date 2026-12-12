// The parts #360's second PR adds: the head of a result view, a grid of keys and a card's grade trail (v0.11.0
// design §5, §9; RoundDone, CourseResult, HangulBuild, CardDetail boards).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import GradeTrail from './GradeTrail.svelte';
import KeyGrid from './KeyGrid.svelte';
import ResultHead from './ResultHead.svelte';

describe('ResultHead', () => {
	it('is the view heading with its kicker, line and score in words', () => {
		const { container } = render(ResultHead, {
			title: 'Round done',
			kicker: 'Tone pairs',
			line: '16 of 20 right',
			score: { value: 16, max: 20, text: '16 of 20 right' }
		});
		const h1 = screen.getByRole('heading', { level: 1, name: 'Round done' });
		expect(h1.getAttribute('tabindex')).toBe('-1');
		expect(container.querySelector('.kicker')?.textContent).toBe('Tone pairs');
		expect(container.querySelector('.line')?.textContent).toBe('16 of 20 right');
		const bar = screen.getByRole('progressbar', { name: 'Round done' });
		expect(bar.getAttribute('aria-valuetext')).toBe('16 of 20 right');
		expect(bar.getAttribute('aria-valuenow')).toBe('16');
	});

	it('no score: no progress bar; align start marks the head', () => {
		const { container } = render(ResultHead, { title: 'Passed · 85 %', align: 'start' });
		expect(screen.queryByRole('progressbar')).toBeNull();
		expect(container.querySelector('.result-head')?.classList.contains('start')).toBe(true);
	});
});

describe('KeyGrid', () => {
	const options = ['ㄱ', 'ㄴ', 'ㄷ', 'ㄹ'].map((j) => ({ value: j, label: j }));

	it('a radiogroup: a click chooses, the chosen key alone is in the tab order', async () => {
		const onchange = vi.fn();
		render(KeyGrid, { label: 'Consonants', value: 'ㄴ', options, columns: 2, lang: 'ko', onchange });
		const group = screen.getByRole('radiogroup', { name: 'Consonants' });
		const keys = screen.getAllByRole('radio');
		expect(keys.map((k) => k.getAttribute('tabindex'))).toEqual(['-1', '0', '-1', '-1']);
		expect(keys[0].getAttribute('lang')).toBe('ko');
		await fireEvent.click(keys[2]);
		expect(onchange).toHaveBeenCalledWith('ㄷ');
		expect(keys[2].getAttribute('aria-checked')).toBe('true');
		expect(group).toBeTruthy();
	});

	it('arrow keys move by one, up and down by a row, wrapping', async () => {
		const onchange = vi.fn();
		render(KeyGrid, { label: 'Consonants', value: 'ㄱ', options, columns: 2, onchange });
		const group = screen.getByRole('radiogroup');
		await fireEvent.keyDown(group, { key: 'ArrowDown' });
		expect(onchange).toHaveBeenLastCalledWith('ㄷ');
		await fireEvent.keyDown(group, { key: 'ArrowRight' });
		expect(onchange).toHaveBeenLastCalledWith('ㄹ');
		await fireEvent.keyDown(group, { key: 'ArrowRight' });
		expect(onchange).toHaveBeenLastCalledWith('ㄱ');
		expect(document.activeElement?.textContent).toBe('ㄱ');
	});
});

describe('GradeTrail', () => {
	it('a named list of reviews, each named by its grade; Again is drawn as a ring', () => {
		const { container } = render(GradeTrail, {
			label: 'Last 3 reviews, oldest first',
			reviews: [
				{ grade: 1, name: 'Review 1: Again' },
				{ grade: 3, name: 'Review 2: Good' },
				{ grade: 4, name: 'Review 3: Easy' }
			]
		});
		const list = screen.getByRole('list', { name: 'Last 3 reviews, oldest first' });
		expect([...list.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'Review 1: Again',
			'Review 2: Good',
			'Review 3: Easy'
		]);
		expect(container.querySelector('li.again')?.getAttribute('title')).toBe('Review 1: Again');
		expect(container.querySelectorAll('li.easy')).toHaveLength(1);
	});
});
