import { describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/audio/ai-voice.json';
import type { AudioClip } from '../api/audio';
import type { AiSpeech } from './aiVoice.svelte';
import type { OrderInput } from './aiVoice';
import { activate } from './button';
import { createPlayer } from './player';
import { aiVoiceSource, deviceVoice, naturalVoiceSource, withFallback, type NaturalReader } from './voice';

// docs/contracts/audio/ai-voice.json `order` through the real shared player (a play button, a card) and the real
// read-aloud sources (plan 2026-12-09-kokoro-speech-pack.md, task E3): every step that may be tried is tried once, in
// the fixture's order, when each one fails in turn (a recording, the AI voice's and the natural voice's clips will not
// play; the device voice speaks).

const f = fixture as unknown as { order: { cases: { name: string; input: OrderInput; expect: string[] }[] } };

const clip: AudioClip = { url: '/c/a.opus', packId: 'p', license: 'CC0', attribution: 'A', source: '' };
const STEP: Record<string, string> = { '/c/a.opus': 'clip', 'blob:ai': 'ai', 'blob:natural': 'natural' };

/** An audio element on which nothing plays: each source it is given is a step tried (and failed). */
function failingAudio(steps: string[]) {
	return () =>
		({
			src: '',
			playbackRate: 1,
			defaultPlaybackRate: 1,
			preservesPitch: false,
			addEventListener: () => undefined,
			removeEventListener: () => undefined,
			pause: () => undefined,
			play(this: { src: string }) {
				steps.push(STEP[this.src] ?? this.src);
				return Promise.reject(new Error('NotAllowedError'));
			}
		}) as unknown as HTMLAudioElement;
}

function world(i: OrderInput) {
	const steps: string[] = [];
	const native = {
		state: () => (i.deviceVoice ? ('ok' as const) : ('missing' as const)),
		speak: vi.fn(async () => {
			steps.push('device');
			return true;
		}),
		stop: vi.fn()
	};
	const ai: AiSpeech = {
		usable: () => i.ai && i.online && !i.cooling,
		clip: async () => 'blob:ai',
		failed: vi.fn(),
		speed: 1
	};
	const usable = () => i.natural && i.online && !i.naturalCooling;
	const natural: NaturalReader = {
		usable,
		mayTry: usable,
		speak: async () => 'blob:natural',
		failed: vi.fn()
	};
	const player = createPlayer(failingAudio(steps), null, undefined, undefined, native, ai, natural);
	return { steps, native, ai, natural, player };
}

describe('docs/contracts/audio/ai-voice.json order through the player and read aloud', () => {
	for (const c of f.order.cases) {
		it(c.name, async () => {
			const i = c.input;
			const w = world(i);
			const text = i.text ? '你好' : '';
			if (i.readAloud) {
				// As the reader builds it (readerAloud.svelte.ts): the AI voice, the natural voice, the device voice.
				const device = deviceVoice({ native: w.native, probe: async () => (i.deviceVoice ? 'ok' : 'missing') });
				const behindAi = w.natural.usable('zh')
					? withFallback(naturalVoiceSource(w.natural, w.player), device)
					: device;
				const voice = i.ai ? withFallback(aiVoiceSource(w.ai, w.player), behindAi) : behindAi;
				if (text !== '') await voice.speak(text, 'zh', 1);
			} else {
				// As a play button and a card press it: the card says whether the AI voice is on and the natural voice known.
				await activate(
					w.player,
					{
						clips: i.clips ? [clip] : [],
						speakText: text,
						deviceVoice: i.deviceSetting,
						ai: i.ai,
						natural: i.natural && i.online && !i.naturalCooling
					},
					'zh'
				);
			}
			expect(w.steps).toEqual(c.expect);
		});
	}
});
