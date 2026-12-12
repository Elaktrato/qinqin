// What the PDF import says (#469), apart from its components: why a PDF could not be read, the line over its scanned
// pages and the line under the button that reads them (the photo lookup's engine rules, worded for a PDF's pages).

import { t } from '#lib/i18n/index.ts';
import type { Engine, ReadingCapabilities } from '#lib/recognize/recognize.ts';
import { readNote } from '#lib/search/photo/photoLookup.ts';
import type { PdfProblem } from './pdfjs';

/** The sentence of a PDF that could not be read. */
export function problemText(problem: PdfProblem | null): string {
	switch (problem) {
		case 'tooLarge':
			return t('reader.pdf.problem.tooLarge');
		case 'tooManyPages':
			return t('reader.pdf.problem.tooManyPages');
		case 'password':
			return t('reader.pdf.problem.password');
		case 'timeout':
			return t('reader.pdf.problem.timeout');
	}
	return t('reader.pdf.problem.unreadable');
}

/** The line over the scanned pages: all of the PDF is a scan, or some of its pages are. */
export function scannedIntro(scanned: number, pages: number): string {
	return scanned === pages
		? t('reader.pdf.scannedAll', { count: pages })
		: t('reader.pdf.scannedSome', { count: scanned, total: pages });
}

/** The line under Read: what reading the pages does, or why it cannot run (`ok` false: the button is disabled). */
export function scanNote(
	caps: ReadingCapabilities | null,
	engine: Engine,
	languageName: string
): { ok: boolean; text: string } {
	const note = readNote(caps, engine, languageName);
	if (!note.ok) return note;
	return { ok: true, text: engine === 'ai' ? t('reader.pdf.aiNote') : t('reader.pdf.offlineNote') };
}
