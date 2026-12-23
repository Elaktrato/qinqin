// Reading a PDF on the device (#469): pdf.js, loaded only on the PDF path from its own folder of the build
// (scripts/pdfjs.mjs), parses the untrusted file in its worker; this side reads each page's text (pdfText.ts) and
// draws a page as a picture (to read a scanned page, or to show it beside its text). The PDF never leaves the device.
//
// Safe settings: no WebAssembly (the CSP allows none; JBIG2 and JPEG 2000 use the JavaScript decoders), no font
// loaded into the page (glyphs are drawn as paths, no standard font fetched), no XFA forms, no form or annotation
// drawn, no PDF script ever run (pdf.js's scripting is part of its viewer, which is not shipped; pdf.js 6 has no eval
// to turn off), pictures capped at MAX_IMAGE_PIXELS, and the whole parse stopped after PARSE_SECONDS.

import type { PDFDocumentProxy, PDFWorker } from 'pdfjs-dist';
import type * as PdfJs from 'pdfjs-dist';
import {
	MAX_PDF_BYTES,
	MAX_PDF_PAGES,
	PARSE_SECONDS,
	isScannedText,
	pageLines,
	reflow,
	type PdfMeta,
	type TextRun
} from './pdfText';

declare const __PDFJS_DIR__: string;

export type PdfLib = typeof PdfJs;
export type PdfDoc = PDFDocumentProxy;

/** The largest picture inside a PDF pdf.js decodes, in pixels (a photo lookup's 25 megapixels). */
export const MAX_IMAGE_PIXELS = 25_000_000;

/** Why a PDF could not be read. */
export type PdfProblem = 'tooLarge' | 'tooManyPages' | 'password' | 'unreadable' | 'timeout';

/** A PDF could not be read; `problem` says why. */
export class PdfReadError extends Error {
	constructor(readonly problem: PdfProblem) {
		super(`pdf: ${problem}`);
	}
}

/** Where pdf.js comes from: the browser's (its folder of the build, its worker) or a test's (the legacy build). */
export interface PdfDeps {
	lib(): Promise<PdfLib>;
	/** The worker pdf.js parses in, and how to stop it; undefined: pdf.js's own (tests in Node). */
	worker(lib: PdfLib): { port: PDFWorker; stop(): void } | undefined;
	/** Absolute URLs of the CMap files and the JavaScript decoders, each ending in "/". */
	cMapUrl: string;
	wasmUrl: string;
}

const dir = (): string => new URL(__PDFJS_DIR__, globalThis.location?.href ?? 'http://localhost/').href;

/** The browser's pdf.js: the library from the build's pdf.js folder, the worker a module worker beside it. */
export const browserPdf: PdfDeps = {
	lib: () => import(/* @vite-ignore */ `${dir()}pdf.min.js`) as Promise<PdfLib>,
	worker(lib) {
		// A script URL the Trusted Types default policy allows (/_app/immutable/…/*.js).
		const worker = new Worker(`${__PDFJS_DIR__}pdf.worker.min.js`, { type: 'module' });
		return { port: new lib.PDFWorker({ port: worker as unknown as null }), stop: () => worker.terminate() };
	},
	get cMapUrl() {
		return `${dir()}cmaps/`;
	},
	get wasmUrl() {
		return `${dir()}wasm/`;
	}
};

/** An open PDF: pdf.js, the document, and how to close both. */
export interface OpenPdf {
	lib: PdfLib;
	doc: PdfDoc;
	close(): Promise<void>;
}

/** The problem of a pdf.js error. */
function problemOf(err: unknown): PdfProblem {
	if (err instanceof PdfReadError) return err.problem;
	const name = (err as { name?: string } | null)?.name;
	return name === 'PasswordException' ? 'password' : 'unreadable';
}

