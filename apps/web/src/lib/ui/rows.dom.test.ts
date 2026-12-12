// The rows and the controls that live in rows (v0.11.0 design §5, §9; #355): roles, names, keyboard, tokens.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import CheckGrid from './CheckGrid.svelte';
import InlineChoice from './InlineChoice.svelte';
import PointRow from './PointRow.svelte';
import pointRowSource from './PointRow.svelte?raw';
import RadioList from './RadioList.svelte';
import Row from './Row.svelte';
import rowSource from './Row.svelte?raw';
import SearchField from './SearchField.svelte';
import SliderRow from './SliderRow.svelte';
import Stepper from './Stepper.svelte';
import SwitchRow from './SwitchRow.svelte';
import switchSource from './SwitchRow.svelte?raw';

const css = (s: string) => s.slice(s.indexOf('<style>'));

describe('Row', () => {
	it('a link row is a link with a chevron and its value', () => {
		render(Row, { label: 'What you already know', value: 'HSK 1', href: '/settings/known' });
		const link = screen.getByRole('link');
		expect(link.getAttribute('href')).toBe('/settings/known');
		expect(link.textContent).toContain('What you already know');
		expect(link.textContent).toContain('HSK 1');
		expect(link.querySelector('.chevron svg')).not.toBeNull();
	});

	it('a current link row says so (aria-current="page"); its onclick runs as it is followed', async () => {
		const onclick = vi.fn((e: MouseEvent) => e.preventDefault());
		render(Row, { label: 'Grammar', href: '/grammar', current: true, onclick });
		const link = screen.getByRole('link', { name: /Grammar/ });
		expect(link.getAttribute('aria-current')).toBe('page');
		await fireEvent.click(link);
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('an action row is a button without a chevron; danger is red text', async () => {
		const onclick = vi.fn();
		render(Row, { label: 'Sign out everywhere', sub: 'Every device', onclick, danger: true });
		const b = screen.getByRole('button', { name: /Sign out everywhere/ });
		expect(b.querySelector('.chevron')).toBeNull();
		expect(b.className).toContain('danger');
		await fireEvent.click(b);
		expect(onclick).toHaveBeenCalledOnce();
	});

	it('an info row is plain text; its value tone has words, never colour alone', () => {
		const { container } = render(Row, { label: 'Dictionary', value: 'Installed packs', tone: 'good' });
		expect(screen.queryByRole('link')).toBeNull();
		expect(screen.queryByRole('button')).toBeNull();
		expect(container.querySelector('.value.good')!.textContent).toBe('Installed packs');
	});

	it('is at least --row-min high with a --hair line under it', () => {
		expect(css(rowSource)).toMatch(/min-height: var\(--row-min\)/);
		expect(css(rowSource)).toMatch(/border-bottom: 1px solid var\(--hair\)/);
	});
});

describe('PointRow (#491)', () => {
	it('stacks the pattern, the meaning and the note in that order, in one link', () => {
		render(PointRow, {
			pattern: '〜ながら（while）',
			lang: 'ja',
			meaning: 'while doing',
			note: 'Same point as 〜ながら (Level N5)',
			href: '/grammar/p/nagara'
		});
		const link = screen.getByRole('link');
		expect(link.getAttribute('href')).toBe('/grammar/p/nagara');
		const lines = [...link.querySelectorAll('.text > span')].map((el) => [
			el.className.split(' ')[0],
			el.textContent
		]);
		expect(lines).toEqual([
			['pattern', '〜ながら（while）'],
			['meaning', 'while doing'],
			['note', 'Same point as 〜ながら (Level N5)']
		]);
		expect(link.querySelector('.pattern')!.getAttribute('lang')).toBe('ja');
	});

	it('keeps the trailing slot in every row; the check is there only when done, named by its label', () => {
		render(PointRow, { pattern: '〜た', meaning: 'did', href: '/a', done: 'Done' });
		render(PointRow, { pattern: '全然〜ない', meaning: 'not at all', href: '/b' });
		const [done, open] = screen.getAllByRole('link');
		expect(done.querySelector('.slot')).not.toBeNull();
		expect(open.querySelector('.slot')).not.toBeNull();
		expect(screen.getAllByRole('img', { name: 'Done' })).toHaveLength(1);
		expect(done.querySelector('.slot [role="img"]')).not.toBeNull();
		expect(open.querySelector('.slot svg')).toBeNull();
		// The check's name is part of the row's name (a screen reader hears it with the pattern).
		expect(screen.getByRole('link', { name: /〜た.*Done/ })).toBe(done);
	});

	it('shows a value before the slot; muted check and note in tokens, one left edge (no lead column)', () => {
		render(PointRow, { pattern: '〜た', href: '/a', value: 'due', tone: 'accent' });
		expect(screen.getByRole('link', { name: /〜た.*due/ })).toBeTruthy();
		const style = css(pointRowSource);
		expect(style).toMatch(/\.slot \{[^}]*width: var\(--icon-m\)/);
		expect(style).toMatch(/\.check \{[^}]*color: var\(--readable-muted\)/);
		expect(style).toMatch(/\.note \{[^}]*color: var\(--readable-muted\)/);
		expect(pointRowSource).not.toMatch(/lead/);
	});
});

describe('SwitchRow', () => {
	it('is one switch named by its label; a click toggles and reports', async () => {
		const onchange = vi.fn();
		render(SwitchRow, { label: 'Colour the tones', sub: 'Four tone colours', checked: false, onchange });
		const sw = screen.getByRole('switch', { name: /Colour the tones/ });
		expect(sw.getAttribute('aria-checked')).toBe('false');
		await fireEvent.click(sw);
		expect(sw.getAttribute('aria-checked')).toBe('true');
		expect(onchange).toHaveBeenCalledWith(true);
	});

	it('disabled does not toggle', async () => {
		render(SwitchRow, { label: 'Off', checked: false, disabled: true });
		const sw = screen.getByRole('switch');
		await fireEvent.click(sw);
		expect(sw.getAttribute('aria-checked')).toBe('false');
	});

	it('draws the 44×26 track: accent when on, the knob moves (a shape, not only a colour)', () => {
		const c = css(switchSource);
		expect(c).toMatch(/width: 2\.75rem;[\s\S]*height: 1\.625rem/);
		expect(c).toMatch(/\[aria-checked='true'\] \.track \{\s*background: var\(--accent\)/);
		expect(c).toMatch(/\[aria-checked='true'\] \.knob \{[^}]*translate/);
	});
});

describe('RadioList', () => {
	const options = [
		{ value: 'member', label: 'Member', sub: 'Studies' },
		{ value: 'admin', label: 'Administrator' },
		{ value: 'guest', label: 'Guest', disabled: true }
	];

	it('is a named radiogroup; only the chosen radio is in the tab order', () => {
		render(RadioList, { label: 'Server role', value: 'admin', options });
		expect(screen.getByRole('radiogroup', { name: 'Server role' })).toBeTruthy();
		const radios = screen.getAllByRole('radio');
		expect(radios.map((r) => r.getAttribute('aria-checked'))).toEqual(['false', 'true', 'false']);
		expect(radios.map((r) => r.getAttribute('tabindex'))).toEqual(['-1', '0', '-1']);
	});

	it('arrow keys move and choose, skipping disabled options and wrapping', async () => {
		const onchange = vi.fn();
		render(RadioList, { label: 'Server role', value: 'admin', options, onchange });
		const radios = screen.getAllByRole('radio');
		await fireEvent.keyDown(radios[1], { key: 'ArrowDown' });
		expect(onchange).toHaveBeenLastCalledWith('member');
		expect(document.activeElement).toBe(radios[0]);
		await fireEvent.keyDown(radios[0], { key: 'ArrowUp' });
		expect(onchange).toHaveBeenLastCalledWith('admin');
	});
});

describe('CheckGrid', () => {
	it('a fieldset of native checkboxes named by their labels; toggling reports the values', async () => {
		const onchange = vi.fn();
		render(CheckGrid, {
			label: 'In Study all',
			values: ['word'],
			options: [
				{ value: 'word', label: 'Word' },
				{ value: 'tones', label: 'Tones' }
			],
			onchange
		});
		expect(screen.getByRole('group', { name: 'In Study all' })).toBeTruthy();
		const tones = screen.getByRole('checkbox', { name: 'Tones' }) as HTMLInputElement;
		expect((screen.getByRole('checkbox', { name: 'Word' }) as HTMLInputElement).checked).toBe(true);
		await fireEvent.click(tones);
		expect(onchange).toHaveBeenLastCalledWith(['word', 'tones']);
	});
});

describe('CheckGrid options with a language and a sub line (#362 part 2)', () => {
	it('the label carries its lang; the sub line is part of the checkbox name', () => {
		render(CheckGrid, {
			label: 'New words',
			columns: 1,
			options: [{ value: '1', label: '萧索', lang: 'zh-Hans', sub: 'xiāosuǒ · ×3 · New' }]
		});
		const box = screen.getByRole('checkbox', { name: /萧索/ });
		expect(box.closest('label')!.querySelector('.label')!.getAttribute('lang')).toBe('zh-Hans');
		expect(screen.getByRole('checkbox', { name: '萧索 xiāosuǒ · ×3 · New' })).toBeTruthy();
	});
});

describe('InlineChoice', () => {
	const options = [
		{ value: 'mixed', label: 'Mixed' },
		{ value: 'after', label: 'After reviews' },
		{ value: 'before', label: 'Before' }
	];

	it('a radiogroup named by the row label; the arrow keys choose', async () => {
		const onchange = vi.fn();
		render(InlineChoice, { label: 'New cards come', value: 'mixed', options, onchange });
		const group = screen.getByRole('radiogroup', { name: 'New cards come' });
		const radios = screen.getAllByRole('radio');
		expect(group).toBeTruthy();
		await fireEvent.keyDown(radios[0], { key: 'ArrowRight' });
		expect(onchange).toHaveBeenLastCalledWith('after');
		await fireEvent.click(radios[2]);
		expect(onchange).toHaveBeenLastCalledWith('before');
	});

	it('hideLabel names the group without a visible label', () => {
		render(InlineChoice, { label: 'Pinyin', value: 'mixed', options, hideLabel: true });
		expect(screen.getByRole('radiogroup', { name: 'Pinyin' })).toBeTruthy();
	});
});

describe('Stepper', () => {
	it('named buttons around a live number; disabled at the ends; arrows step', async () => {
		const onchange = vi.fn();
		render(Stepper, {
			label: 'New words a day',
			value: 10,
			min: 0,
			max: 15,
			step: 5,
			lessLabel: 'Fewer',
			moreLabel: 'More',
			onchange
		});
		const less = screen.getByRole('button', { name: 'Fewer: New words a day' });
		const more = screen.getByRole('button', { name: 'More: New words a day' });
		await fireEvent.click(more);
		expect(onchange).toHaveBeenLastCalledWith(15);
		expect((more as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.keyDown(less, { key: 'ArrowDown' });
		expect(onchange).toHaveBeenLastCalledWith(10);
		expect(document.querySelector('output')!.getAttribute('aria-live')).toBe('polite');
		expect(screen.getByRole('group', { name: 'New words a day' })).toBeTruthy();
	});
});

describe('SliderRow', () => {
	it('a labelled native range with its value in words and the note as description', () => {
		render(SliderRow, {
			label: 'How much to remember',
			value: 90,
			min: 80,
			max: 97,
			format: (n: number) => `${n}%`,
			note: 'Fewer reviews'
		});
		const slider = screen.getByRole('slider', { name: 'How much to remember' });
		expect(slider.getAttribute('aria-valuetext')).toBe('90%');
		expect(document.getElementById(slider.getAttribute('aria-describedby')!)!.textContent).toBe('Fewer reviews');
	});
});

describe('SearchField', () => {
	it('a searchbox named by its hidden label, with a magnifier', () => {
		const { container } = render(SearchField, { label: 'Search in this deck', placeholder: 'Search in this deck' });
		const box = screen.getByRole('searchbox', { name: 'Search in this deck' });
		expect(box.getAttribute('type')).toBe('search');
		expect(container.querySelector('.adorn svg')).not.toBeNull();
	});
});
