import { render, screen } from '@testing-library/svelte';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import PitchLines from './PitchLines.svelte';

const line = (sts: (number | null)[]) => sts.map((st, i) => ({ time: i * 0.01, st }));

describe('PitchLines', () => {
	it('is one named image with both lines', () => {
		render(PitchLines, {
			model: line([0, 1, 2, 3]),
			learner: line([0, 0.5, 1, 2]),
			label: "Your pitch and the model's"
		});
		const img = screen.getByRole('img', { name: "Your pitch and the model's" });
		expect(img.querySelector('[data-line="model"]')).not.toBeNull();
		expect(img.querySelector('[data-line="learner"]')).not.toBeNull();
	});

	it('breaks the line where the voice stops', () => {
		const { container } = render(PitchLines, { learner: line([0, 1, null, null, 2, 3]), label: 'Your pitch' });
		const d = container.querySelector('[data-line="learner"]')!.getAttribute('d')!;
		expect(d.match(/M/g)!.length).toBe(2);
		expect(container.querySelector('[data-line="model"]')).toBeNull();
	});

	it('draws a higher pitch higher up', () => {
		const { container } = render(PitchLines, { learner: line([-3, 3]), label: 'Your pitch' });
		const d = container.querySelector('[data-line="learner"]')!.getAttribute('d')!;
		const ys = [...d.matchAll(/[ML][\d.]+ ([\d.]+)/g)].map((m) => Number(m[1]));
		expect(ys[1]).toBeLessThan(ys[0]);
	});

	it('marks syllable boundaries', () => {
		const { container } = render(PitchLines, { learner: line([0, 1, 2]), label: 'Your pitch', marks: [0.01] });
		expect(container.querySelectorAll('.mark').length).toBe(1);
	});

	it('does not move and uses tokens only (reduced motion, themes)', () => {
		const source = readFileSync(join(__dirname, 'PitchLines.svelte'), 'utf8');
		expect(source).not.toMatch(/animation|transition|<animate/);
		const style = source.slice(source.indexOf('<style>'));
		expect(style).not.toMatch(/#[0-9a-f]{3,8}\b|rgb\(|hsl\(/i);
	});
});
