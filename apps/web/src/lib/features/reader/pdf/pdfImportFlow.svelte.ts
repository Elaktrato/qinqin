// Adding a PDF to the Reader (#469), apart from its screens: the PDF is read on the device page by page, its scanned
// pages (pictures of text) are read one by one with the server's text recognition or the person's AI (#467's route),
// each beside its picture so its text can be checked and corrected, and the pages' text becomes the JSON the import
// sends (pdfText.ts). The PDF and the pictures stay on the device; a picture leaves it only to be read, as a photo
// lookup's does, and the server keeps none of them.

import type { Engine, Layout, RecognizeAnswer } from '#lib/recognize/recognize.ts';
import { MAX_PHOTO_BYTES } from '#lib/recognize/recognize.ts';
import { PdfReadError, READ_PAGE_EDGE, type OpenPdf, type PdfProblem, type ReadPage } from './pdfjs';
import { pdfPayload, reflow, type PdfMeta, type PdfPayload } from './pdfText';

/** reading: the PDF is being read; scanned: it has scanned pages to read or check; ready: the pages can be sent. */
export type PdfStep = 'reading' | 'scanned' | 'ready' | 'failed';

/**
 * A scanned page as read: the picture that was read, its text (one paragraph per line, which may be edited) and the
 * engine that read it (the AI's model; "" offline).
 */
export interface ReadScan {
	page: number;
	image: Blob;
	text: string;
	engine: Engine;
	model: string;
}

export interface PdfFlowDeps {
	open(data: Uint8Array): Promise<OpenPdf>;
	read(
		pdf: OpenPdf,
		opts: { progress: (done: number, total: number) => void; signal: AbortSignal }
	): Promise<{ meta: PdfMeta; pages: ReadPage[] }>;
	render(pdf: OpenPdf, page: number, edge: number): Promise<Blob>;
	recognize(image: Blob, opts: { engine: Engine; layout?: Layout }, signal: AbortSignal): Promise<RecognizeAnswer>;
}

/** A page drawn over the photo limit is drawn again this much smaller (a dense scan as a large JPEG). */
const SMALLER = 0.6;

/**
 * Adding a PDF to the Reader (#469): reads it on the device, recognises scanned pages, and builds the text the
 * import sends.
 */
export class PdfImportFlow {
	step = $state<PdfStep>('reading');
	/** Pages read so far and of how many, while reading or recognising. */
	done = $state(0);
	total = $state(0);
	problem = $state<PdfProblem | null>(null);
	pages = $state.raw<ReadPage[]>([]);
	meta = $state.raw<PdfMeta>({ title: '', author: '', vertical: false });
	/** The scanned pages read so far, in page order. */
	scans = $state<ReadScan[]>([]);
	/** A scanned page is being read. */
	recognising = $state(false);
	/** Why the last read of a scanned page failed (the read stops there; Read continues from that page). */
	readError = $state<unknown>(null);

	#deps: PdfFlowDeps;
	#pdf: OpenPdf | null = null;
	#abort = new AbortController();
	#reads: AbortController | null = null;

	constructor(deps: PdfFlowDeps) {
		this.#deps = deps;
	}

	/** The scanned pages, read or not. */
	get scanned(): ReadPage[] {
		return this.pages.filter((p) => p.scanned);
	}

	/** The scanned pages not read yet. */
	get unread(): ReadPage[] {
		const read = new Set(this.scans.map((s) => s.page));
		return this.scanned.filter((p) => !read.has(p.page));
	}

	/** Whether anything can be sent: a page with text, or a scanned page read. */
	get sendable(): boolean {
		return this.pages.some((p) => !p.scanned && p.paragraphs.length > 0) || this.scans.some((s) => s.text.trim());
	}

	/** start: reads the PDF's pages; a PDF without scanned pages is ready at once. */
	async start(file: Blob): Promise<void> {
		this.step = 'reading';
		this.problem = null;
		try {
			const data = new Uint8Array(await file.arrayBuffer());
			this.#pdf = await this.#deps.open(data);
			this.total = this.#pdf.doc.numPages;
			const got = await this.#deps.read(this.#pdf, {
				progress: (done, total) => {
					this.done = done;
					this.total = total;
				},
				signal: this.#abort.signal
			});
			if (this.#abort.signal.aborted) return;
			this.meta = got.meta;
			this.pages = got.pages;
			this.step = this.scanned.length > 0 ? 'scanned' : 'ready';
		} catch (err) {
			if (this.#abort.signal.aborted) return;
			this.problem = err instanceof PdfReadError ? err.problem : 'unreadable';
			this.step = 'failed';
			await this.close();
		}
	}

	/** recognise: reads the unread scanned pages one by one; stops at the first failure or when stopped. */
	async recognise(opts: { engine: Engine; layout?: Layout }): Promise<void> {
		const pdf = this.#pdf;
		if (!pdf || this.recognising) return;
		const reads = new AbortController();
		this.#reads = reads;
		this.recognising = true;
		this.readError = null;
		const todo = this.unread;
		this.total = this.scanned.length;
		this.done = this.scans.length;
		try {
			for (const page of todo) {
				if (reads.signal.aborted) break;
				let image = await this.#deps.render(pdf, page.page, READ_PAGE_EDGE);
				if (image.size > MAX_PHOTO_BYTES)
					image = await this.#deps.render(pdf, page.page, READ_PAGE_EDGE * SMALLER);
				const answer = await this.#deps.recognize(image, opts, reads.signal);
				if (reads.signal.aborted) break;
				const text = reflow(answer.text.split('\n').map((line) => ({ text: line, indent: false }))).join('\n');
				const scan = { page: page.page, image, text, engine: answer.engine, model: answer.model };
				this.scans = [...this.scans, scan].sort((a, b) => a.page - b.page);
				this.done = this.scans.length;
			}
		} catch (err) {
			if (!reads.signal.aborted) this.readError = err;
		} finally {
			this.recognising = false;
			if (this.#reads === reads) this.#reads = null;
		}
	}

	/** stop: no further scanned page is read; the ones read are kept. */
	stop(): void {
		this.#reads?.abort();
	}

	/** payload: the pages with text and the scanned pages read (their text as edited), for the import. */
	payload(): PdfPayload {
		const scans = new Map(this.scans.map((s) => [s.page, s]));
		const pages = this.pages.flatMap((p) => {
			if (!p.scanned)
				return p.paragraphs.length ? [{ page: p.page, label: p.label, paragraphs: p.paragraphs }] : [];
			const scan = scans.get(p.page);
			const paragraphs = (scan?.text ?? '')
				.split('\n')
				.map((l) => l.trim())
				.filter(Boolean);
			return paragraphs.length ? [{ page: p.page, label: p.label, paragraphs }] : [];
		});
		return pdfPayload(this.meta, pages);
	}

	/** The open PDF, to draw a page beside its text (null once closed or before it opened). */
	get pdf(): OpenPdf | null {
		return this.#pdf;
	}

	/** close: stops everything and closes the PDF (its worker ends). */
	async close(): Promise<void> {
		this.#abort.abort();
		this.#reads?.abort();
		const pdf = this.#pdf;
		this.#pdf = null;
		await pdf?.close();
	}
}
