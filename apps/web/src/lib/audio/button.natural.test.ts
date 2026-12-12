import { describe, expect, it, vi } from 'vitest';
import type { Entry } from '../api/types';
import { listeningAudio, listeningSound } from '#lib/features/flashcards/cards/listening.ts';
import { activate, buttonState, canSound } from './button';
import { cardAudio, naturalReading, naturalRequest } from './cue';
import type { Player } from './player';

// Play buttons and cards with the server's natural voice (task E3): a button shows for it without a device voice
// once the session knows the server speaks the language, and its request carries the word's reading.

function fakePlayer(): Player & { play: ReturnType<typeof vi.fn>; speak: ReturnType<typeof vi.fn> } {
	return {
		playing: false,
		stop: vi.fn(),
		play: vi.fn().mockResolvedValue(true),
		speak: vi.fn((_t: string, _l: string, onEnd?: () => void) => {
			onEnd?.();
			return true;
		})
	} as never;
}

const entry = {
	id: 3,
	language: 'zh',
	written: '银行',
	readings: [{ type: 'pinyin', value: 'yín háng', ord: 0 }]
} as unknown as Entry;
const settings = { autoplay: false, deviceVoice: true };

describe('buttonState with the natural voice', () => {
	it('shows a voice button without a device voice, titled as the natural voice', () => {
		const s = buttonState({
			clips: [],
			speakText: '银行',
			deviceVoice: false,
			voiceAvailable: false,
			natural: true
		});
		expect(s).toEqual({ visible: true, mode: 'voice', title: 'Natural voice' });
	});

	it('the AI voice speaks first, so the title names it; no text, no button', () => {
		expect(
			buttonState({
				clips: [],
				speakText: '银行',
				deviceVoice: true,
				voiceAvailable: true,
				ai: true,
				natural: true
			}).title
		).toBe('AI voice');
		expect(
			buttonState({ clips: [], speakText: '', deviceVoice: false, voiceAvailable: false, natural: true }).visible
		).toBe(false);
	});

	it('not known to speak the language: as before', () => {
		expect(
			buttonState({ clips: [], speakText: '银行', deviceVoice: false, voiceAvailable: false, natural: false })
				.visible
		).toBe(false);
		expect(buttonState({ clips: [], speakText: '银行', deviceVoice: true, voiceAvailable: true }).title).toBe(
			'Device voice'
		);
	});
});

describe('activate with the natural voice', () => {
	it('speaks with the reading, the device voice behind it', async () => {
		const player = fakePlayer();
		await activate(player, { clips: [], speakText: '银行', deviceVoice: true, reading: 'yín háng' }, 'zh');
		expect(player.speak).toHaveBeenCalledWith('银行', 'zh', expect.any(Function), 1, {
			device: true,
			reading: 'yín háng'
		});
	});

	it('the device voice off: the natural voice alone, when it is known to speak', async () => {
		const player = fakePlayer();
		await activate(player, { clips: [], speakText: '银行', deviceVoice: false, natural: true }, 'zh', 0.75);
		expect(player.speak).toHaveBeenCalledWith('银行', 'zh', expect.any(Function), 0.75, { device: false });
	});

	it('with the AI voice: the reading travels along for the natural step', async () => {
		const player = fakePlayer();
		await activate(
			player,
			{ clips: [], speakText: '银行', deviceVoice: true, ai: true, reading: 'yín háng' },
			'zh'
		);
		expect(player.speak).toHaveBeenCalledWith('银行', 'zh', expect.any(Function), 1, {
			ai: true,
			device: true,
			reading: 'yín háng'
		});
	});
});

describe('cards with the natural voice', () => {
	it('cardAudio and listeningAudio carry the pinyin and whether the natural voice speaks', () => {
		expect(cardAudio(entry, null, settings)).toEqual({
			clips: [],
			speakText: '银行',
			lang: 'zh',
			deviceVoice: true,
			reading: 'yín háng'
		});
		expect(cardAudio(entry, null, settings, false, true).natural).toBe(true);
		const pinned = {
			...entry,
			readings: [...entry.readings, { type: 'pinyin', value: 'yín xíng', ord: 1 }]
		} as unknown as Entry;
		expect(listeningAudio(pinned, null, settings, 'yín xíng').reading).toBe('yín xíng');
		expect(listeningAudio(pinned, null, settings, undefined, false, true).natural).toBe(true);
		// Japanese speaks its kana reading as the text: no separate reading.
		const ja = {
			id: 4,
			language: 'ja',
			written: '今日',
			readings: [{ type: 'kana', value: 'きょう', ord: 0 }]
		} as unknown as Entry;
		expect(listeningAudio(ja, null, settings).reading).toBeUndefined();
	});

	it('the natural voice alone makes a card sound', () => {
		const audio = listeningAudio(entry, null, { autoplay: false, deviceVoice: false }, undefined, false, true);
		expect(listeningSound(audio, false)).toBe('voice');
		expect(canSound(audio, [])).toBe(true);
		const without = listeningAudio(entry, null, { autoplay: false, deviceVoice: false });
		expect(listeningSound(without, false)).toBe('none');
		expect(canSound(without, [])).toBe(false);
	});

	it('naturalRequest is the text the voices say with its reading; naturalReading prefers the pinned pinyin', () => {
		expect(naturalRequest({ lang: 'zh', speakText: '银行', reading: 'yín háng' })).toEqual({
			lang: 'zh',
			text: '银行',
			reading: 'yín háng'
		});
		expect(naturalRequest({ lang: 'ja', speakText: 'きょう' })).toEqual({ lang: 'ja', text: 'きょう' });
		const readings = [
			{ type: 'pinyin', value: 'yín háng' },
			{ type: 'pinyin', value: 'yín xíng' }
		];
		expect(naturalReading(readings)).toBe('yín háng');
		expect(naturalReading(readings, 'yín xíng')).toBe('yín xíng');
		expect(naturalReading(readings, 'zzz')).toBe('yín háng');
		expect(naturalReading([{ type: 'kana', value: 'きょう' }])).toBeUndefined();
		expect(naturalReading(undefined)).toBeUndefined();
	});
});
