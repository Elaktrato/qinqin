import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/hearing/hearing.json';
import {
	checkTake,
	hearingReading,
	MAX_READING_RUNES,
	MAX_TEXT_RUNES,
	transcribeTake,
	type HintKind,
	type Understood,
	type UnitStatus
} from './hearing';
import { HEARING_MAX_MS, HEARING_MIN_MS, HEARING_RATE, SPOKEN_MAX_MS } from './wav';

// docs/contracts/hearing/hearing.json (the server's side: internal/hearing/contract_test.go, handlers_hearing_test.go).
describe('the hearing contract', () => {
	afterEach(() => vi.unstubAllGlobals());

	it('holds the limits', () => {
		expect(HEARING_RATE).toBe(fx.limits.sampleRate);
		expect(HEARING_MIN_MS).toBe(fx.limits.minMillis);
		expect(HEARING_MAX_MS).toBe(fx.limits.maxMillis);
		expect(MAX_TEXT_RUNES).toBe(fx.limits.maxTextRunes);
		expect(MAX_READING_RUNES).toBe(fx.limits.maxReadingRunes);
		// The longest WAV the client writes fits the server's cap.
		expect(44 + (HEARING_MAX_MS * HEARING_RATE * 2) / 1000).toBeLessThanOrEqual(fx.limits.maxBytes);
		expect(SPOKEN_MAX_MS).toBe(fx.limits.maxSpokenMillis);
		expect(44 + (SPOKEN_MAX_MS * HEARING_RATE * 2) / 1000).toBeLessThanOrEqual(fx.limits.maxSpokenBytes);
	});

	it('posts a spoken reply of up to a minute, with only the workspace', async () => {
		const answer = {
			text: '你好',
			provider: 'openai',
			providerName: 'OpenAI',
			model: 'gpt-transcribe',
			source: 'own'
		};
		const fetch = vi.fn(async () => new Response(JSON.stringify(answer), { status: 200 }));
		vi.stubGlobal('fetch', fetch);
		// 70 s at 16 kHz: cut at 60 s, not at a check's 15.
		const got = await transcribeTake(7, { samples: new Float32Array(16000 * 70), sampleRate: 16000 });
		expect(got).toEqual(answer);
		const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('/api/hearing/transcribe');
		const form = init.body as FormData;
		expect([...form.keys()].sort()).toEqual(['file', 'workspace']);
		expect(form.get('workspace')).toBe('7');
		expect((form.get('file') as File).size).toBe(44 + (SPOKEN_MAX_MS * HEARING_RATE * 2) / 1000);
		expect(await transcribeTake(7, { samples: new Float32Array(100), sampleRate: 16000 })).toBeNull();
		expect(fetch).toHaveBeenCalledTimes(1);
	});

	it('names every status, summary and hint kind the server sends', () => {
		const statuses: UnitStatus[] = ['ok', 'same_sound', 'tone', 'different', 'missed', 'extra'];
		const understood: Understood[] = ['all', 'partly', 'none', 'nothing_heard'];
		const kinds: HintKind[] = ['initial', 'final', 'tone', 'length', 'geminate', 'moraic_n', 'voicing', 'sound'];
		expect(statuses).toEqual(fx.statuses);
		expect(understood).toEqual(fx.understood);
		expect(kinds).toEqual(fx.hintKinds);
	});

	it('posts a 16 kHz WAV, the workspace, the text and the reading as a form', async () => {
		const fetch = vi.fn(async () => new Response(JSON.stringify(fx.answer), { status: 200 }));
		vi.stubGlobal('fetch', fetch);
		const got = await checkTake(
			7,
			{ samples: new Float32Array(48000), sampleRate: 48000 },
			{ text: ' 我是學生 ', reading: '' }
		);
		expect(got).toEqual(fx.answer);
		const [url, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
		expect(url).toBe('/api/hearing');
		const form = init.body as FormData;
		expect(form.get('workspace')).toBe('7');
		expect(form.get('text')).toBe('我是學生');
		expect(form.has('reading')).toBe(false);
		const file = form.get('file') as File;
		expect(file.type).toBe('audio/wav');
		expect(file.size).toBe(44 + 32000);
	});

	it('sends a long reading whole, and none past the limit rather than a cut one', async () => {
		const fetch = vi.fn(async () => new Response(JSON.stringify(fx.answer), { status: 200 }));
		vi.stubGlobal('fetch', fetch);
		const take = { samples: new Float32Array(16000), sampleRate: 16000 };
		const long = 'shì '.repeat(40).trim();
		await checkTake(7, take, { text: '是'.repeat(40), reading: long });
		await checkTake(7, take, { text: '是', reading: 'a'.repeat(MAX_READING_RUNES + 1) });
		const forms = fetch.mock.calls.map((c) => (c as unknown as [string, RequestInit])[1].body as FormData);
		expect(forms[0].get('reading')).toBe(long);
		expect(forms[1].has('reading')).toBe(false);
	});

	it('sends nothing for a take shorter than the minimum', async () => {
		const fetch = vi.fn();
		vi.stubGlobal('fetch', fetch);
		expect(
			await checkTake(7, { samples: new Float32Array(100), sampleRate: 16000 }, { text: '是', reading: '' })
		).toBeNull();
		expect(fetch).not.toHaveBeenCalled();
	});

	it('sends the pinyin of a Chinese word and the kana of a Japanese one', () => {
		const readings = [
			{ type: 'pinyin', value: 'xué xiào' },
			{ type: 'kana', value: 'がっこう' }
		];
		expect(hearingReading('zh-TW', readings)).toBe('xué xiào');
		expect(hearingReading('ja', readings)).toBe('がっこう');
		expect(hearingReading('ko', readings)).toBe('');
	});
});
