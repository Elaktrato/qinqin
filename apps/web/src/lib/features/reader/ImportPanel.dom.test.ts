import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/library.ts', () => ({
	previewImport: vi.fn(),
	importText: vi.fn()
}));

import { importText, previewImport, type ImportPreview } from '#lib/api/library.ts';
import { ApiError } from '#lib/api/client.ts';
import type { Book } from '#lib/api/types.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import { testContext } from '#lib/testing/context.ts';
import ImportPanel from './ImportPanel.svelte';

const preview = (over: Partial<ImportPreview> = {}): ImportPreview => ({
	title: '前言',
	author: '',
	language: 'zh',
	detectedLanguage: 'zh',
	format: 'text',
	encoding: 'UTF-8',
	source: 'paste',
	sourceUrl: '',
	chapterCount: 8,
	characters: 1234,
	chapters: [
		{ title: '', paragraphs: 1 },
		{ title: '第一章 出发', paragraphs: 3 },
		{ title: '第二章', paragraphs: 2 },
		{ title: '第三章', paragraphs: 2 },
		{ title: '第四章', paragraphs: 2 },
		{ title: '第五章', paragraphs: 2 },
		{ title: '第六章', paragraphs: 2 },
		{ title: '第七章', paragraphs: 2 }
	],
	...over
});

const book = { id: 42, title: '我的文章', workspaceId: 3 } as Book;

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

function setup() {
	const onimported = vi.fn();
	render(ImportPanel, { props: { workspaceId: 3, language: 'zh', onimported }, context: testContext().context });
	return { onimported };
}

