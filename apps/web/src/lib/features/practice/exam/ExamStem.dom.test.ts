// A stem's gap in the DOM: a Japanese or Chinese paper prints its brackets, a German one draws a blank line with a
// hidden "blank" for screen readers, also inside an underlined part.
import { cleanup, render } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import ExamStem from './ExamStem.svelte';

const GAP = '（\u3000\u3000）';

describe('ExamStem gaps', () => {
	afterEach(cleanup);

	it('prints the brackets on a Japanese paper', () => {
		const { container } = render(ExamStem, { text: `新しい${GAP}が残っている。`, lang: 'ja' });
		expect(container.textContent).toContain(GAP);
		expect(container.querySelector('.blank')).toBeNull();
	});

	it('draws a blank line on a German paper', () => {
		const { container } = render(ExamStem, { text: `Ich habe ${GAP} Hunger.`, lang: 'de' });
		expect(container.textContent).not.toContain('（');
		expect(container.querySelector('.blank .visually-hidden')).not.toBeNull();
	});

	it('draws a blank line inside an underlined part of a German stem', () => {
		const { container } = render(ExamStem, { text: `Er __geht ${GAP} nach__ Hause.`, lang: 'de' });
		expect(container.querySelector('u .blank')).not.toBeNull();
		expect(container.textContent).not.toContain('（');
	});

	it('keeps the brackets inside an underlined part of a Japanese stem', () => {
		const { container } = render(ExamStem, { text: `__新しい${GAP}__が残る。`, lang: 'ja' });
		expect(container.querySelector('u')?.textContent).toContain(GAP);
		expect(container.querySelector('.blank')).toBeNull();
	});
});
