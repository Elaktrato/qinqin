import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AudioClip } from '#lib/api/audio.ts';
import { AiVoice } from '#lib/audio/aiVoice.svelte.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { ClipCache } from '#lib/context/caches.ts';
import { firstModelAudio, modelLoader, modelSources } from './modelSource';

// Where the model's wave comes from (#519): the clip, else the AI voice's clip, else the device voice spoken into a
// file in the Android app, else nothing (the browser's device voice).

afterEach(() => {
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

describe('modelSources', () => {
	it('a clip is the model alone, whatever else could speak', () => {
		expect(modelSources({ clip: true, ai: true, deviceAudio: true })).toEqual(['clip']);
		expect(modelSources({ clip: true, ai: false, deviceAudio: false })).toEqual(['clip']);
	});

	it('without a clip: the AI voice first, the device voice behind it, as a play tries them', () => {
		expect(modelSources({ clip: false, ai: true, deviceAudio: true })).toEqual(['ai', 'device']);
		expect(modelSources({ clip: false, ai: true, deviceAudio: false })).toEqual(['ai']);
		expect(modelSources({ clip: false, ai: false, deviceAudio: true })).toEqual(['device']);
	});

	it('nothing that can be had as audio: no model wave', () => {
		expect(modelSources({ clip: false, ai: false, deviceAudio: false })).toEqual([]);
	});
});

describe('firstModelAudio', () => {
	it('takes the first source that gives audio and says which it was', async () => {
		const ai = vi.fn(async () => new Blob(['ai']));
		const device = vi.fn(async () => new Blob(['device']));
		const got = await firstModelAudio(['ai', 'device'], { ai, device });
		expect(got?.source).toBe('ai');
		expect(await got?.blob.text()).toBe('ai');
		expect(device).not.toHaveBeenCalled();
	});

	it('falls through a source that fails, gives nothing or is missing', async () => {
		expect(
			(
				await firstModelAudio(['ai', 'device'], {
					ai: async () => Promise.reject(new Error('429')),
					device: async () => new Blob(['d'])
				})
			)?.source
		).toBe('device');
		expect(
			(await firstModelAudio(['ai', 'device'], { ai: async () => null, device: async () => new Blob(['d']) }))
				?.source
		).toBe('device');
		expect(
			(
				await firstModelAudio(['ai', 'device'], {
					ai: async () => new Blob([]),
					device: async () => new Blob(['d'])
				})
			)?.source
		).toBe('device');
		expect((await firstModelAudio(['clip', 'device'], { device: async () => new Blob(['d']) }))?.source).toBe(
			'device'
		);
		expect(await firstModelAudio(['device'], { device: async () => null })).toBeNull();
		expect(await firstModelAudio([], {})).toBeNull();
	});
});

const clip = {
	url: '/api/audio/clips/1',
	packId: 'p',
	license: 'CC BY 4.0',
	attribution: 'Pack',
	source: 'pack'
} as unknown as AudioClip;
const voiceAudio = (over: Partial<CardAudio> = {}): CardAudio => ({
	clips: [],
	speakText: '故乡',
	lang: 'zh',
	deviceVoice: true,
	...over
});
const ON = { aiVoice: { enabled: true, provider: 'openai', voice: 'nova', speed: 1 } };

function aiVoice(
	settings: Record<string, unknown> | null,
	fetch: () => Promise<Blob> = vi.fn(async () => new Blob(['ai-clip'])),
	online = true
) {
	let n = 0;
	vi.stubGlobal(
		'URL',
		Object.assign(URL, { createObjectURL: vi.fn(() => `blob:clip-${++n}`), revokeObjectURL: vi.fn() })
	);
	const clips = new ClipCache();
	const notify = vi.fn();
	const ai = new AiVoice({ settings: () => settings, clips, online: () => online, fetch, notify });
	return { ai, clips, notify };
}

// The blob behind an object URL, as fetch would read it.
const reader = (blobs: Record<string, Blob>) => vi.fn(async (url: string) => blobs[url] ?? new Blob([url]));

describe('modelLoader', () => {
	it('a clip of the installed packs: the clip, from the session’s slots', async () => {
		const { ai, clips } = aiVoice(ON);
		const read = reader({});
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ clips: [clip], ai: true }),
			clips,
			ai,
			read,
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		// The clip's slot loads through the API client; here it is already in the slots.
		clips.slots.set(clip.url, { promise: Promise.resolve('blob:pack'), url: 'blob:pack' });
		const got = await load?.();
		expect(got?.source).toBe('clip');
		expect(read).toHaveBeenCalledWith('blob:pack');
		expect(synthesize).not.toHaveBeenCalled();
	});

	it('the AI voice when the learner switched it on: its clip, fetched once for the wave and Play the model together', async () => {
		const fetch = vi.fn(async () => new Blob(['ai-clip']));
		const { ai, clips } = aiVoice(ON, fetch);
		const read = reader({});
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ ai: true }),
			clips,
			ai,
			read,
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		// Play the model asked for the clip first (the player's AI step).
		const played = await ai.clip('故乡', 'zh');
		const got = await load?.();
		expect(got?.source).toBe('ai');
		expect(read).toHaveBeenCalledWith(played);
		expect(fetch).toHaveBeenCalledTimes(1);
		expect(synthesize).not.toHaveBeenCalled();
	});

	it('a failing AI voice cools down (as a failed play) and the device voice’s audio is the model', async () => {
		const { ai, clips, notify } = aiVoice(ON, async () => Promise.reject(new Error('provider down')));
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ ai: true }),
			clips,
			ai,
			read: reader({}),
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		const got = await load?.();
		expect(got?.source).toBe('device');
		expect(synthesize).toHaveBeenCalledWith('故乡', 'zh');
		expect(ai.cooling).toBe(true);
		expect(notify).toHaveBeenCalledWith(true);
	});

	it('a cooling AI voice is not asked again: straight to the device voice', async () => {
		const fetch = vi.fn(async () => new Blob(['ai-clip']));
		const { ai, clips } = aiVoice(ON, fetch);
		ai.failed(new Error('earlier'));
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const load = modelLoader({
			audio: voiceAudio({ ai: true }),
			clips,
			ai,
			read: reader({}),
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect((await load?.())?.source).toBe('device');
		expect(fetch).not.toHaveBeenCalled();
	});

	it('the AI voice switched off: never asked, even when it could be', async () => {
		const fetch = vi.fn(async () => new Blob(['ai-clip']));
		const { ai, clips } = aiVoice({ aiVoice: { enabled: false, provider: 'openai' } }, fetch);
		const synthesize = vi.fn(async () => new Blob(['wav']));
		// audio.ai is what the card resolved: off.
		const load = modelLoader({
			audio: voiceAudio(),
			clips,
			ai,
			read: reader({}),
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect((await load?.())?.source).toBe('device');
		expect(fetch).not.toHaveBeenCalled();
	});

	it('the device voice in the Android app: spoken into a file on the device', async () => {
		const synthesize = vi.fn(async () => new Blob(['wav'], { type: 'audio/wav' }));
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			synthesize,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		const got = await load?.();
		expect(got?.source).toBe('device');
		expect(got?.blob.type).toBe('audio/wav');
	});

	it('the device voice in a browser, or with no voice or the setting off: no loader at all (the note)', () => {
		const synthesize = vi.fn(async () => new Blob(['wav']));
		const deps = { clips: new ClipCache(), ai: null, synthesize };
		expect(
			modelLoader({ ...deps, audio: voiceAudio(), canSynthesize: () => false, deviceReady: () => true })
		).toBeUndefined();
		expect(
			modelLoader({ ...deps, audio: voiceAudio(), canSynthesize: () => true, deviceReady: () => false })
		).toBeUndefined();
		expect(
			modelLoader({
				...deps,
				audio: voiceAudio({ deviceVoice: false }),
				canSynthesize: () => true,
				deviceReady: () => true
			})
		).toBeUndefined();
		expect(
			modelLoader({
				...deps,
				audio: voiceAudio({ speakText: '' }),
				canSynthesize: () => true,
				deviceReady: () => true
			})
		).toBeUndefined();
		expect(synthesize).not.toHaveBeenCalled();
	});

	it('the device voice failing to give audio: null, so the panel shows its note', async () => {
		const load = modelLoader({
			audio: voiceAudio(),
			clips: new ClipCache(),
			ai: null,
			synthesize: async () => null,
			canSynthesize: () => true,
			deviceReady: () => true
		});
		expect(await load?.()).toBeNull();
	});
});
