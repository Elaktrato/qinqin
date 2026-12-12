import { describe, expect, it, vi } from 'vitest';
import type { SpeakEnd, VoiceSource } from '#lib/audio/voice.ts';
import { planRange } from './readAloud';
import { ReadAloudPlayer } from './readAloudPlayer.svelte';

// #301: while a sentence is spoken, the voice is asked to get the next one ready (an AI voice fetches its clip).
describe('ReadAloudPlayer: prepare', () => {
	it('asks for the next sentence while one is spoken, and nothing after the last', async () => {
		const ends: ((how: SpeakEnd) => void)[] = [];
		const prepared: string[] = [];
		const voice: VoiceSource = {
			id: 'ai',
			canOpenSettings: false,
			openSettings: async () => undefined,
			check: async () => 'ok',
			speak: () => new Promise<SpeakEnd>((resolve) => ends.push(resolve)),
			prepare: vi.fn((text: string) => void prepared.push(text)),
			stop: vi.fn()
		};
		const player = new ReadAloudPlayer({ voice: () => voice, keepAwake: () => () => undefined });
		await player.start(planRange(['一。二。', '三。'], { p: 0, offset: 0 }, null), {
			lang: 'zh',
			openEnded: false
		});
		expect(prepared).toEqual(['二。']);
		const flush = () => new Promise((r) => setTimeout(r, 0));
		ends.at(-1)!('ended');
		await flush();
		expect(prepared).toEqual(['二。', '三。']);
		ends.at(-1)!('ended');
		await flush();
		expect(prepared).toEqual(['二。', '三。']);
	});
});