describe('ImportPanel (#69)', () => {
	it('pastes, previews, lets the title be changed, imports and links the new book', async () => {
		vi.mocked(previewImport).mockResolvedValue(preview());
		vi.mocked(importText).mockResolvedValue(book);
		const { onimported } = setup();
		expect(screen.getByRole('tab', { name: 'Paste' }).getAttribute('aria-selected')).toBe('true');
		expect(primaryActions(document.body)).toHaveLength(1);

		await fireEvent.input(screen.getByLabelText('Text'), { target: { value: '前言\n第一章 出发\n他走了。' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(previewImport).toHaveBeenCalledWith({
			kind: 'paste',
			workspaceId: 3,
			text: '前言\n第一章 出发\n他走了。',
			file: undefined,
			url: ''
		});

		const heading = await screen.findByRole('heading', { name: 'Check and import' });
		expect(document.activeElement).toBe(heading);
		const title = screen.getByLabelText('Title') as HTMLInputElement;
		expect(title.value).toBe('前言');
		expect(screen.getByText('Chinese')).toBeTruthy();
		expect(screen.getByText('Plain text')).toBeTruthy();
		expect(screen.getByText('1,234 characters')).toBeTruthy();
		// The first five chapters, an untitled one as "Chapter n", then how many more.
		expect(screen.getByText('Chapter 1')).toBeTruthy();
		expect(screen.getByText('第一章 出发')).toBeTruthy();
		expect(screen.queryByText('第五章')).toBeNull();
		expect(screen.getByText('and 3 more chapters')).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(1);

		await fireEvent.input(title, { target: { value: '我的文章' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Import' }));
		expect(importText).toHaveBeenCalledWith(
			expect.objectContaining({ kind: 'paste', workspaceId: 3, title: '我的文章' })
		);
		const link = await screen.findByRole('link', { name: 'Start reading' });
		expect(link.getAttribute('href')).toBe('/reader/book/42/0');
		expect(screen.getByRole('status').textContent).toContain('Added "我的文章".');
		expect(onimported).toHaveBeenCalledWith(book);
		// Back at the start, the box empty.
		expect((screen.getByLabelText('Text') as HTMLTextAreaElement).value).toBe('');
	});

	it('stops Next on an empty paste without asking the server', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(screen.getByRole('alert').textContent).toBe('Paste a text first.');
		expect(previewImport).not.toHaveBeenCalled();
	});

	it('a web address: refused addresses never leave the page, the server refusal shows its sentence', async () => {
		vi.mocked(previewImport).mockRejectedValue(
			new ApiError(422, JSON.stringify({ error: 'url_blocked', message: 'x' }))
		);
		setup();
		await fireEvent.click(screen.getByRole('tab', { name: 'Web address' }));
		const field = screen.getByLabelText('Address of the article (URL)');
		await fireEvent.input(field, { target: { value: 'file:///etc/passwd' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(screen.getByRole('alert').textContent).toMatch(/starts with http/);
		expect(previewImport).not.toHaveBeenCalled();
		await fireEvent.input(field, { target: { value: 'http://10.0.0.1/' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect((await screen.findByRole('alert')).textContent).toMatch(/cannot be fetched/);
	});

	it('a file: chosen through the button, its name shown, too large refused before sending', async () => {
		vi.mocked(previewImport).mockResolvedValue(
			preview({
				format: 'srt',
				encoding: 'GB18030',
				source: 'subtitles',
				chapterCount: 1,
				chapters: [{ title: '0:00:00', paragraphs: 12 }]
			})
		);
		setup();
		await fireEvent.click(screen.getByRole('tab', { name: 'File' }));
		const input = screen.getByLabelText('Text, epub, PDF or subtitle file (max 20 MB)') as HTMLInputElement;
		expect(input.accept).toBe('.txt,.text,.md,.epub,.srt,.vtt,.ass,.ssa,.pdf,application/pdf');
		const big = new File(['x'], 'big.txt');
		Object.defineProperty(big, 'size', { value: 21 * 1024 * 1024 });
		await fireEvent.change(input, { target: { files: [big] } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(screen.getByRole('alert').textContent).toMatch(/too large/);
		const srt = new File(['1\n00:00:01,000 --> 00:00:02,000\n你好\n'], '第一集.srt');
		await fireEvent.change(input, { target: { files: [srt] } });
		expect(screen.getByText('Chosen: 第一集.srt')).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect(await screen.findByText('Subtitles (SRT) (GB18030)')).toBeTruthy();
		expect(screen.getByText('0:00:00')).toBeTruthy();
	});

	it('a text in another language: says why and offers no import; Back returns to the form', async () => {
		vi.mocked(previewImport).mockResolvedValue(preview({ language: 'ja', detectedLanguage: 'ja' }));
		setup();
		await fireEvent.input(screen.getByLabelText('Text'), { target: { value: '私は学生です。' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		expect((await screen.findByRole('alert')).textContent).toMatch(
			/This text is in Japanese, but this workspace is for Chinese/
		);
		expect((screen.getByRole('button', { name: 'Import' }) as HTMLButtonElement).disabled).toBe(true);
		await fireEvent.click(screen.getByRole('button', { name: 'Back' }));
		expect((screen.getByLabelText('Text') as HTMLTextAreaElement).value).toBe('私は学生です。');
	});

	it('a PDF (#469) is read on the device, not sent: one it cannot read says why, and the form comes back', async () => {
		setup();
		await fireEvent.click(screen.getByRole('tab', { name: 'File' }));
		const input = screen.getByLabelText('Text, epub, PDF or subtitle file (max 20 MB)') as HTMLInputElement;
		await fireEvent.change(input, { target: { files: [new File(['not a pdf'], '课本.pdf')] } });
		await fireEvent.click(screen.getByRole('button', { name: 'Next' }));
		// The PDF steps load as their own chunk.
		expect(
			await screen.findByText('The PDF is read on this device and stays here; only its text goes to your server.')
		).toBeTruthy();
		expect(await screen.findByText('This file could not be read as a PDF.')).toBeTruthy();
		expect(previewImport).not.toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Choose another file' }));
		expect(screen.getByText('Chosen: 课本.pdf')).toBeTruthy();
		expect(screen.getByRole('tab', { name: 'File' }).getAttribute('aria-selected')).toBe('true');
	});
});
