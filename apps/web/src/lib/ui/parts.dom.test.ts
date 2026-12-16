// The grade row, faces, tiles, chat and progress lines (v0.11.0 design §9; #355).
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import ChatThread from './ChatThread.svelte';
import ChatThreadHarness from './testing/ChatThreadHarness.svelte';
import FaceStack from './FaceStack.svelte';
import { faceTint } from './faceTint';
import GradeRow from './GradeRow.svelte';
import IconButton from './IconButton.svelte';
import iconButtonSource from './IconButton.svelte?raw';
import IconTile from './IconTile.svelte';
import ProgressLine from './ProgressLine.svelte';
import Face from './Face.svelte';

const grades = [
	{ id: 1, tone: 'again' as const, label: 'Again', detail: '<1m', description: 'next review in 1 minute' },
	{ id: 2, tone: 'hard' as const, label: 'Hard', detail: '6m', description: 'next review in 6 minutes' },
	{ id: 3, tone: 'good' as const, label: 'Good', detail: '3d', description: 'suggested, next review in 3 days' },
	{ id: 4, tone: 'easy' as const, label: 'Easy', detail: '8d', description: 'next review in 8 days' }
];

describe('GradeRow', () => {
	it('four named buttons with the name and the interval as text; the suggestion marked', () => {
		render(GradeRow, { label: 'Grade this card', items: grades, suggested: 3, onpick: vi.fn() });
		expect(screen.getByRole('group', { name: 'Grade this card' })).toBeTruthy();
		const buttons = screen.getAllByRole('button');
		// Named by the visible text (WCAG 2.5.3), the long form as the description.
		expect(buttons.every((b) => !b.hasAttribute('aria-label'))).toBe(true);
		expect(screen.getByRole('button', { name: 'Good 3d', description: 'suggested, next review in 3 days' })).toBe(
			buttons[2]
		);
		expect(buttons.map((b) => b.querySelector('.name')!.textContent)).toEqual(['Again', 'Hard', 'Good', 'Easy']);
		expect(buttons.map((b) => b.querySelector('.detail')!.textContent)).toEqual(['<1m', '6m', '3d', '8d']);
		expect(buttons[2].className).toContain('sugg');
		expect(buttons.every((b) => !b.hasAttribute('aria-pressed'))).toBe(true);
	});

	it('reports keyboard activation apart from a click; chosen makes toggles with a note', async () => {
		const onpick = vi.fn();
		render(GradeRow, {
			label: 'Grade',
			items: grades.map((g) => ({ ...g, note: 'your grade' })),
			chosen: 1,
			onpick
		});
		const buttons = screen.getAllByRole('button');
		expect(buttons.map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false', 'false', 'false']);
		expect(buttons[0].textContent).toContain('your grade');
		await fireEvent.click(buttons[3], { detail: 0 });
		await fireEvent.click(buttons[3], { detail: 1 });
		expect(onpick.mock.calls).toEqual([
			[4, 'activation'],
			[4, 'click']
		]);
	});
});

describe('Face and FaceStack', () => {
	it('a face keeps its tint for a name; an explicit tint wins', () => {
		expect(faceTint('Mei')).toBe(faceTint(' mei '));
		expect([0, 1, 2, 3]).toContain(faceTint('Jonas'));
		const { container } = render(Face, { name: 'Mei', tint: 2 });
		expect(container.querySelector('.face')!.className).toContain('tint-2');
		expect(container.querySelector('.face')!.textContent).toBe('M');
	});

	it('a stack is one named image with at most max faces and +n', () => {
		const { container } = render(FaceStack, {
			label: 'Mei, Jonas and 2 others',
			max: 2,
			people: [{ name: 'Mei' }, { name: 'Jonas' }, { name: 'Lina' }, { name: 'Bo' }]
		});
		expect(screen.getByRole('img', { name: 'Mei, Jonas and 2 others' })).toBeTruthy();
		expect(container.querySelectorAll('.face')).toHaveLength(2);
		expect(container.querySelector('.more')!.textContent).toBe('+2');
	});
});

describe('IconButton', () => {
	it('is named, and a 44px round target everywhere (not only on touch)', () => {
		render(IconButton, { label: 'Play pronunciation', icon: 'sound', tone: 'accent' });
		const b = screen.getByRole('button', { name: 'Play pronunciation' });
		expect(b.className).toContain('accent');
		const css = iconButtonSource.slice(iconButtonSource.indexOf('<style>'));
		expect(css).toMatch(/\.icon-button \{[^}]*min-width: var\(--hit\);[^}]*min-height: var\(--hit\)/);
		expect(css).not.toMatch(/pointer: coarse/);
	});
});

