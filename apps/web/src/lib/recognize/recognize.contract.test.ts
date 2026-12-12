import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/recognize/recognize.json';
import { MAX_PHOTO_BYTES, MAX_TEXT_RUNES, parseAnswer, recognizePhoto, verticalAllowed } from './recognize';

// docs/contracts/recognize/recognize.json (the server's side: recognize/contract_test.go, handlers_recognize_test.go).
describe('the recognize contract', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('holds the limits', () => {
		expect(MAX_PHOTO_BYTES).toBe(fx.limits.maxBytes);
		expect(MAX_TEXT_RUNES).toBe(fx.limits.maxRunes);
	});

	it('offers vertical reading only where the server takes it', () => {
		for (const c of fx.options) {
			if (c.layout !== 'vertical' || c.engine === 'telepathy') continue;
			expect(verticalAllowed(c.lang, c.engine as 'offline' | 'ai'), `${c.lang} ${c.engine}`).toBe(c.ok);
		}
		expect(verticalAllowed('ja', 'offline')).toBe(true);
	});

	it('reads every answer example', () => {
		for (const ex of [fx.answer.offline, fx.answer.ai, fx.answer.empty]) {
			const a = parseAnswer(ex);
			expect(Object.keys(a).sort()).toEqual(fx.answer.keys);
			expect(a).toEqual(ex);
		}
	});

	it('posts the photo, the workspace, the engine and the layout as a form', async () => {
		const fetch = vi.fn(async () => new Response(JSON.stringify(fx.answer.offline), { status: 200 }));
		vi.stubGlobal('fetch', fetch);
		const photo = new Blob(['jpeg'], { type: 'image/jpeg' });
		const answer = await recognizePhoto(7, photo, { engine: 'offline', layout: 'vertical' });
		expect(answer).toEqual(fx.answer.offline);
		const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('/api/recognize');
		expect(init.method).toBe('POST');
		const form = init.body as FormData;
		expect(form.get('workspace')).toBe('7');
		expect(form.get('engine')).toBe('offline');
		expect(form.get('layout')).toBe('vertical');
		expect(form.get('file')).toBeInstanceOf(Blob);
	});
});
