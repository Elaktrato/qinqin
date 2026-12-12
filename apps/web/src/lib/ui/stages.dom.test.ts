// The stage parts (v0.11.0 design §6, §9; #355): names in words beside every colour, stages from lib/stages.
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import Donut from './Donut.svelte';
import MasteryRing from './MasteryRing.svelte';
import StageBar from './StageBar.svelte';
import StageKey from './StageKey.svelte';
import StageMark from './StageMark.svelte';
import markSource from './StageMark.svelte?raw';

describe('StageMark', () => {
	it('an image named by the glyph and the stage; a link when it opens something', () => {
		render(StageMark, { glyph: '学', stage: 'mature', lang: 'zh-Hans' });
		expect(screen.getByRole('img', { name: '学, Mature' })).toBeTruthy();
		render(StageMark, { glyph: '习', stage: 'none', href: '/c/习' });
		expect(screen.getByRole('link', { name: '习, Not studied' }).getAttribute('href')).toBe('/c/习');
	});

	it('New and Learning share the lighter bar; not studied has none', () => {
		const { container } = render(StageMark, { glyph: '你', stage: 'new' });
		expect(container.querySelector('.bar.st-learning')).not.toBeNull();
		const none = render(StageMark, { glyph: '龍', stage: 'none' });
		expect(none.container.querySelector('.bar.none')).not.toBeNull();
		expect(markSource).toMatch(/var\(--stage-mastered\)/);
	});
});

describe('MasteryRing', () => {
	it('names the percent and the stage from charStage, shows both when large', () => {
		const { container } = render(MasteryRing, { value: 74 });
		expect(screen.getByRole('img', { name: 'Mastery 74 percent, Mature' })).toBeTruthy();
		expect(container.querySelector('text')!.textContent).toBe('74%');
		expect(container.querySelector('.stage')!.textContent).toBe('Mature');
		expect(container.querySelector('.fill.st-mature')).not.toBeNull();
	});

	it('small has no text; with href it is a link; a given stage wins; 0 has no fill', () => {
		const { container } = render(MasteryRing, { value: 80, size: 's', href: '/stats/学', stage: 'young' });
		expect(screen.getByRole('link', { name: 'Mastery 80 percent, Young' })).toBeTruthy();
		expect(container.querySelector('text')).toBeNull();
		const zero = render(MasteryRing, { value: 0 });
		expect(zero.container.querySelector('.fill')).toBeNull();
	});
});

describe('StageBar', () => {
	it('an image whose name lists the counts in stage order; empty stages take no part', () => {
		const { container } = render(StageBar, { label: 'HSK 1', counts: { mature: 30, new: 12, none: 5 } });
		expect(screen.getByRole('img', { name: 'HSK 1: New: 12, Mature: 30 and Not studied: 5' })).toBeTruthy();
		expect([...container.querySelectorAll('.part')].map((p) => p.className.split(' ')[1])).toEqual([
			'st-new',
			'st-mature'
		]);
	});

	it('says nothing is studied when every count is zero', () => {
		render(StageBar, { counts: {} });
		expect(screen.getByRole('img', { name: 'Nothing studied yet' })).toBeTruthy();
	});
});

describe('StageKey', () => {
	it('lists each stage by name beside its bar', () => {
		render(StageKey, { label: 'Stages' });
		const items = screen.getByRole('list', { name: 'Stages' }).querySelectorAll('li');
		expect([...items].map((li) => li.textContent)).toEqual(['New', 'Learning', 'Young', 'Mature', 'Mastered']);
	});
});

describe('Donut', () => {
	it('an image (or link) named by the caller; parts in order with titles; the rest of the whole is track', () => {
		const { container } = render(Donut, {
			label: 'Characters: 412 of 900',
			value: '412',
			caption: 'of 900',
			total: 900,
			href: '/map',
			segments: [
				{ label: 'Mastered', value: 180, tone: 'mastered' },
				{ label: 'Mature', value: 232, tone: 'mature' },
				{ label: 'Empty', value: 0, tone: 'new' }
			]
		});
		expect(screen.getByRole('link', { name: 'Characters: 412 of 900' })).toBeTruthy();
		const arcs = [...container.querySelectorAll('.arc')];
		expect(arcs.map((a) => a.querySelector('title')!.textContent)).toEqual(['Mastered', 'Mature']);
		expect(arcs[1].getAttribute('stroke-dashoffset')).not.toBe('0.00');
		expect(container.querySelector('.middle')!.textContent).toContain('412');
	});
});
