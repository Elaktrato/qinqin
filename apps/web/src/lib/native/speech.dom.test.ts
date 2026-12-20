import { afterEach, describe, expect, it, vi } from 'vitest';
import {
	canSynthesizeAudio,
	nativeSpeech,
	openVoiceSettings,
	probeVoice,
	resetSpeechCache,
	SPEECH_RATE,
	SYNTH_MAX_TEXT,
	synthesizeToAudio,
	voiceState,
	voiceTag
} from './speech';
import { fakeDocument } from '#lib/testing/context.ts';

const win = window as unknown as { Capacitor?: unknown };

afterEach(() => {
	delete win.Capacitor;
	resetSpeechCache();
});

function shell(speech: Record<string, unknown>) {
	win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinSpeech: speech } };
}

describe('device voice in a normal browser', () => {
	it('is absent and does nothing', async () => {
		expect(nativeSpeech()).toBeNull();
		expect(voiceState('zh')).toBe('unknown');
		expect(await probeVoice('zh')).toBe('unknown');
		await expect(openVoiceSettings()).resolves.toBeUndefined();
	});

	it('cannot give its speech as audio (#519): the page’s speech synthesis is not captured', async () => {
		expect(canSynthesizeAudio()).toBe(false);
		expect(await synthesizeToAudio('你好', 'zh')).toBeNull();
	});
});

