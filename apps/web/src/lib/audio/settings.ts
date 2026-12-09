/** The audio keys of the workspace settings. */
export const AUDIO_AUTOPLAY_KEY = 'audioAutoplay';
export const AUDIO_DEVICE_VOICE_KEY = 'audioDeviceVoice';

export interface AudioSettings {
	/** Play the recording when a study card is revealed. Default off. */
	autoplay: boolean;
	/** Speak with the device's voice when no recording exists. Default on. */
	deviceVoice: boolean;
}

/** readAudioSettings reads the audio keys of a workspace's settings; anything but a boolean falls back to the default. */
export function readAudioSettings(settings: Record<string, unknown> | null | undefined): AudioSettings {
	const s = settings ?? {};
	return {
		autoplay: typeof s[AUDIO_AUTOPLAY_KEY] === 'boolean' ? (s[AUDIO_AUTOPLAY_KEY] as boolean) : false,
		deviceVoice: typeof s[AUDIO_DEVICE_VOICE_KEY] === 'boolean' ? (s[AUDIO_DEVICE_VOICE_KEY] as boolean) : true
	};
}

/** The natural voice's workspace-settings key (docs/contracts/settings/workspace-settings.json, speech/README.md). */
export const NATURAL_VOICE_KEY = 'naturalVoice';

/** The learner's natural voice: a voice of the server's speech pack, or `off` for "Device voice only". */
export type NaturalVoiceChoice = 'female' | 'male' | 'off';

/** The choices in the order Settings shows them. */
export const NATURAL_VOICE_CHOICES: readonly NaturalVoiceChoice[] = ['female', 'male', 'off'];

/** readNaturalVoice reads `naturalVoice`: female, male or off; anything else (absent, another string or type) is female. */
export function readNaturalVoice(settings: Record<string, unknown> | null | undefined): NaturalVoiceChoice {
	const v = settings?.[NATURAL_VOICE_KEY];
	return v === 'male' || v === 'off' ? v : 'female';
}