/** openPdf: parses `data` in pdf.js's worker; rejects with a PdfReadError (too large, a password, unreadable). */
export async function openPdf(data: Uint8Array, deps: PdfDeps = browserPdf): Promise<OpenPdf> {
	if (data.byteLength > MAX_PDF_BYTES) throw new PdfReadError('tooLarge');
	const lib = await deps.lib();
	const worker = deps.worker(lib);
	const task = lib.getDocument({
		data,
		worker: worker?.port,
		cMapUrl: deps.cMapUrl,
		cMapPacked: true,
		wasmUrl: deps.wasmUrl,
		useWasm: false,
		useWorkerFetch: worker !== undefined,
		useSystemFonts: false,
		disableFontFace: true,
		enableXfa: false,
		disableWorkerRendering: true,
		maxImageSize: MAX_IMAGE_PIXELS,
		stopAtErrors: false,
		verbosity: 0
	});
	const close = async (): Promise<void> => {
		await task.destroy().catch(() => undefined);
		worker?.stop();
	};
	try {
		const doc = await task.promise;
		if (doc.numPages > MAX_PDF_PAGES) throw new PdfReadError('tooManyPages');
		return { lib, doc, close };
	} catch (err) {
		await close();
		throw new PdfReadError(problemOf(err));
	}
}

/** One page as read: its number, its label, its paragraphs, and whether it is a picture of text. */
export interface ReadPage {
	page: number;
	label: string;
	paragraphs: string[];
	scanned: boolean;
}

/** A document's own title, unless it is a placeholder or a file name. */
function ownTitle(raw: unknown): string {
	const t = typeof raw === 'string' ? raw.trim() : '';
	return /^untitled$/i.test(t) || /\.(docx?|pdf|indd|txt|odt|pages)$/i.test(t) ? '' : t;
}

/**
 * readPages: every page's text, page by page (`progress` after each), with the PDF's title and author and whether
 * most of its text is vertical. Rejects with a PdfReadError: 'timeout' after PARSE_SECONDS (the caller closes the
 * PDF, which stops the worker), 'unreadable' when pdf.js fails; an aborted signal rejects with its reason.
 */
export async function readPages(
	pdf: OpenPdf,
	opts: { progress?: (done: number, total: number) => void; signal?: AbortSignal; now?: () => number } = {}
): Promise<{ meta: PdfMeta; pages: ReadPage[] }> {
	const now = opts.now ?? (() => Date.now());
	const deadline = now() + PARSE_SECONDS * 1000;
	const { doc } = pdf;
	const check = (): void => {
		opts.signal?.throwIfAborted();
		if (now() > deadline) throw new PdfReadError('timeout');
	};
	try {
		const info = ((await doc.getMetadata()).info ?? {}) as Record<string, unknown>;
		const labels = await doc.getPageLabels().catch(() => null);
		const pages: ReadPage[] = [];
		let chars = 0;
		let verticalChars = 0;
		for (let n = 1; n <= doc.numPages; n++) {
			check();
			const page = await doc.getPage(n);
			const content = await page.getTextContent();
			const runs = content.items.filter((i): i is TextRun & typeof i => 'str' in i);
			const lines = pageLines(runs, content.styles);
			chars += lines.chars;
			verticalChars += lines.verticalChars;
			const paragraphs = reflow(lines.lines);
			pages.push({
				page: n,
				label: labels?.[n - 1] ?? '',
				paragraphs,
				scanned: isScannedText(paragraphs.join(''))
			});
			page.cleanup();
			opts.progress?.(n, doc.numPages);
		}
		check();
		return {
			meta: {
				title: ownTitle(info.Title),
				author: typeof info.Author === 'string' ? info.Author.trim() : '',
				vertical: chars > 0 && verticalChars * 2 > chars
			},
			pages
		};
	} catch (err) {
		if (opts.signal?.aborted) throw opts.signal.reason;
		throw new PdfReadError(problemOf(err));
	}
}

/** The long edge of a page drawn to be read (recognize's READ_EDGE) and of one drawn to be shown. */
export const READ_PAGE_EDGE = 3000;
export const SHOW_PAGE_EDGE = 1600;

/** renderPage: page `n` drawn on white as a JPEG with its long edge `edge` pixels (forms and annotations left out). */
export async function renderPage(pdf: OpenPdf, n: number, edge: number): Promise<Blob> {
	const page = await pdf.doc.getPage(n);
	try {
		const base = page.getViewport({ scale: 1 });
		const viewport = page.getViewport({ scale: Math.min(8, edge / Math.max(base.width, base.height)) });
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(viewport.width);
		canvas.height = Math.round(viewport.height);
		await page.render({
			canvas,
			viewport,
			annotationMode: pdf.lib.AnnotationMode.DISABLE,
			background: '#ffffff'
		}).promise;
		const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, 'image/jpeg', 0.9));
		canvas.width = canvas.height = 0;
		if (!blob) throw new PdfReadError('unreadable');
		return blob;
	} finally {
		page.cleanup();
	}
}
