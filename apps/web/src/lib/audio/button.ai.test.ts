import { describe, expect, it, vi } from 'vitest';
import { activate, buttonState, canSound } from './button';
import { cardAudio } from './cue';
import { listeningAudio, listeningSound } from '#lib/features/flashcards/cards/listening.ts';
import type { Player } from './player';
import type { AudioClip } from '#lib/api/audio.ts';
import type { Entry } from '#lib/api/types.ts';

// Play buttons, study cards and listening with the AI voice on (#301): the voice order of
// docs/contracts/audio/ai-voice.json.

const clip: AudioClip = { url: '/c/a.opus', packId: 'p', license: 'CC0', attribution: 'A', source: '' };

function fakePlayer(
	over: Partial<Player> = {}
): Player & { play: ReturnType<typeof vi.fn>; speak: ReturnType<typeof vi.fn> } {
	return {
		playing: false,
		stop: vi.fn(),
		play: vi.fn().mockResolvedValue(true),
		speak: vi.fn((_t: string, _l: string, onEnd?: () => void) => {
			onEnd?.();
			return true;
		}),
		...over
	} as never;
}

describe('buttonState with the AI voice', () => {
	it('shows a button where the device has no voice, titled AI voice', () => {
		const s = buttonState({ clips: [], speakText: '你好', deviceVoice: false, voiceAvailable: false, ai: true });
		expect(s.visible).toBe(true);
		expect(s.mode).toBe('voice');
		expect(s.title).toBe('AI voice');
	});
	it('still needs text', () => {
		expect(
			buttonState({ clips: [], speakText: '', deviceVoice: true, voiceAvailable: true, ai: true }).visible
		).toBe(false);
	});
	it('a recording still comes first', () => {
		expect(
			buttonState({ clips: [clip], speakText: '你好', deviceVoice: true, voiceAvailable: true, ai: true }).mode
		).toBe('clips');
	});
});

describe('activate with the AI voice', () => {
	it('speaks through the AI voice with the device voice as its fallback', async () => {
		const player = fakePlayer();
		await activate(player, { clips: [], speakText: '你好', deviceVoice: true, ai: true }, 'zh');
		expect(player.speak).toHaveBeenCalledWith('你好', 'zh', expect.any(Function), 1, { ai: true, device: true });
	});
	it('with the device voice off it still speaks, without a fallback', async () => {
		const player = fakePlayer();
		await activate(player, { clips: [], speakText: '你好', deviceVoice: false, ai: true }, 'zh', 0.75);
		expect(player.speak).toHaveBeenCalledWith('你好', 'zh', expect.any(Function), 0.75, {
			ai: true,
			device: false
		});
	});
	it('a failing recording hands over to the AI voice', async () => {
		const player = fakePlayer({ play: vi.fn().mockRejectedValue(new Error('x')) });
		await activate(player, { clips: [clip], speakText: '你好', deviceVoice: true, ai: true }, 'zh');
		expect(player.speak).toHaveBeenCalledWith('你好', 'zh', expect.any(Function), 1, { ai: true, device: true });
	});
	it('without the AI voice the device voice is called as before', async () => {
		const player = fakePlayer();
		await activate(player, { clips: [], speakText: '你好', deviceVoice: true }, 'zh');
		expect(player.speak).toHaveBeenCalledWith('你好', 'zh', expect.any(Function));
	});
});

describe('study cards and listening with the AI voice', () => {
	const entry = { written: '你好', language: 'zh', readings: [] } as unknown as Entry;
	const settings = { autoplay: false, deviceVoice: false };

	it('cardAudio carries the switch only when it is on', () => {
		expect(cardAudio(entry, null, settings).ai).toBeUndefined();
		expect(cardAudio(entry, null, settings, true).ai).toBe(true);
	});
	it('canSound: the AI voice is enough', () => {
		expect(canSound(cardAudio(entry, null, settings), [])).toBe(false);
		expect(canSound(cardAudio(entry, null, settings, true), [])).toBe(true);
	});
	it('listeningSound: a voice with the AI voice on, even without a device voice', () => {
		expect(listeningSound(listeningAudio(entry, null, settings, undefined, true), false)).toBe('voice');
		expect(listeningSound(listeningAudio(entry, null, settings), false)).toBe('none');
		expect(
			listeningSound(listeningAudio({ ...entry, written: '' } as Entry, null, settings, undefined, true), false)
		).toBe('none');
	});
});
