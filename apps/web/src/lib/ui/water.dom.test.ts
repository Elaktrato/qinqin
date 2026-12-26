// The water parts (#357, design §7): ripples on a day, the lotus on today, the koi pond, the session-done check,
// the server-screen rings and the course stream. Reduced motion stops every animation: in script (no animated
// state is ever rendered) and in CSS (each moving part has a reduced-motion block that sets `animation: none`).
import { render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import CourseStream from './CourseStream.svelte';
import DoneCheck from './DoneCheck.svelte';
import doneSource from './DoneCheck.svelte?raw';
import KoiField from './KoiField.svelte';
import koiSource from './KoiField.svelte?raw';
import LotusMark from './LotusMark.svelte';
import RippleMark from './RippleMark.svelte';
import rippleSource from './RippleMark.svelte?raw';
import ServerRings from './ServerRings.svelte';
import serverSource from './ServerRings.svelte?raw';
import { streamPath } from './water';

function reducedMotion(on: boolean): void {
	vi.stubGlobal('matchMedia', (q: string) => ({
		matches: on && q === '(prefers-reduced-motion: reduce)',
		media: q,
		addEventListener() {},
		removeEventListener() {}
	}));
}

afterEach(() => vi.unstubAllGlobals());

describe('RippleMark', () => {
	it('a full day: the drop and three rings; animated after its delay', () => {
		reducedMotion(false);
		const { container } = render(RippleMark, { strength: 1, animate: true, delay: 1200 });
		const svg = container.querySelector('svg.ripple-mark') as SVGElement;
		expect(svg.querySelectorAll('.rip')).toHaveLength(3);
		expect(svg.querySelector('.drop')).not.toBeNull();
		expect(svg.getAttribute('data-animated')).toBe('true');
		expect(svg.classList.contains('play')).toBe(true);
		expect(svg.style.getPropertyValue('--d')).toBe('1200ms');
		expect(svg.getAttribute('aria-hidden')).toBe('true');
	});

	it('still afterwards: no animation without `animate`', () => {
		reducedMotion(false);
		const { container } = render(RippleMark, { strength: 0.5 });
		const svg = container.querySelector('svg.ripple-mark') as SVGElement;
		expect(svg.querySelectorAll('.rip')).toHaveLength(2);
		expect(svg.classList.contains('play')).toBe(false);
	});

	it('reduced motion: never animated, even when asked', () => {
		reducedMotion(true);
		const { container } = render(RippleMark, { strength: 1, animate: true, delay: 300 });
		const svg = container.querySelector('svg.ripple-mark') as SVGElement;
		expect(svg.classList.contains('play')).toBe(false);
		expect(svg.hasAttribute('data-animated')).toBe(false);
	});

	it('a vacation day is a dashed ring; with a label the mark is named', () => {
		reducedMotion(false);
		const { container } = render(RippleMark, { strength: 0, vacation: true, label: 'Mon, on vacation' });
		expect(container.querySelector('.rip1')?.getAttribute('stroke-dasharray')).toBe('2 3');
		expect(screen.getByRole('img', { name: 'Mon, on vacation' })).toBeTruthy();
	});
});

describe('LotusMark', () => {
	it('is in bloom by default, on the soft circle, named when it has a label', () => {
		const { container } = render(LotusMark, { label: 'Today' });
		const mark = screen.getByRole('img', { name: 'Today' });
		expect(mark.dataset.stage).toBe('bloom');
		expect(mark.classList).toContain('pool');
		expect(container.querySelectorAll('.petal')).toHaveLength(7);
		expect(container.querySelector('.pod')).not.toBeNull();
	});

	it.each([
		['soil', ['pad']],
		['sprout', ['pad', 'petal', 'water']],
		['bud', ['pad', 'petal', 'water']],
		['opening', ['pad', 'petal', 'pod', 'water']],
		['bloom', ['pad', 'petal', 'pod', 'water']],
		['resting', ['moon']]
	] as const)('%s draws %j, coloured by class only (#107)', (stage, areas) => {
		const { container } = render(LotusMark, { stage, plain: true });
		const paths = [...container.querySelectorAll('path')];
		expect([...new Set(paths.map((p) => p.classList[0]))].sort()).toEqual(areas);
		expect(paths.some((p) => p.hasAttribute('fill') || p.hasAttribute('style'))).toBe(false);
		const mark = container.querySelector('.lotus-mark');
		expect(mark?.getAttribute('aria-hidden')).toBe('true');
		expect(mark?.classList).not.toContain('pool');
	});
});

describe('KoiField', () => {
	it('the same seed draws the same pond', () => {
		reducedMotion(false);
		const a = render(KoiField, { seed: 11, count: 9, width: 390, height: 560 }).container.innerHTML;
		const b = render(KoiField, { seed: 11, count: 9, width: 390, height: 560 }).container.innerHTML;
		const c = render(KoiField, { seed: 12, count: 9, width: 390, height: 560 }).container.innerHTML;
		expect(a).toBe(b);
		expect(a).not.toBe(c);
	});

	it('draws `count` koi and is hidden from screen readers and clicks', () => {
		reducedMotion(false);
		const { container } = render(KoiField, { seed: 3, count: 4 });
		const field = container.querySelector('.koi-field') as HTMLElement;
		expect(field.querySelectorAll('.koi')).toHaveLength(4);
		expect(field.getAttribute('aria-hidden')).toBe('true');
		expect(field.classList.contains('swim')).toBe(true);
	});

	it('still with `still` and under reduced motion', () => {
		reducedMotion(false);
		expect(render(KoiField, { seed: 3, still: true }).container.querySelector('.koi-field.swim')).toBeNull();
		reducedMotion(true);
		expect(render(KoiField, { seed: 3 }).container.querySelector('.koi-field.swim')).toBeNull();
	});

	it('takes SVG koi instead of the procedural ones', () => {
		reducedMotion(false);
		const { container } = render(KoiField, { seed: 7, count: 6, art: ['/koi/a.svg', '/koi/b.svg'] });
		const images = [...container.querySelectorAll('image')].map((i) => i.getAttribute('href'));
		expect(images).toHaveLength(6);
		expect(new Set(images).size).toBeLessThanOrEqual(2);
		expect(images.every((h) => h === '/koi/a.svg' || h === '/koi/b.svg')).toBe(true);
		expect(container.querySelector('.koi path')).toBeNull();
	});
});

describe('DoneCheck and ServerRings', () => {
	it('ripple and turn while motion is allowed', () => {
		reducedMotion(false);
		const logo = createRawSnippet(() => ({ render: () => '<img alt="qinqin" src="/logo.svg">' }));
		const { container } = render(DoneCheck, {});
		expect(container.querySelector('.done-check.play')).not.toBeNull();
		const rings = render(ServerRings, { children: logo }).container;
		expect(rings.querySelector('.server-rings.play')).not.toBeNull();
		expect(rings.querySelectorAll('.ring')).toHaveLength(3);
		expect(screen.getByRole('img', { name: 'qinqin' })).toBeTruthy();
	});

	it('are still with `still` and under reduced motion', () => {
		reducedMotion(false);
		expect(render(DoneCheck, { still: true }).container.querySelector('.play')).toBeNull();
		expect(render(ServerRings, { still: true }).container.querySelector('.play')).toBeNull();
		reducedMotion(true);
		expect(render(DoneCheck, {}).container.querySelector('.play')).toBeNull();
		expect(render(ServerRings, {}).container.querySelector('.play')).toBeNull();
	});

	it('the check is named when it has a label', () => {
		render(DoneCheck, { label: 'Done' });
		expect(screen.getByRole('img', { name: 'Done' })).toBeTruthy();
	});
});

describe('CourseStream', () => {
	it('draws the stream through the steps', () => {
		const points = [
			{ x: 91, y: 39 },
			{ x: 195, y: 115 },
			{ x: 299, y: 198 }
		];
		const { container } = render(CourseStream, { points, width: 390, height: 560 });
		const paths = container.querySelectorAll('path');
		expect(paths).toHaveLength(2);
		expect(paths[0].getAttribute('d')).toBe(streamPath(points));
		expect(container.querySelector('svg')?.getAttribute('aria-hidden')).toBe('true');
	});

	it('draws nothing without steps', () => {
		expect(render(CourseStream, { points: [], width: 10, height: 10 }).container.querySelector('path')).toBeNull();
	});
});

describe('reduced motion in CSS', () => {
	it('every moving water part stops under prefers-reduced-motion', () => {
		for (const [name, src] of [
			['RippleMark', rippleSource],
			['KoiField', koiSource],
			['DoneCheck', doneSource],
			['ServerRings', serverSource]
		] as const) {
			expect(src, name).toMatch(/animation:/);
			const block = /@media \(prefers-reduced-motion: reduce\) \{([\s\S]*?)\n\t\}/.exec(src);
			expect(block, name).not.toBeNull();
			expect(block![1], name).toMatch(/animation: none/);
		}
	});
});
