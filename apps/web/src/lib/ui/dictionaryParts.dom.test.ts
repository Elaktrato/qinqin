// The parts #361 and #399 add for the Dictionary: the dictionary row, the character tile, the parts tree, memory over
// time and the meter row (v0.11.0 design §5, §6, §9; Dictionary, DictionaryMany, Character and CharStats boards).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import CharTile from './CharTile.svelte';
import CheckRow from './CheckRow.svelte';
import MemoryLine from './MemoryLine.svelte';
import MeterRow from './MeterRow.svelte';
import PartsTree from './PartsTree.svelte';
import WordRow from './WordRow.svelte';
import { createRawSnippet } from 'svelte';
import SearchField from './SearchField.svelte';

describe('WordRow', () => {
	it('is one link named by what it shows, the word first, then the reading, meaning, tags and ring (WCAG 2.5.3)', async () => {
		const onclick = vi.fn((e: MouseEvent) => e.preventDefault());
		render(WordRow, {
			word: '故乡',
			lang: 'zh-Hans',
			href: '/entry/1',
			reading: 'gùxiāng',
			gloss: 'hometown; native place',
			tags: [
				{ kind: 'own', label: 'Note' },
				{ kind: 'level', label: 'HSK 3' }
			],
			ring: { value: 74, stage: 'mature' },
			onclick
		});
		const link = screen.getByRole('link', { name: /^故乡 gùxiāng hometown; native place/ });
		expect(link.getAttribute('href')).toBe('/entry/1');
		expect(link.getAttribute('aria-label')).toBeNull();
		// TagList orders: the level first.
		expect(screen.getAllByRole('listitem').map((li) => li.textContent!.trim())).toEqual(['HSK 3', 'Note']);
		expect(screen.getByRole('img', { name: /74/ })).toBeTruthy();
		await fireEvent.click(link);
		expect(onclick).toHaveBeenCalledOnce();
	});

	it("a meaning's label (a rude meaning's mark, #789) is a tag before the meaning, part of the row's name", () => {
		const { container } = render(WordRow, {
			word: 'кончать',
			href: '/entry/1',
			gloss: '(vulgar, slang) to come',
			glossLabel: 'vulgar'
		});
		expect(screen.getByRole('link', { name: /^кончать vulgar \(vulgar, slang\) to come$/ })).toBeTruthy();
		expect(container.querySelector('.gloss [data-tag]')?.textContent?.trim()).toBe('vulgar');
	});

	it('without href it is a button; without a ring there is no image; selected is aria-current', () => {
		const a = render(WordRow, { word: '鼓', onclick: vi.fn() });
		expect(screen.getByRole('button', { name: /^鼓/ })).toBeTruthy();
		expect(screen.queryByRole('img')).toBeNull();
		a.unmount();
		render(WordRow, { word: '鼓', href: '/x', selected: true });
		expect(screen.getByRole('link').getAttribute('aria-current')).toBe('true');
	});
});

describe('CharTile', () => {
	it('names the glyph, its reading and its stage in words; the bar follows the stage', () => {
		const { container } = render(CharTile, { glyph: '故', reading: 'gù', stage: 'mature', href: '/entry/2' });
		expect(screen.getByRole('link', { name: '故, gù, Mature' }).getAttribute('href')).toBe('/entry/2');
		expect(container.querySelector('.bar.st-mature')).not.toBeNull();
	});

	it('New shares the Learning bar; not studied has no bar and a muted glyph', () => {
		const a = render(CharTile, { glyph: '顾', stage: 'new', href: '#' });
		expect(a.container.querySelector('.bar.st-learning')).not.toBeNull();
		a.unmount();
		const b = render(CharTile, { glyph: '鼓', stage: 'none', href: '#' });
		expect(b.container.querySelector('.bar.none')).not.toBeNull();
		expect(b.container.querySelector('.char-tile.unstudied')).not.toBeNull();
	});
});

describe('PartsTree', () => {
	it('is a named group of nested lists, each part a link with its meaning', () => {
		render(PartsTree, {
			root: '故',
			label: 'Parts of 故',
			parts: [
				{
					glyph: '古',
					meaning: 'old',
					href: '/entry/3',
					parts: [
						{ glyph: '十', href: '/entry/4' },
						{ glyph: '口', meaning: 'mouth' }
					]
				},
				{ glyph: '攵', meaning: 'tap', href: '/search/parts?p=攵' }
			]
		});
		expect(screen.getByRole('group', { name: 'Parts of 故' })).toBeTruthy();
		expect(screen.getByRole('link', { name: '古, old' }).getAttribute('href')).toBe('/entry/3');
		expect(screen.getByRole('link', { name: '十' })).toBeTruthy();
		// A part without a link is an image, still named.
		expect(screen.getByRole('img', { name: '口, mouth' })).toBeTruthy();
		expect(screen.getAllByRole('list')).toHaveLength(2);
		// The tree sits in its own box (the group), which scrolls a wide tree instead of widening the page.
		const group = screen.getByRole('group', { name: 'Parts of 故' });
		expect(group.classList.contains('parts-tree')).toBe(true);
		expect(group.querySelector(':scope > .tree > .level')).not.toBeNull();
	});
});

