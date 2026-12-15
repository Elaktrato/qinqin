import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/speech/order.json';
import type { AudioClip } from '#lib/api/audio.ts';
import type { AiSpeech } from '#lib/audio/aiVoice.svelte.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import type { NaturalSpeech } from '#lib/audio/naturalVoice.svelte.ts';
import { ClipCache } from '#lib/context/caches.ts';
import { modelLoader, modelSources, type ModelSource } from './modelSource';

// docs/contracts/speech/order.json: Say it's model sources, clip -> AI voice -> natural voice -> device audio, the
// same on every platform (the server's voice before the phone's own), and Play the model plays the wave's clip.

interface Input {
	clip: boolean;
	ai: boolean;
	online: boolean;
	lang: string;
	text: boolean;
	speechLanguages: string[];
	naturalVoice: 'female' | 'male' | 'off';
	deviceAudio: boolean;
	failing: string[];
}
interface Case {
	name: string;
	input: Input;
	expect: { candidates: string[]; wave: string; play: string; sameClip: boolean };
}
const f = fixture as unknown as { rule: string; order: string[]; cases: Case[] };

/** The fixture names the Android source deviceAudio; the web calls it device. */
const wire = (s: ModelSource): string => (s === 'device' ? 'deviceAudio' : s);

const clip = {
	url: '/api/audio/clips/1',
	packId: 'p',
	license: 'CC BY 4.0',
	attribution: 'Pack',
	source: 'pack'
} as unknown as AudioClip;

/** A world in which each source does what the case says: answers, or fails this time. */
function world(i: Input) {
	const fails = (s: string) => i.failing.includes(s);
	const audio: CardAudio = {
		clips: i.clip ? [clip] : [],
		speakText: i.text ? '学校' : '',
		lang: i.lang,
		deviceVoice: true,
		...(i.ai ? { ai: true } : {})
	};
	const clips = new ClipCache();
	const pack = fails('clip') ? Promise.reject(new Error('unreadable')) : Promise.resolve('blob:pack');
	pack.catch(() => undefined);
	clips.slots.set(clip.url, fails('clip') ? { promise: pack } : { promise: pack, url: 'blob:pack' });
	const ai: AiSpeech = {
		usable: () => i.ai && i.online,
		clip: async () => (fails('ai') ? Promise.reject(new Error('provider down')) : 'blob:ai'),
		failed: vi.fn(),
		speed: 1
	};
	const natural: NaturalSpeech = {
		mayTry: (lang) => i.online && i.naturalVoice !== 'off' && i.speechLanguages.includes(lang),
		speak: vi.fn(async () => (fails('natural') ? null : 'blob:natural')),
		failed: vi.fn()
	};
	const read = vi.fn(async (url: string) => new Blob([url]));
	const synthesize = vi.fn(async () => (fails('deviceAudio') ? null : new Blob(['device'])));
	const load = modelLoader({
		audio,
		clips,
		ai,
		natural,
		read,
		synthesize,
		canSynthesize: () => i.deviceAudio,
		deviceReady: () => true
	});
	return { load, read, natural };
}

afterEach(() => vi.restoreAllMocks());

describe('docs/contracts/speech/order.json', () => {
	it('names the rule and the order', () => {
		expect(f.rule).toBe('speech/order');
		expect(f.order).toEqual(['clip', 'ai', 'natural', 'deviceAudio']);
		// The web's order is the fixture's, the device step last on every platform.
		expect(modelSources({ clip: false, ai: true, natural: true, deviceAudio: true }).map(wire)).toEqual(
			f.order.slice(1)
		);
	});

	for (const c of f.cases) {
		it(c.name, async () => {
			const i = c.input;
			const candidates = modelSources({
				clip: i.clip,
				ai: i.ai && i.online && i.text,
				natural: i.online && i.text && i.naturalVoice !== 'off' && i.speechLanguages.includes(i.lang),
				deviceAudio: i.deviceAudio && i.text
			});
			expect(candidates.map(wire)).toEqual(c.expect.candidates);

			const { load, read, natural } = world(i);
			const got = load === undefined ? null : await load();
			const wave = got === null ? 'none' : wire(got.source);
			expect(wave).toBe(c.expect.wave);
			// Play the model plays the wave's source; for a clip, the AI voice and the natural voice the very clip drawn.
			expect(c.expect.play).toBe(wave);
			expect(c.expect.sameClip).toBe(['clip', 'ai', 'natural'].includes(wave));
			if (wave === 'natural') {
				expect(natural.speak).toHaveBeenCalledTimes(1);
				expect(read).toHaveBeenLastCalledWith('blob:natural');
			}
			if (!candidates.includes('natural')) expect(natural.speak).not.toHaveBeenCalled();
		});
	}
});
