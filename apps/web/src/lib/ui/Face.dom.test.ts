import { cleanup, fireEvent, render } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import Face from './Face.svelte';
import DateMark from './DateMark.svelte';

const initial = (name: string) => {
	const { container } = render(Face, { name });
	return container.querySelector('.avatar')?.textContent;
};

afterEach(() => {
	cleanup();
	vi.unstubAllGlobals();
});

describe('Face', () => {
	it('is the first letter, upper-cased; ? for an empty name', () => {
		expect(initial('mei')).toBe('M');
		expect(initial('  li')).toBe('L');
		expect(initial('')).toBe('?');
		expect(initial('学习')).toBe('学');
	});

	it('takes a whole grapheme: combining marks, flags, ZWJ emoji', () => {
		expect(initial('émile')).toBe('É');
		expect(initial('\u{1F1EF}\u{1F1F5}tokyo')).toBe('\u{1F1EF}\u{1F1F5}');
		expect(initial('\u{1F469}‍\u{1F4BB}dev')).toBe('\u{1F469}‍\u{1F4BB}');
		expect(initial('\u{1F44B}\u{1F3FD}hi')).toBe('\u{1F44B}\u{1F3FD}');
	});

	it('keeps a letter whose upper case is longer (ß stays ß, not SS)', () => {
		expect(initial('ßtraße')).toBe('ß');
		expect(initial('ǉubica')).toBe('Ǉ');
	});

	it('falls back to code points without Intl.Segmenter', () => {
		vi.stubGlobal('Intl', { ...Intl, Segmenter: undefined });
		expect(initial('mei')).toBe('M');
		expect(initial('ßa')).toBe('ß');
	});
});

describe('Face as a book mark (#362)', () => {
	it("shape 'book': the title's first character on the tint in a rounded book shape, with the title's language", () => {
		const { container } = render(Face, { name: '故乡', shape: 'book', lang: 'zh-Hans' });
		const mark = container.querySelector('.face')!;
		expect(mark.textContent).toBe('故');
		expect(mark.classList.contains('book')).toBe(true);
		expect(mark.getAttribute('lang')).toBe('zh-Hans');
		expect(mark.getAttribute('aria-hidden')).toBe('true');
	});
});

describe('Face with a picture', () => {
	it('shows the picture it is given, decorative, and the letter when it fails to show', async () => {
		const { container } = render(Face, { name: 'mei', picture: 'blob:pic-1' });
		const img = container.querySelector('img');
		expect(img?.getAttribute('src')).toBe('blob:pic-1');
		expect(img?.getAttribute('alt')).toBe('');
		expect(container.querySelector('.avatar')?.getAttribute('aria-hidden')).toBe('true');
		await fireEvent.error(img!);
		expect(container.querySelector('img')).toBeNull();
		expect(container.querySelector('.avatar')?.textContent).toBe('M');
	});

	it('names the person when it stands alone (alt)', () => {
		const { container } = render(Face, { name: 'mei', size: 'xxl', alt: 'Your profile picture' });
		const box = container.querySelector('.avatar');
		expect(box?.getAttribute('role')).toBe('img');
		expect(box?.getAttribute('aria-label')).toBe('Your profile picture');
		expect(box?.hasAttribute('aria-hidden')).toBe(false);
	});
});

describe('DateMark (#362)', () => {
	it('a learner day as the day over the short month, the full date as its title; never shifted by the zone', () => {
		const { container } = render(DateMark, { day: '2026-11-26' });
		const mark = container.querySelector('.date-mark')!;
		expect(mark.querySelector('.day')?.textContent).toBe('26');
		expect(mark.querySelector('.month')?.textContent).toBe('Nov');
		expect(mark.getAttribute('title')).toBe('26 November 2026');
	});

	it('anything but a day shows as given', () => {
		const { container } = render(DateMark, { day: 'soon' });
		expect(container.querySelector('.date-mark')?.textContent?.trim()).toBe('soon');
	});
});
