import { describe, expect, it } from 'vitest';

import fixture from '../../../../../../../docs/contracts/cards/listening.json';
import type { AudioClip } from '#lib/api/audio.ts';
import { listeningSound, listeningSpeakText } from './listening';

// docs/contracts/cards/listening.json: what the device voice says and what the front can play (#135).
describe('listening cards (docs/contracts/cards/listening.json)', () => {
	for (const c of fixture.speakText) {
		it(`speakText: ${c.name}`, () => {
			const entry = { written: c.written, language: c.language, readings: c.readings };
			expect(listeningSpeakText(entry, (c as { pinned?: string }).pinned)).toBe(c.expect);
		});
	}

	for (const c of fixture.sound) {
		it(`sound: ${c.name}`, () => {
			const clips = Array.from({ length: c.clips }, (_, i) => ({ url: `/c/${i}` }) as AudioClip);
			const audio = { clips, speakText: c.speakText, lang: 'zh', deviceVoice: c.deviceVoice };
			expect(listeningSound(audio, c.voice)).toBe(c.expect);
		});
	}
});