describe('IconTile', () => {
	it('a link with its label; the badge in words in the name', () => {
		render(IconTile, { label: 'Cards', icon: 'study', href: '/cards', badge: '48', badgeLabel: '48 due' });
		const link = screen.getByRole('link', { name: 'Cards, 48 due' });
		expect(link.getAttribute('href')).toBe('/cards');
		render(IconTile, { label: 'Grammar', icon: 'grammar', href: '/grammar' });
		expect(screen.getByRole('link', { name: 'Grammar' })).toBeTruthy();
	});

	it('a button form: the short label shown, the full name spoken, muted and disabled looks (#362)', async () => {
		const onclick = vi.fn();
		const { container } = render(IconTile, {
			label: 'Deck',
			name: 'Add to a deck (already in 2)',
			icon: 'add',
			size: 'small',
			tone: 'muted',
			onclick
		});
		const button = screen.getByRole('button', { name: 'Add to a deck (already in 2)' });
		expect(button.textContent).toContain('Deck');
		expect(container.querySelector('.icon-tile.muted')).not.toBeNull();
		await fireEvent.click(button);
		expect(onclick).toHaveBeenCalledTimes(1);
		render(IconTile, { label: 'Sentence', icon: 'add', size: 'small', disabled: true, onclick: vi.fn() });
		expect((screen.getByRole('button', { name: 'Sentence' }) as HTMLButtonElement).disabled).toBe(true);
	});
});

describe('ChatThread', () => {
	it('a named log; own messages are marked and each has its language', () => {
		const { container } = render(ChatThread, {
			label: 'Questions',
			messages: [
				{ id: 1, who: 'Tutor', mine: false, text: '了 goes after the second one.' },
				{ id: 2, who: 'You', mine: true, text: '我去了超市？', lang: 'zh-Hans' }
			]
		});
		expect(screen.getByRole('log', { name: 'Questions' })).toBeTruthy();
		const items = container.querySelectorAll('li');
		expect(items[1].className).toContain('mine');
		expect(items[1].querySelector('p')!.getAttribute('lang')).toBe('zh-Hans');
		expect(items[0].querySelector('.who')!.textContent).toBe('Tutor');
	});
});

describe('ChatThread with notes and rich bodies (#362)', () => {
	it('a note line under a message in its tone; a body snippet replaces the plain text', () => {
		const { container } = render(ChatThreadHarness);
		const items = container.querySelectorAll('li');
		expect(items[1].querySelector('.note')!.textContent).toBe('Good. 斤 is just right here.');
		expect(items[1].querySelector('.note')!.className).toContain('good');
		expect(items[0].querySelector('.note')).toBeNull();
		expect(items[0].querySelector('button.word')!.textContent).toBe('你好');
	});
});

describe('ChatThread with a block body (#362 part 2)', () => {
	it('block: the message body is a div that may hold paragraphs; the bubble look stays', () => {
		const { container } = render(ChatThreadHarness, { block: true });
		const items = container.querySelectorAll('li');
		const body = items[1].querySelector('.text')!;
		expect(body.tagName).toBe('DIV');
		expect(body.getAttribute('lang')).toBe('zh-Hans');
		expect(items[1].className).toContain('mine');
		expect(items[0].querySelector('.text')!.tagName).toBe('DIV');
	});
	it('without block the body stays a paragraph', () => {
		const { container } = render(ChatThreadHarness);
		expect(container.querySelector('li .text')!.tagName).toBe('P');
	});
});

describe('ProgressLine', () => {
	it('a progressbar with its value in words; segments and dots mark the current step', () => {
		render(ProgressLine, { label: 'Session progress', value: 7, max: 20, text: '7/20', showText: true });
		const bar = screen.getByRole('progressbar', { name: 'Session progress' });
		expect(bar.getAttribute('aria-valuenow')).toBe('7');
		expect(bar.getAttribute('aria-valuetext')).toBe('7/20');
		const steps = render(ProgressLine, { label: 'Lesson steps', value: 2, max: 4, steps: true });
		expect(steps.container.querySelectorAll('.seg.done')).toHaveLength(2);
		const dots = render(ProgressLine, { label: 'Setup', value: 3, max: 4, steps: true, dots: true });
		expect(dots.container.querySelectorAll('.seg.current')).toHaveLength(1);
		expect(screen.getByRole('progressbar', { name: 'Setup' }).getAttribute('aria-valuemin')).toBe('1');
	});
});
