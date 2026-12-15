import { afterEach, describe, expect, it, vi } from 'vitest';
import preview from '../../../../../docs/contracts/anki-import/preview.json';
import result from '../../../../../docs/contracts/anki-import/result.json';
import { decodeAnkiPreview, decodeAnkiResult, previewAnkiImport, runAnkiImport, AnkiAnswerError } from './ankiImport';

// docs/contracts/anki-import/preview.json and result.json (#60): the strict decoders read every example and refuse
// the broken answers; the routes get the file and the learner's choice as a form.

describe('docs/contracts/anki-import', () => {
	it('decodes every preview example as it is', () => {
		expect(preview.rule).toBe('anki-import/preview');
		for (const ex of preview.examples) expect(decodeAnkiPreview(ex.answer), ex.name).toEqual(ex.answer);
	});

	it('refuses the broken previews', () => {
		for (const ex of preview.invalid) expect(decodeAnkiPreview(ex.answer), ex.name).toBeNull();
	});

	it('decodes every result example and refuses the broken ones', () => {
		expect(result.rule).toBe('anki-import/result');
		for (const ex of result.examples) expect(decodeAnkiResult(ex.answer), ex.name).toEqual(ex.answer);
		for (const ex of result.invalid) expect(decodeAnkiResult(ex.answer), ex.name).toBeNull();
	});
});

describe('the Anki import routes', () => {
	afterEach(() => vi.unstubAllGlobals());

	function stub(answer: unknown) {
		const fetchMock = vi.fn(
			async () =>
				new Response(JSON.stringify(answer), { status: 200, headers: { 'Content-Type': 'application/json' } })
		);
		vi.stubGlobal('fetch', fetchMock);
		return fetchMock;
	}

	it('sends the file, the workspace, the mapping and the deck as a form', async () => {
		const fetchMock = stub(preview.examples[1].answer);
		const file = new File(['Word,Reading\n水,shuǐ\n'], 'words.csv', { type: 'text/csv' });
		const out = await previewAnkiImport(file, {
			workspaceId: 7,
			mappings: { csv: { written: 0, reading: 1 } },
			deck: 'anki'
		});
		expect(out.format).toBe('csv');
		const [path, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
		expect(path).toContain('/api/import/anki/preview');
		const form = init.body as FormData;
		expect(form.get('workspace')).toBe('7');
		expect(form.get('mapping')).toBe('{"csv":{"written":0,"reading":1}}');
		expect(form.get('deck')).toBe('anki');
		expect((form.get('file') as File).name).toBe('words.csv');
	});

	it('refuses an answer that breaks the contract', async () => {
		stub({ decksCreated: 1 });
		await expect(
			runAnkiImport(new File(['x'], 'x.csv'), { workspaceId: 7, mappings: {}, deck: 'general' })
		).rejects.toBeInstanceOf(AnkiAnswerError);
	});
});
