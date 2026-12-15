// The parts #358 adds for Home and the Study place: Study all with its koi, the stage totals, the small icon tile and
// a switch row's value (v0.11.0 design §5, §7, §9; Main, Study and Start boards).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import IconTile from './IconTile.svelte';
import KoiField from './KoiField.svelte';
import StageTotals from './StageTotals.svelte';
import StudyAllButton from './StudyAllButton.svelte';
import SwitchRow from './SwitchRow.svelte';

describe('StudyAllButton', () => {
	it('is one button named by its words, with the koi inside its fill', async () => {
		const onclick = vi.fn();
		const { container } = render(StudyAllButton, {
			label: 'Study all',
			count: '64',
			name: 'Study all, 64 cards',
			onclick
		});
		const button = screen.getByRole('button', { name: 'Study all, 64 cards' });
		expect(button.textContent).toContain('64');
		const pond = container.querySelector('.koi-field');
		expect(pond?.classList.contains('on-accent')).toBe(true);
		expect(button.contains(pond)).toBe(true);
		await fireEvent.click(button);
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('hub: the sub line; koi off leaves the pond out; still keeps them still', () => {
		const { container, unmount } = render(StudyAllButton, {
			label: 'Study all',
			size: 'hub',
			sub: '48 cards · 3 grammar',
			onclick: vi.fn(),
			still: true,
			logo: 'M0 0h10v10z'
		});
		expect(screen.getByRole('button').textContent).toContain('48 cards · 3 grammar');
		expect(container.querySelector('.logo path')?.getAttribute('d')).toBe('M0 0h10v10z');
		expect(container.querySelector('.koi-field.swim')).toBeNull();
		unmount();
		const off = render(StudyAllButton, { label: 'Study all', onclick: vi.fn(), koi: false });
		expect(off.container.querySelector('.koi-field')).toBeNull();
	});
});

describe('KoiField tone', () => {
	it('on-accent marks the pond for the fill colour; the default pond does not', () => {
		const a = render(KoiField, { seed: 3, count: 2, tone: 'on-accent' });
		expect(a.container.querySelector('.koi-field')!.classList.contains('on-accent')).toBe(true);
		const b = render(KoiField, { seed: 3, count: 2 });
		expect(b.container.querySelector('.koi-field')!.classList.contains('on-accent')).toBe(false);
	});
});

describe('StageTotals', () => {
	it('lists the five stages with their totals and names, in order', () => {
		render(StageTotals, {
			label: "What you're studying",
			counts: { new: 1, learning: 2, young: 3, mature: 1234, mastered: 0 }
		});
		const list = screen.getByRole('list', { name: "What you're studying" });
		const items = [...list.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(items).toEqual(['1 New', '2 Learning', '3 Young', '1,234 Mature', '0 Mastered']);
	});
});

describe('IconTile small', () => {
	it('a smaller tile with the same name', () => {
		const { container } = render(IconTile, { label: 'Drills', href: '/practice', icon: 'repeat', size: 'small' });
		expect(screen.getByRole('link', { name: 'Drills' })).toBeTruthy();
		expect(container.querySelector('.icon-tile.small svg')?.getAttribute('width')).toBe('24');
	});
});

describe('SwitchRow value', () => {
	it('shows the value before the switch, inside its name', () => {
		render(SwitchRow, { label: 'Vocab', value: '58', checked: true });
		expect(screen.getByRole('switch', { name: 'Vocab 58' }).getAttribute('aria-checked')).toBe('true');
	});
});
