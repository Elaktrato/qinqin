import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import type { RecognizeAnswer } from '#lib/recognize/recognize.ts';
import { PdfImportFlow, type PdfFlowDeps } from './pdfImportFlow.svelte';
import { PdfReadError, type OpenPdf, type ReadPage } from './pdfjs';

const page = (n: number, paragraphs: string[], scanned = false): ReadPage => ({
	page: n,
	label: String(n),
	paragraphs,
	scanned
});
const answer = (text: string): RecognizeAnswer => ({
	text,
	engine: 'offline',
	model: '',
	unreadable: !text,
	truncated: false
});

function deps(pages: ReadPage[], over: Partial<PdfFlowDeps> = {}) {
	const close = vi.fn(async () => {});
	const pdf = { doc: { numPages: pages.length }, close } as unknown as OpenPdf;
	const d: PdfFlowDeps = {
		open: vi.fn(async () => pdf),
		read: vi.fn(async (_pdf, { progress }) => {
			pages.forEach((_, i) => progress(i + 1, pages.length));
			return { meta: { title: '课本', author: '', vertical: false }, pages };
		}),
		render: vi.fn(async (_pdf, n: number) => new Blob([`page ${n}`], { type: 'image/jpeg' })),
		recognize: vi.fn(async () => answer('你好！\n我喝茶。')),
		...over
	};
	return { d, close };
}

const file = new Blob(['%PDF']);

describe('adding a PDF (#469)', () => {
	it('a PDF with a text layer is ready at once, its pages as the payload', async () => {
		const { d } = deps([page(1, ['你好。']), page(2, []), page(3, ['我喝茶。', '水。'])]);
		const flow = new PdfImportFlow(d);
		await flow.start(file);
		expect(flow.step).toBe('ready');
		expect([flow.done, flow.total]).toEqual([3, 3]);
		expect(flow.payload()).toEqual({
			title: '课本',
			author: '',
			vertical: false,
			pages: [
				{ page: 1, label: '1', text: '你好。' },
				{ page: 3, label: '3', text: '我喝茶。\n水。' }
			]
		});
		expect(d.recognize).not.toHaveBeenCalled();
	});

	it('scanned pages wait to be read; each is read on its own, beside its picture, and its text can be edited', async () => {
		const { d } = deps([page(1, ['目录。']), page(2, [], true), page(3, [], true)]);
		const flow = new PdfImportFlow(d);
		await flow.start(file);
		expect(flow.step).toBe('scanned');
		expect(flow.unread.map((p) => p.page)).toEqual([2, 3]);
		expect(flow.payload().pages.map((p) => p.page)).toEqual([1]);

		await flow.recognise({ engine: 'offline' });
		expect(d.recognize).toHaveBeenCalledTimes(2);
		expect(vi.mocked(d.recognize).mock.calls[0][1]).toEqual({ engine: 'offline' });
		expect(flow.unread).toEqual([]);
		expect(flow.scans.map((s) => [s.page, s.text])).toEqual([
			[2, '你好！\n我喝茶。'],
			[3, '你好！\n我喝茶。']
		]);
		expect(await flow.scans[0].image.text()).toBe('page 2');
		flow.scans[1].text = '我喝茶。\n\n 你好。 ';
		expect(flow.payload().pages).toEqual([
			{ page: 1, label: '1', text: '目录。' },
			{ page: 2, label: '2', text: '你好！\n我喝茶。' },
			{ page: 3, label: '3', text: '我喝茶。\n你好。' }
		]);
	});

	it('a failed read (the hourly limit) stops there; reading again continues from that page', async () => {
		let calls = 0;
		const { d } = deps([page(1, [], true), page(2, [], true), page(3, [], true)], {
			recognize: vi.fn(async () => {
				calls++;
				if (calls === 2)
					throw new ApiError(429, JSON.stringify({ error: 'rate_limited', message: 'Too many' }));
				return answer(`第${calls}页`);
			})
		});
		const flow = new PdfImportFlow(d);
		await flow.start(file);
		await flow.recognise({ engine: 'offline' });
		expect(flow.scans.map((s) => s.page)).toEqual([1]);
		expect((flow.readError as ApiError).code).toBe('rate_limited');
		expect(flow.sendable).toBe(true);
		await flow.recognise({ engine: 'offline' });
		expect(flow.readError).toBeNull();
		expect(flow.scans.map((s) => s.page)).toEqual([1, 2, 3]);
	});

	it('a page drawn over the photo limit is drawn again smaller', async () => {
		const render = vi.fn(async (_pdf: OpenPdf, _n: number, edge: number) =>
			edge >= 3000 ? new Blob([new Uint8Array(11 * 1024 * 1024)]) : new Blob(['small'])
		);
		const { d } = deps([page(1, [], true)], { render });
		const flow = new PdfImportFlow(d);
		await flow.start(file);
		await flow.recognise({ engine: 'ai' });
		expect(render.mock.calls.map((c) => c[2])).toEqual([3000, 1800]);
		expect(await flow.scans[0].image.text()).toBe('small');
	});

	it('stop keeps the pages read; a PDF that cannot be read says why and is closed', async () => {
		const { d } = deps([page(1, [], true), page(2, [], true)]);
		const flow = new PdfImportFlow(d);
		await flow.start(file);
		vi.mocked(d.recognize).mockImplementationOnce(async () => {
			flow.stop();
			return answer('一');
		});
		await flow.recognise({ engine: 'offline' });
		expect(flow.scans).toEqual([]);
		expect(flow.recognising).toBe(false);

		const bad = deps([], { open: vi.fn(async () => Promise.reject(new PdfReadError('password'))) });
		const failed = new PdfImportFlow(bad.d);
		await failed.start(file);
		expect([failed.step, failed.problem]).toEqual(['failed', 'password']);
	});
});