describe('device voice in the shell', () => {
	it('asks the engine once per language and remembers the answer', async () => {
		const isAvailable = vi.fn(async ({ lang }: { lang: string }) => ({ available: lang === 'zh', engine: true }));
		shell({ isAvailable });
		expect(voiceState('zh')).toBe('unknown');
		expect(await probeVoice('zh')).toBe('ok');
		expect(await probeVoice('ja')).toBe('missing');
		expect(voiceState('zh')).toBe('ok');
		expect(voiceState('ja')).toBe('missing');
		await probeVoice('zh');
		expect(isAvailable).toHaveBeenCalledTimes(2);
	});

	it('remembers the locale the engine speaks with: a Brazilian voice for Portuguese (#735)', async () => {
		shell({ isAvailable: vi.fn(async () => ({ available: true, engine: true, tag: 'pt-BR' })) });
		expect(voiceTag('pt')).toBeUndefined();
		expect(await probeVoice('pt')).toBe('ok');
		expect(voiceTag('pt')).toBe('pt-BR');
		resetSpeechCache();
		expect(voiceTag('pt')).toBeUndefined();
	});

	it('a failing engine query is unknown, not missing, and is asked again', async () => {
		const isAvailable = vi.fn().mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce({ available: true });
		shell({ isAvailable });
		expect(await probeVoice('ja')).toBe('unknown');
		expect(await probeVoice('ja')).toBe('ok');
	});

	it('speaks at the learner rate and reports whether it was spoken', async () => {
		const speak = vi.fn(async () => ({ spoken: true }));
		shell({ isAvailable: async () => ({ available: true }), speak });
		const s = nativeSpeech();
		expect(await s?.speak('你好', 'zh')).toBe(true);
		expect(speak).toHaveBeenCalledWith({ text: '你好', lang: 'zh', rate: SPEECH_RATE });
	});

	it('slow playback (#229) speaks at 0.75 of the learner rate', async () => {
		const speak = vi.fn(async () => ({ spoken: true }));
		shell({ isAvailable: async () => ({ available: true }), speak });
		await nativeSpeech()?.speak('公式', 'zh', 0.75);
		expect(speak).toHaveBeenCalledWith({ text: '公式', lang: 'zh', rate: SPEECH_RATE * 0.75 });
	});

	it('a missing voice on speak marks the language missing', async () => {
		shell({
			isAvailable: async () => ({ available: true }),
			speak: vi.fn().mockRejectedValue(new Error('no voice'))
		});
		const s = nativeSpeech();
		expect(await s?.speak('你好', 'zh')).toBe(false);
		expect(voiceState('zh')).toBe('missing');
	});

	it('stop and the settings screen go to the plugin', async () => {
		const stop = vi.fn(async () => undefined);
		const open = vi.fn(async () => undefined);
		shell({ stop, openVoiceSettings: open });
		nativeSpeech()?.stop();
		await openVoiceSettings();
		expect(stop).toHaveBeenCalled();
		expect(open).toHaveBeenCalled();
	});

	describe('back from the voice settings (#594)', () => {
		const hide = (doc: ReturnType<typeof fakeDocument>, state: string) => {
			doc.visibilityState = state;
			doc.dispatch(new Event('visibilitychange'));
		};

		it('forgets the voices when the learner comes back, so a voice installed there shows', async () => {
			let installed = false;
			const isAvailable = vi.fn(async () => ({ available: installed, engine: true }));
			shell({ isAvailable, openVoiceSettings: vi.fn(async () => undefined) });
			expect(await probeVoice('ja')).toBe('missing');
			const doc = fakeDocument();
			const onReturn = vi.fn();
			await openVoiceSettings({ document: doc, onReturn });
			hide(doc, 'hidden');
			installed = true;
			// Still in the settings: nothing is forgotten yet.
			expect(voiceState('ja')).toBe('missing');
			expect(onReturn).not.toHaveBeenCalled();
			hide(doc, 'visible');
			expect(voiceState('ja')).toBe('unknown');
			expect(onReturn).toHaveBeenCalledTimes(1);
			expect(await probeVoice('ja')).toBe('ok');
			// Once: a later return to the app is not a return from the settings.
			hide(doc, 'hidden');
			hide(doc, 'visible');
			expect(voiceState('ja')).toBe('ok');
			expect(onReturn).toHaveBeenCalledTimes(1);
		});

		it('waits for no return when no settings screen opened, or outside the shell', async () => {
			const isAvailable = vi.fn(async () => ({ available: false, engine: true }));
			shell({ isAvailable, openVoiceSettings: vi.fn().mockRejectedValue(new Error('no settings screen')) });
			expect(await probeVoice('zh')).toBe('missing');
			const doc = fakeDocument();
			const onReturn = vi.fn();
			await openVoiceSettings({ document: doc, onReturn });
			hide(doc, 'hidden');
			hide(doc, 'visible');
			expect(voiceState('zh')).toBe('missing');
			delete win.Capacitor;
			await openVoiceSettings({ document: doc, onReturn });
			hide(doc, 'hidden');
			hide(doc, 'visible');
			expect(onReturn).not.toHaveBeenCalled();
		});
	});

	describe('speech as audio (#519, the model’s wave in Say it)', () => {
		// "RIFF" and four more bytes, as the plugin returns a WAV file: base64.
		const wav = btoa('RIFF\u0000\u0001\u0002\u0003');

		it('asks the plugin for a WAV at the learner rate and gives it as a blob', async () => {
			const synthesize = vi.fn(async () => ({ audio: wav, mime: 'audio/wav' }));
			shell({ synthesize });
			expect(canSynthesizeAudio()).toBe(true);
			const blob = await synthesizeToAudio(' 你好 ', 'zh');
			expect(synthesize).toHaveBeenCalledWith({ text: '你好', lang: 'zh', rate: SPEECH_RATE });
			expect(blob?.type).toBe('audio/wav');
			expect(blob?.size).toBe(8);
			expect((await blob?.text())?.slice(0, 4)).toBe('RIFF');
		});

		it('is null on an engine error, an app without the call, empty audio or bad base64', async () => {
			shell({ synthesize: vi.fn().mockRejectedValue(new Error('no voice')) });
			expect(await synthesizeToAudio('你好', 'zh')).toBeNull();
			shell({ synthesize: vi.fn().mockRejectedValue(new Error('"synthesize" is not implemented on android')) });
			expect(await synthesizeToAudio('你好', 'zh')).toBeNull();
			shell({ synthesize: vi.fn(async () => ({ audio: '' })) });
			expect(await synthesizeToAudio('你好', 'zh')).toBeNull();
			shell({ synthesize: vi.fn(async () => ({ audio: '***not base64***' })) });
			expect(await synthesizeToAudio('你好', 'zh')).toBeNull();
		});

		it('sends nothing for empty or too long text', async () => {
			const synthesize = vi.fn(async () => ({ audio: wav }));
			shell({ synthesize });
			expect(await synthesizeToAudio('  ', 'zh')).toBeNull();
			expect(await synthesizeToAudio('好'.repeat(SYNTH_MAX_TEXT + 1), 'zh')).toBeNull();
			expect(synthesize).not.toHaveBeenCalled();
			// Without a mime type it is a WAV.
			expect((await synthesizeToAudio('好'.repeat(SYNTH_MAX_TEXT), 'zh'))?.type).toBe('audio/wav');
		});
	});
});
