import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SPEECH_RATE, type NativeSpeech, type VoiceState } from '../native/speech';
import { deviceVoice } from './voice';

// A stand-in speech synthesis: records utterances; tests end them by hand.
class Utterance {
	text: string;
	voice: unknown = null;
	lang = '';
	rate = 1;
	onend: (() => void) | null = null;
	onerror: ((e: { error: string }) => void) | null = null;
	constructor(text: string) {
		this.text = text;
	}
}

function fakeSynth(voices: { lang: string }[]) {
	const spoken: Utterance[] = [];
	const synth = {
		spoken,
		speaking: false,
		pending: false,
		getVoices: () => voices,
		speak(u: Utterance) {
			spoken.push(u);
			synth.speaking = true;
		},
		cancel: vi.fn(() => {
			const last = spoken.at(-1);
			synth.speaking = false;
			last?.onerror?.({ error: 'interrupted' });
		})
	};
	return synth;
}

const g = globalThis as unknown as { SpeechSynthesisUtterance?: unknown };
beforeEach(() => {
	g.SpeechSynthesisUtterance = Utterance;
});
afterEach(() => {
	delete g.SpeechSynthesisUtterance;
});

const asSynth = (s: ReturnType<typeof fakeSynth>) => s as unknown as SpeechSynthesis;
const ready = () => Promise.resolve();

describe('deviceVoice in a browser', () => {
	it('checks for a voice of the language once the list is there', async () => {
		const synth = fakeSynth([{ lang: 'ja-JP' }]);
		const v = deviceVoice({ synth: asSynth(synth), native: null, voicesReady: ready });
		expect(v.id).toBe('device');
		expect(v.canOpenSettings).toBe(false);
		expect(await v.check('ja')).toBe('ok');
		expect(await v.check('zh')).toBe('missing');
	});

	it('is unsupported without speech synthesis', async () => {
		const v = deviceVoice({ synth: null, native: null, voicesReady: ready });
		expect(await v.check('ja')).toBe('unsupported');
		expect(await v.speak('水', 'ja', 1)).toBe('failed');
	});

	it('speaks at the rate with the language voice and reports the end', async () => {
		const synth = fakeSynth([{ lang: 'ja-JP' }]);
		const v = deviceVoice({ synth: asSynth(synth), native: null, voicesReady: ready });
		const done = v.speak('水を飲みます。', 'ja', 0.75);
		const u = synth.spoken[0];
		expect(u.text).toBe('水を飲みます。');
		expect(u.rate).toBe(0.75);
		expect(u.lang).toBe('ja-JP');
		u.onend?.();
		expect(await done).toBe('ended');
	});

	it('a stop is an interruption, also when the browser reports the cancelled utterance as ended', async () => {
		const synth = fakeSynth([{ lang: 'ja-JP' }]);
		const v = deviceVoice({ synth: asSynth(synth), native: null, voicesReady: ready });
		const done = v.speak('一。', 'ja', 1);
		v.stop();
		synth.spoken[0].onend?.();
		expect(await done).toBe('interrupted');
	});

	it('another sound cancelling the synthesis interrupts it; a voice error is a failure', async () => {
		const synth = fakeSynth([{ lang: 'ja-JP' }]);
		const v = deviceVoice({ synth: asSynth(synth), native: null, voicesReady: ready });
		const first = v.speak('一。', 'ja', 1);
		synth.cancel();
		expect(await first).toBe('interrupted');
		const second = v.speak('二。', 'ja', 1);
		synth.spoken[1].onerror?.({ error: 'synthesis-failed' });
		expect(await second).toBe('failed');
	});

	it('a newer utterance interrupts the older one and cancels what was queued', async () => {
		const synth = fakeSynth([{ lang: 'ja-JP' }]);
		const v = deviceVoice({ synth: asSynth(synth), native: null, voicesReady: ready });
		const first = v.speak('一。', 'ja', 1);
		const second = v.speak('二。', 'ja', 1);
		expect(await first).toBe('interrupted');
		expect(synth.cancel).toHaveBeenCalledTimes(1);
		synth.spoken[1].onend?.();
		expect(await second).toBe('ended');
	});
});

describe('deviceVoice in the Android shell', () => {
	function shell(state: VoiceState, speak: NativeSpeech['speak']) {
		const native: NativeSpeech = { state: () => state, speak: vi.fn(speak), stop: vi.fn() };
		const probe = vi.fn(async () => state);
		const open = vi.fn(async () => undefined);
		return { native, probe, open, v: deviceVoice({ synth: null, native, probe, openSettings: open }) };
	}

	it('asks the engine, and can open the voice settings', async () => {
		const s = shell('missing', async () => false);
		expect(await s.v.check('zh')).toBe('missing');
		expect(s.probe).toHaveBeenCalledWith('zh');
		expect(s.v.canOpenSettings).toBe(true);
		await s.v.openSettings();
		expect(s.open).toHaveBeenCalled();
	});

	it('an engine that did not answer counts as no voice', async () => {
		const s = shell('unknown', async () => false);
		expect(await s.v.check('ja')).toBe('missing');
	});

	it('speaks with the rate; spoken is ended, not spoken is an interruption unless the voice is missing', async () => {
		const ok = shell('ok', async () => true);
		expect(await ok.v.speak('你好。', 'zh', 1.25)).toBe('ended');
		// NativeSpeech scales the learner rate (#229): 1.25 absolute is 1.25 / SPEECH_RATE of it, so the shell hears 1.25.
		expect(ok.native.speak).toHaveBeenCalledWith('你好。', 'zh', 1.25 / SPEECH_RATE);
		const stopped = shell('ok', async () => false);
		expect(await stopped.v.speak('你好。', 'zh', 1)).toBe('interrupted');
		const broken = shell('missing', async () => false);
		expect(await broken.v.speak('你好。', 'zh', 1)).toBe('failed');
	});

	it('stop goes to the engine and settles the utterance at once', async () => {
		let finish: (spoken: boolean) => void = () => undefined;
		const s = shell('ok', () => new Promise<boolean>((r) => (finish = r)));
		const done = s.v.speak('你好。', 'zh', 1);
		s.v.stop();
		expect(await done).toBe('interrupted');
		expect(s.native.stop).toHaveBeenCalled();
		finish(false);
	});
});
