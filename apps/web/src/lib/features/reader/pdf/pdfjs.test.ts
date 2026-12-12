import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { PdfReadError, openPdf, readPages, type PdfDeps, type PdfLib } from './pdfjs';
import { MAX_PDF_BYTES } from './pdfText';

// The fixture PDFs of the e2e tests (e2e/fixtures/pdf, made by its render.py), read with pdf.js's build for Node:
// the same parser as the browser's, with the CMaps from the package.
const pkg = (path: string): string =>
	fileURLToPath(new URL(`../../../../../node_modules/pdfjs-dist/${path}`, import.meta.url));
const node: PdfDeps = {
	lib: () => import('pdfjs-dist/legacy/build/pdf.mjs') as unknown as Promise<PdfLib>,
	worker: () => undefined,
	cMapUrl: pkg('cmaps/'),
	wasmUrl: pkg('wasm/')
};
const fixture = (name: string): Uint8Array =>
	new Uint8Array(readFileSync(fileURLToPath(new URL(`../../../../../e2e/fixtures/pdf/${name}`, import.meta.url))));

async function read(name: string) {
	const pdf = await openPdf(fixture(name), node);
	try {
		const seen: number[] = [];
		const got = await readPages(pdf, { progress: (done) => seen.push(done) });
		return { ...got, seen };
	} finally {
		await pdf.close();
	}
}

describe('reading a PDF on the device (#469)', () => {
	it('reads a Chinese text PDF page by page, its lines joined into paragraphs', async () => {
		const { meta, pages, seen } = await read('zh-text.pdf');
		expect(meta).toEqual({ title: '中文课本', author: 'qinqin contributors', vertical: false });
		expect(seen).toEqual([1, 2]);
		expect(pages).toEqual([
			// The heading is short; the next line is the page's longest, so the one after it joins it.
			{ page: 1, label: '', scanned: false, paragraphs: ['第一课你好', '你好！我在中国学习。我喝茶。'] },
			{
				page: 2,
				label: '',
				scanned: false,
				paragraphs: ['我每天学习中文，早上喝茶，晚上看书。我在中国学习了三年。', '你好，我们一起学习吧。']
			}
		]);
	});

	it('reads vertical Japanese set with a predefined CMap, its vertical forms folded, a lower column a new paragraph', async () => {
		const { meta, pages } = await read('ja-vertical.pdf');
		expect(meta.vertical).toBe(true);
		expect(meta.title).toBe('日本語の本');
		expect(pages.map((p) => p.paragraphs)).toEqual([
			['私は学校に行きます。', '水を飲みます。'],
			['学生は本を読みます。']
		]);
	});

	it('marks the pages of a scanned PDF, which have no text', async () => {
		const { meta, pages } = await read('zh-scanned.pdf');
		expect(meta.title).toBe('');
		expect(pages.map((p) => [p.page, p.scanned, p.paragraphs])).toEqual([
			[1, true, []],
			[2, true, []]
		]);
	});

	it('refuses a file over the limit before parsing it, and a file that is no PDF', async () => {
		await expect(openPdf(new Uint8Array(MAX_PDF_BYTES + 1), node)).rejects.toEqual(new PdfReadError('tooLarge'));
		const err = await openPdf(new TextEncoder().encode('not a pdf at all'), node).catch((e: unknown) => e);
		expect((err as PdfReadError).problem).toBe('unreadable');
	});

	it('stops a parse that takes longer than the limit', async () => {
		const pdf = await openPdf(fixture('zh-text.pdf'), node);
		let t = 0;
		const err = await readPages(pdf, { now: () => (t += 70_000) }).catch((e: unknown) => e);
		await pdf.close();
		expect((err as PdfReadError).problem).toBe('timeout');
	});
});
