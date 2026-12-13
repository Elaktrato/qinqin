// The subtitle bar's line (#470): the words are buttons that report their code-point start, the text keeps the
// line exactly (no stray spaces), readings sit in <rt> inside their <ruby> piece, and the DOM follows the Reader's
// run model (dom.ts), so the lookup maps a word back to its offsets. A reading of a hidden romanisation is not drawn.
import { render } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import { rangeForSpan } from '../dom';
import type { LinePart } from './lineParts';
import SubtitleLine from './SubtitleLine.svelte';

const PARTS: LinePart[] = [
	{
		start: 0,
		word: true,
		text: '食べ物',
		segments: [{ text: '食', rt: 'た' }, { text: 'べ' }, { text: '物', rt: 'もの' }]
	},
	{ start: 3, word: true, text: 'です', segments: [{ text: 'です' }] },
	{ start: 5, word: false, text: '。', segments: [{ text: '。' }] }
];

function show(parts: LinePart[], onword = vi.fn(), lang = 'ja') {
	const view = render(SubtitleLine, {
		props: { lang, paragraph: 4, parts, onword },
		context: testContext().context
	});
	return { view, onword, line: view.container.querySelector('p[data-p="4"]') as HTMLElement };
}

/** The line's text without its readings. */
function plain(el: HTMLElement): string {
	const copy = el.cloneNode(true) as HTMLElement;
	for (const rt of copy.querySelectorAll('rt')) rt.remove();
	return copy.textContent ?? '';
}

describe('SubtitleLine', () => {
	it('draws the words as buttons over the exact line, with their readings', () => {
		const { line, onword } = show(PARTS);
		expect(plain(line)).toBe('食べ物です。');
		expect([...line.querySelectorAll('rt')].map((rt) => rt.textContent)).toEqual(['た', 'もの']);
		const buttons = [...line.querySelectorAll('button')];
		expect(buttons).toHaveLength(2);
		buttons[1].click();
		expect(onword).toHaveBeenCalledExactlyOnceWith(3);
	});

	it('maps a word back to its place, as the lookup does', () => {
		const { view } = show(PARTS);
		const runs = PARTS.map((p) => ({ text: p.text }));
		const range = rangeForSpan(view.container, 4, runs, 3, 5);
		expect(range?.toString()).toBe('です');
	});

	it('marks a line that has ended', () => {
		render(SubtitleLine, {
			props: { lang: 'zh', paragraph: 0, parts: [], muted: true, onword: () => {} },
			context: testContext().context
		});
		expect(document.querySelector('p.line.muted')).not.toBeNull();
	});
});
