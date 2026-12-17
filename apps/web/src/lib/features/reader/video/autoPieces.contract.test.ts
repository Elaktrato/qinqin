// docs/contracts/hearing/hearing.json "subtitles" and uploads/intake.json rule "subtitlePiece" (the server's side:
// internal/hearing/contract_test.go, internal/intake/contract_test.go, handlers_hearing_subtitles_test.go).
import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../../../docs/contracts/hearing/hearing.json';
import intake from '../../../../../../../docs/contracts/uploads/intake.json';
import { writeDownPiece } from '#lib/api/subtitlePieces.ts';
import { PIECE_MAX_MS, PIECE_MIN_MS, PIECE_RATE, wavOfPiece } from './autoPieces';

const rule = intake.rules.find((r) => r.name === 'subtitlePiece')!;

describe('the automatic subtitles contract', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('cuts pieces the server takes', () => {
		expect(PIECE_RATE).toBe(fx.limits.sampleRate);
		expect(PIECE_MIN_MS).toBe(fx.limits.minMillis);
		expect(PIECE_MAX_MS).toBe(fx.subtitles.pieceMaxMillis);
		const longest = wavOfPiece(new Float32Array((PIECE_MAX_MS * PIECE_RATE) / 1000));
		expect(longest.length).toBeLessThanOrEqual(fx.subtitles.pieceMaxBytes);
		expect(fx.subtitles.pieceMaxBytes).toBe(rule.maxBytes);
	});

	it('posts the piece and the workspace as the intake rule names them', async () => {
		const answer = {
			text: '你好。',
			provider: 'openai',
			providerName: 'OpenAI',
			model: 'gpt-transcribe',
			source: 'own'
		};
		const fetch = vi.fn(async () => new Response(JSON.stringify(answer), { status: 200 }));
		vi.stubGlobal('fetch', fetch);
		expect(await writeDownPiece(7, wavOfPiece(new Float32Array(16000)))).toEqual(answer);
		const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('/api/hearing/subtitles');
		expect(init.method).toBe('POST');
		expect(rule.route).toBe('POST /api/hearing/subtitles');
		const form = init.body as FormData;
		expect([...form.keys()].sort()).toEqual([rule.field, ...rule.fields].sort());
		expect(form.get('workspace')).toBe('7');
		const file = form.get(rule.field) as File;
		expect(file.type).toBe('audio/wav');
		expect(file.size).toBe(44 + 32000);
	});
});
