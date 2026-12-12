import { describe, expect, it } from 'vitest';
import {
	AUDIO_AUTOPLAY_KEY,
	AUDIO_DEVICE_VOICE_KEY,
	NATURAL_VOICE_CHOICES,
	NATURAL_VOICE_KEY,
	readAudioSettings,
	readNaturalVoice
} from './settings';
import settingsFixture from '../../../../../docs/contracts/settings/workspace-settings.json';

describe('readAudioSettings', () => {
	it('defaults to no autoplay and device voice on', () => {
		expect(readAudioSettings({})).toEqual({ autoplay: false, deviceVoice: true });
	});
	it('reads the workspace keys', () => {
		expect(readAudioSettings({ audioAutoplay: true, audioDeviceVoice: false })).toEqual({
			autoplay: true,
			deviceVoice: false
		});
	});
	it('ignores values that are not booleans', () => {
		expect(readAudioSettings({ audioAutoplay: 'yes', audioDeviceVoice: 0 })).toEqual({
			autoplay: false,
			deviceVoice: true
		});
	});
});

describe('docs/contracts/settings/workspace-settings.json: audio keys', () => {
	const fixture = settingsFixture as unknown as {
		rule: string;
		keys: { key: string; default: unknown }[];
		parse: {
			name: string;
			settings: Record<string, unknown> | null;
			expect: { audio: { autoplay: boolean; deviceVoice: boolean } };
		}[];
	};
	it('has the defaults of the key table', () => {
		expect(fixture.rule).toBe('settings/workspace-settings');
		const def = (k: string) => fixture.keys.find((x) => x.key === k)?.default;
		expect(readAudioSettings({})).toEqual({
			autoplay: def(AUDIO_AUTOPLAY_KEY),
			deviceVoice: def(AUDIO_DEVICE_VOICE_KEY)
		});
	});
	for (const c of fixture.parse) {
		it(c.name, () => expect(readAudioSettings(c.settings)).toEqual(c.expect.audio));
	}
});

describe('readNaturalVoice (workspace-settings.json naturalVoice)', () => {
	it('is female by default and for anything it does not know', () => {
		for (const settings of [
			null,
			undefined,
			{},
			{ naturalVoice: 'Male' },
			{ naturalVoice: 'zf_001' },
			{ naturalVoice: 1 },
			{ naturalVoice: null },
			{ naturalVoice: { voice: 'male' } }
		])
			expect(readNaturalVoice(settings as Record<string, unknown> | null | undefined)).toBe('female');
	});
	it('reads the three choices', () => {
		for (const v of NATURAL_VOICE_CHOICES) expect(readNaturalVoice({ naturalVoice: v })).toBe(v);
		expect(NATURAL_VOICE_CHOICES).toEqual(['female', 'male', 'off']);
	});
	it('is the key of the contract table, owned here', () => {
		const fixture = settingsFixture as unknown as { keys: { key: string; shape: string; owner: string }[] };
		const row = fixture.keys.find((k) => k.key === NATURAL_VOICE_KEY);
		expect(row?.owner).toBe('apps/web/src/lib/audio/settings.ts');
		expect(row?.shape).toBe('string: "female" | "male" | "off"');
	});
});
