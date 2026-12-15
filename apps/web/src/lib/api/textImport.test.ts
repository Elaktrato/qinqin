import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));

import { importText, previewImport } from './library';

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });
}

function lastForm(): { url: string; form: FormData; init: RequestInit } {
	const [url, init] = vi.mocked(fetch).mock.calls[0] as [string, RequestInit];
	return { url, form: init.body as FormData, init };
}

beforeEach(() => {
	vi.stubGlobal('fetch', vi.fn());
});
afterEach(() => {
	vi.unstubAllGlobals();
});

describe('text import (#69)', () => {
	it('a paste goes as a file part with kind paste, preview=1 for the preview', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ title: '今日', chapters: [] }));
		await previewImport({ kind: 'paste', workspaceId: 4, text: '今日は晴れ。' });
		const { url, form, init } = lastForm();
		expect(url).toBe('/api/library/import');
		expect(init.method).toBe('POST');
		expect(form.get('kind')).toBe('paste');
		expect(form.get('workspace')).toBe('4');
		expect(form.get('preview')).toBe('1');
		const part = form.get('file') as File;
		expect(part.name).toBe('paste.txt');
		expect(await part.text()).toBe('今日は晴れ。');
		expect(form.has('title')).toBe(false);
		expect(new Headers(init.headers).get('content-type')).toBeNull();
	});

	it('a file keeps its name; the commit sends the confirmed title and no preview', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ id: 9 }, 201));
		const file = new File(['1\n00:00:01,000 --> 00:00:02,000\n你好\n'], '第一集.srt');
		const book = await importText({ kind: 'file', workspaceId: 2, file, title: '第一集' });
		expect(book).toEqual({ id: 9 });
		const { form } = lastForm();
		expect(form.get('kind')).toBe('file');
		expect((form.get('file') as File).name).toBe('第一集.srt');
		expect(form.get('title')).toBe('第一集');
		expect(form.has('preview')).toBe(false);
	});

	it('a video text sends the name and length of the video with its subtitles, never the video (#470)', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ id: 3 }, 201));
		const file = new File(['WEBVTT\n'], 'ep1.vtt');
		await importText({ kind: 'file', workspaceId: 2, file, video: { name: 'ep1.webm', durationMs: 8000 } });
		const { form } = lastForm();
		expect(form.get('videoName')).toBe('ep1.webm');
		expect(form.get('videoMs')).toBe('8000');
		expect(form.getAll('file')).toHaveLength(1);
		expect((form.get('file') as File).name).toBe('ep1.vtt');
	});

	it('a web address sends url and no file', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ id: 1 }, 201));
		await importText({ kind: 'url', workspaceId: 2, url: 'https://example.com/a' });
		const { form } = lastForm();
		expect(form.get('kind')).toBe('url');
		expect(form.get('url')).toBe('https://example.com/a');
		expect(form.has('file')).toBe(false);
	});

	it('a PDF (#469) sends the pages read on the device as JSON named after it, never the PDF', async () => {
		vi.mocked(fetch).mockResolvedValue(jsonResponse({ id: 3 }, 201));
		const file = new File(['%PDF-1.7 the bytes'], '课本.pdf', { type: 'application/pdf' });
		const pages = { title: '', author: '', vertical: false, pages: [{ page: 1, label: '1', text: '你好。' }] };
		await importText({ kind: 'pdf', workspaceId: 2, file, pages });
		const { form } = lastForm();
		expect(form.get('kind')).toBe('pdf');
		const part = form.get('file') as File;
		expect(part.name).toBe('课本.pdf');
		expect(part.type).toBe('application/json');
		expect(JSON.parse(await part.text())).toEqual(pages);
	});
});
