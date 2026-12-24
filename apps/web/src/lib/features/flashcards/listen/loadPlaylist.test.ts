import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/audio/button.ts', () => ({ activate: vi.fn(() => Promise.resolve()), headwordClips: () => [] }));

import { activate } from '#lib/audio/button.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { sayWith } from './loadPlaylist';

function session(settings: Record<string, unknown>): Session {
	return {
		player: {},
		workspaces: { current: { id: 1, language: 'zh', settings } },
		aiVoice: { on: false },
		naturalVoice: { usable: (lang: string) => lang === 'zh', mayTry: () => false }
	} as unknown as Session;
}

describe('sayWith', () => {
	it('keeps the device voice off for the studied language when the workspace says so, not for a meaning', async () => {
		const s = session({ audioDeviceVoice: false });
		await sayWith(s, true, { text: '猫', lang: 'zh', clips: [] });
		await sayWith(s, true, { text: 'cat', lang: 'en' });
		expect(
			vi.mocked(activate).mock.calls.map(([, input, lang]) => [lang, input.deviceVoice, input.natural])
		).toEqual([
			['zh', false, true],
			['en', true, false]
		]);
	});

	it('lets the player try the natural voice before the server has answered', async () => {
		vi.mocked(activate).mockClear();
		const s = session({ audioDeviceVoice: false });
		(s as unknown as { naturalVoice: unknown }).naturalVoice = { usable: () => false, mayTry: () => true };
		await sayWith(s, true, { text: '猫', lang: 'zh' });
		expect(vi.mocked(activate).mock.calls[0][1]).toMatchObject({ natural: true, deviceVoice: false });
	});

	it('plays recordings only online and uses the AI voice only online', async () => {
		vi.mocked(activate).mockClear();
		const s = session({});
		(s as unknown as { aiVoice: { on: boolean } }).aiVoice.on = true;
		const clip = { url: '/a.mp3', packId: 'p', license: '', attribution: '', source: 'pack' };
		await sayWith(s, false, { text: '猫', lang: 'zh', clips: [clip], reading: 'māo' });
		const [, input] = vi.mocked(activate).mock.calls[0];
		expect(input).toMatchObject({ clips: [], ai: false, reading: 'māo', speakText: '猫' });
	});
});