describe('MemoryLine', () => {
	it('is one image named by the summary, with a ring per lapse', () => {
		const { container } = render(MemoryLine, {
			label: 'Memory rose from 20 to 86 percent',
			points: [{ value: 20 }, { value: 45 }, { value: 30, lapse: true }, { value: 86 }]
		});
		expect(screen.getByRole('img', { name: 'Memory rose from 20 to 86 percent' })).toBeTruthy();
		expect(container.querySelectorAll('.lapse')).toHaveLength(1);
		expect(container.querySelector('.line')!.getAttribute('d')).toMatch(/^M0 \d+ L/);
	});

	it('one point is a dot, no line', () => {
		const { container } = render(MemoryLine, { label: 'x', points: [{ value: 50 }] });
		expect(container.querySelector('.line')).toBeNull();
		expect(container.querySelector('.dot')).not.toBeNull();
	});
});

describe('MeterRow', () => {
	it('says the value in words; the bar is decoration filled to it in the stage colour', () => {
		const { container } = render(MeterRow, { label: 'Writing', value: 100, stage: 'mastered', valueText: '100%' });
		expect(container.textContent).toContain('Writing');
		expect(container.textContent).toContain('100%');
		const fill = container.querySelector<HTMLElement>('.fill.st-mastered')!;
		expect(parseFloat(fill.style.width)).toBe(100);
		expect(container.querySelector('.track')!.getAttribute('aria-hidden')).toBe('true');
	});

	it('with href it is a link (a word that carries the character)', () => {
		render(MeterRow, {
			label: '故乡',
			value: 88,
			stage: 'mature',
			valueText: '88% · Mature',
			href: '/entry/1',
			lang: 'zh-Hans'
		});
		expect(screen.getByRole('link').getAttribute('href')).toBe('/entry/1');
	});
});

describe('SearchField attributes and trail', () => {
	it('passes input attributes through and draws the trail at the end of the line', () => {
		const trail = createRawSnippet(() => ({ render: () => '<button type="button">Draw a character</button>' }));
		render(SearchField, { label: 'Search', name: 'q', disabled: true, 'data-testid': 'search-input', trail });
		const box = screen.getByRole('searchbox', { name: 'Search' }) as HTMLInputElement;
		expect(box.name).toBe('q');
		expect(box.disabled).toBe(true);
		expect(box.dataset.testid).toBe('search-input');
		expect(screen.getByRole('button', { name: 'Draw a character' })).toBeTruthy();
	});
});

describe('CheckRow', () => {
	it('is one checkbox named by its label, described by the line, the sub line and the value (#361b, Lookups)', async () => {
		const onchange = vi.fn();
		const { container } = render(CheckRow, {
			label: '讨价还价',
			lang: 'zh-Hans',
			word: true,
			text: 'to haggle',
			sub: 'reader · ×3',
			value: 'No card',
			tone: 'accent',
			onchange
		});
		const box = screen.getByRole('checkbox', { name: '讨价还价' });
		expect(box.getAttribute('aria-checked') ?? String((box as HTMLInputElement).checked)).toBe('false');
		const described = (box.getAttribute('aria-describedby') ?? '')
			.split(' ')
			.map((id) => container.querySelector(`[id="${id}"]`)?.textContent);
		expect(described).toEqual(['to haggle', 'reader · ×3', 'No card']);
		expect(container.querySelector('.label')?.getAttribute('lang')).toBe('zh-Hans');
		expect(container.querySelector('.value')?.classList.contains('accent')).toBe(true);
		// A tap anywhere on the row toggles it.
		await fireEvent.click(container.querySelector('.text') as HTMLElement);
		expect((box as HTMLInputElement).checked).toBe(true);
		expect(onchange).toHaveBeenCalledWith(true);
	});

	it('keeps the trail outside the checkbox and can be disabled', () => {
		const trail = createRawSnippet(() => ({ render: () => '<a href="/entry/1">Open</a>' }));
		const { container } = render(CheckRow, { label: 'x', checked: true, disabled: true, trail });
		const box = screen.getByRole('checkbox', { name: 'x' }) as HTMLInputElement;
		expect(box.checked).toBe(true);
		expect(box.disabled).toBe(true);
		expect(container.querySelector('label a')).toBeNull();
		expect(screen.getByRole('link', { name: 'Open' })).toBeTruthy();
	});
});
