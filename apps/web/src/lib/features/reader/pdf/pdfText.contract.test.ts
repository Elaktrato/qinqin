import { describe, expect, it } from 'vitest';
import fx from '../../../../../../../docs/contracts/library/pdf.json';
import { MAX_PDF_BYTES, MAX_PDF_PAGES, PARSE_SECONDS, pdfPayload, reflow } from './pdfText';

// docs/contracts/library/pdf.json (the server's side: library/textimport/pdf_contract_test.go).
describe('the PDF import contract', () => {
	it('holds the limits', () => {
		expect(MAX_PDF_BYTES).toBe(fx.limits.maxBytes);
		expect(MAX_PDF_PAGES).toBe(fx.limits.maxPages);
		expect(PARSE_SECONDS).toBe(fx.limits.parseSeconds);
	});

	it('reflows every case of a page’s lines', () => {
		for (const c of fx.reflow) expect(reflow(c.lines), c.name).toEqual(c.want);
	});

	it('sends the payload’s keys, a page’s paragraphs one per line', () => {
		const p = pdfPayload({ title: 'T', author: '', vertical: false }, [
			{ page: 1, label: '1', paragraphs: ['你好。', '我喝茶。'] }
		]);
		expect(Object.keys(p).sort()).toEqual([...fx.payload.keys].sort());
		expect(Object.keys(p.pages[0]).sort()).toEqual([...fx.payload.pageKeys].sort());
		expect(p.pages[0].text).toBe('你好。\n我喝茶。');
	});
});
