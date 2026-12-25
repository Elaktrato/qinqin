// copyTextOf: what Copy puts on the clipboard from a selection of the reader's text.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { copyText, copyTextOf } from './copySelection';

afterEach(() => {
	document.body.innerHTML = '';
	vi.unstubAllGlobals();
});

function rangeOver(start: Node, startOffset: number, end: Node, endOffset: number): Range {
	const range = document.createRange();
	range.setStart(start, startOffset);
	range.setEnd(end, endOffset);
	return range;
}

describe('copyTextOf', () => {
	it('leaves out furigana (ruby text) inside the selection', () => {
		document.body.innerHTML =
			'<p data-p="0"><span data-r="0">学校<rt>がっこう</rt></span><span data-r="1">に行く</span></p>';
		const p = document.querySelector('p')!;
		expect(copyTextOf(rangeOver(p, 0, p, 2))).toBe('学校に行く');
	});

	it('puts a blank line between paragraphs', () => {
		document.body.innerHTML = '<p data-p="0">One two.</p><p data-p="1">Three.</p>';
		const [first, second] = document.querySelectorAll('p');
		expect(copyTextOf(rangeOver(first.firstChild!, 4, second.firstChild!, 6))).toBe('two.\n\nThree.');
	});

	it('copies part of one paragraph as it is', () => {
		document.body.innerHTML = '<p data-p="0">Guten Morgen</p>';
		const text = document.querySelector('p')!.firstChild!;
		expect(copyTextOf(rangeOver(text, 6, text, 12))).toBe('Morgen');
	});
});

describe('copyText', () => {
	it('puts the text on the clipboard', async () => {
		const writeText = vi.fn(async (_: string) => {});
		vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText } });
		expect(await copyText('水を飲みます。')).toBe(true);
		expect(writeText).toHaveBeenCalledExactlyOnceWith('水を飲みます。');
	});

	it('falls back to the copy command where the clipboard refuses, keeping the page selection', async () => {
		vi.stubGlobal('navigator', { ...navigator, clipboard: { writeText: () => Promise.reject(new Error('no')) } });
		document.body.innerHTML = '<p>Guten Morgen</p>';
		const text = document.querySelector('p')!.firstChild!;
		window.getSelection()!.removeAllRanges();
		window.getSelection()!.addRange(rangeOver(text, 0, text, 5));
		const exec = vi.fn((_: string) => true);
		Object.defineProperty(document, 'execCommand', { value: exec, configurable: true });
		expect(await copyText('Guten')).toBe(true);
		expect(exec).toHaveBeenCalledExactlyOnceWith('copy');
		expect(window.getSelection()!.toString()).toBe('Guten');
		expect(document.querySelector('textarea')).toBeNull();
	});

	it('copies nothing for no text', async () => {
		expect(await copyText('')).toBe(false);
	});
});
