import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { NaturalVoice } from '#lib/audio/naturalVoice.svelte.ts';
import { ClipCache } from '#lib/context/caches.ts';
import type { Api } from '#lib/context/deps.ts';
import { resetSpeechCache } from '#lib/native/speech.ts';
import AudioSettings from './AudioSettings.svelte';

// Settings → Workspaces → Audio → Natural voice (from the server) (docs/contracts/speech/, plan task D2): shown only
// when the server offers it for the workspace's language; Female, Male or Device voice only; a sample through the
// player; the line that it needs the server and what happens offline; the credit of the voice models.

const KEY = 'b'.repeat(64);
const STATUS = {
	enabled: true,
	languages: [
		{
			lang: 'zh',
			voices: ['female', 'male'],
			pack: {
				id: 'kokoro-zh',
				version: '1.1-zh-6cc0f0d2',
				licence: 'Apache-2.0',
				attribution: 'Kokoro-82M v1.1-zh by hexgrad (ONNX: onnx-community); Chinese data by LongMaoData'
			}
		}
	],
	maxTextRunes: 200
};
const TITLE = 'Natural voice (from the server)';

interface Setup {
	settings?: Record<string, unknown>;
	language?: string;
	status?: unknown;
	online?: boolean;
	post?: (body: unknown) => unknown;
	/** Set the status before rendering (a session that read it earlier, now offline). */
	known?: boolean;
}

function setup(o: Setup = {}) {
	const api = vi.fn(async (_path: string, options: { method?: string; body?: unknown } = {}) => {
		if ((options.method ?? 'GET') === 'GET') return o.status ?? STATUS;
		return (o.post ?? (() => ({ clip: `/api/speech/clips/${KEY}.wav`, seconds: 0.5 })))(options.body);
	});
	const natural = new NaturalVoice({
		settings: () => o.settings ?? {},
		clips: new ClipCache(),
		online: () => o.online ?? true,
		api: api as unknown as Api,
		clip: async () => new Blob(['RIFF'])
	});
	if (o.known) natural.status = STATUS as never;
	const play = vi.fn(async () => true);
	const onChange = vi.fn(async () => undefined);
	render(AudioSettings, {
		props: { settings: o.settings ?? {}, onChange, language: o.language ?? 'zh', natural, player: { play } }
	});
	return { api, natural, play, onChange };
}

beforeEach(() => {
	Object.assign(URL, { createObjectURL: () => 'blob:sample', revokeObjectURL: () => undefined });
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('AudioSettings: the natural voice', () => {
	it("is offered for the workspace's language: Female by default, the note, the sample, the credit and the licences link", async () => {
		setup();
		const group = await screen.findByRole('radiogroup', { name: TITLE });
		expect(group).toBeTruthy();
		expect(screen.getByRole('radio', { name: 'Female' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByRole('radio', { name: 'Male' }).getAttribute('aria-checked')).toBe('false');
		expect(screen.getByRole('radio', { name: 'Device voice only' })).toBeTruthy();
		expect(
			screen.getByText("Needs a connection to your server. Offline, your device's voice speaks.")
		).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Play a sample' })).toBeTruthy();
		expect(
			screen.getByText(/Voice models: Kokoro-82M v1\.1-zh by hexgrad .*Licence as stated: Apache-2\.0\./)
		).toBeTruthy();
		expect(screen.getByRole('link', { name: /Voice models and their licences/ }).getAttribute('href')).toBe(
			'/sources#sources-speech'
		);
		expect(screen.queryByText(/You're offline/)).toBeNull();
	});

	it('is hidden when the server offers no natural voice', async () => {
		const { api } = setup({ status: { enabled: false, languages: [], maxTextRunes: 200 } });
		await waitFor(() => expect(api).toHaveBeenCalled());
		await Promise.resolve();
		expect(screen.queryByRole('radiogroup', { name: TITLE })).toBeNull();
		expect(screen.getByRole('checkbox', { name: 'Use device voice when no recording exists' })).toBeTruthy();
	});

	it('is hidden for a language without a voice (Spanish)', async () => {
		const { api } = setup({ language: 'es' });
		await waitFor(() => expect(api).toHaveBeenCalled());
		await Promise.resolve();
		expect(screen.queryByRole('radiogroup', { name: TITLE })).toBeNull();
	});

	it("is hidden without the session's natural voice", () => {
		render(AudioSettings, { props: { settings: {}, onChange: async () => undefined } });
		expect(screen.queryByRole('radiogroup', { name: TITLE })).toBeNull();
	});

	it('saves the choice as naturalVoice', async () => {
		const { onChange } = setup();
		await fireEvent.click(await screen.findByRole('radio', { name: 'Male' }));
		expect(onChange).toHaveBeenCalledWith({ naturalVoice: 'male' });
		await fireEvent.click(screen.getByRole('radio', { name: 'Device voice only' }));
		expect(onChange).toHaveBeenCalledWith({ naturalVoice: 'off' });
	});

	it('Device voice only: no sample to play', async () => {
		setup({ settings: { naturalVoice: 'off' } });
		expect((await screen.findByRole('radio', { name: 'Device voice only' })).getAttribute('aria-checked')).toBe(
			'true'
		);
		expect(screen.queryByRole('button', { name: 'Play a sample' })).toBeNull();
	});

	it('the sample is made by the server in the chosen voice and plays through the player', async () => {
		const { api, play } = setup({ settings: { naturalVoice: 'male' } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play a sample' }));
		await waitFor(() => expect(play).toHaveBeenCalledOnce());
		expect(play).toHaveBeenCalledWith([
			{ url: 'blob:sample', packId: '', license: '', attribution: '', source: 'natural' }
		]);
		const post = api.mock.calls.find(([, opts]) => opts?.method === 'POST');
		expect(post?.[1]?.body).toEqual({ lang: 'zh', text: '你好！很高兴认识你。', voice: 'male' });
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('a sample the server cannot make says so', async () => {
		const { play } = setup({
			post: () => {
				throw new ApiError(502, JSON.stringify({ error: 'speech_failed', message: 'x' }));
			}
		});
		await fireEvent.click(await screen.findByRole('button', { name: 'Play a sample' }));
		expect((await screen.findByRole('alert')).textContent).toBe(
			'The natural voice could not play the sample. Try again later.'
		);
		expect(play).not.toHaveBeenCalled();
		// The failure cooled the voice down: the line says the device voice speaks until it is back.
		expect(
			screen.getByText(
				"The natural voice is not available right now, so your device's voice speaks until it is back."
			)
		).toBeTruthy();
	});

	it('offline: says the device voice speaks now, and the sample waits for the connection', async () => {
		const { api } = setup({ online: false, known: true });
		expect(await screen.findByText("You're offline, so your device's voice speaks for now.")).toBeTruthy();
		expect((screen.getByRole('button', { name: 'Play a sample' }) as HTMLButtonElement).disabled).toBe(true);
		expect(api).not.toHaveBeenCalled();
	});
});

describe('AudioSettings: the device voice in the Android app (#594)', () => {
	const win = window as unknown as { Capacitor?: unknown };
	afterEach(() => {
		delete win.Capacitor;
		resetSpeechCache();
	});

	it('asks for the voices again when the learner comes back from the voice settings', async () => {
		let installed = false;
		const isAvailable = vi.fn(async ({ lang }: { lang: string }) => ({ available: lang === 'zh' || installed }));
		const openVoiceSettings = vi.fn(async () => undefined);
		win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinSpeech: { isAvailable, openVoiceSettings } } };
		setup();
		expect(await screen.findByText(/No Japanese voice is installed/)).toBeTruthy();
		await fireEvent.click(screen.getByRole('button', { name: 'Open voice settings' }));
		expect(openVoiceSettings).toHaveBeenCalledTimes(1);
		installed = true;
		// The page is visible again: back from the settings.
		document.dispatchEvent(new Event('visibilitychange'));
		await waitFor(() => expect(screen.queryByText(/No Japanese voice is installed/)).toBeNull());
		expect(isAvailable).toHaveBeenCalledTimes(4);
	});
});

describe('AudioSettings: a Portuguese workspace with only a Brazilian voice (#735, Portuguese plan ruling 8.9)', () => {
	const win = window as unknown as { Capacitor?: unknown; speechSynthesis?: unknown };
	const HINT = /No European Portuguese voice on this device/;
	const voices = (...langs: string[]) => {
		win.speechSynthesis = {
			getVoices: () => langs.map((lang) => ({ lang })),
			addEventListener: () => undefined,
			removeEventListener: () => undefined
		};
	};
	afterEach(() => {
		delete win.Capacitor;
		delete win.speechSynthesis;
		resetSpeechCache();
	});

	it('says so in a browser whose only Portuguese voice is Brazilian', async () => {
		voices('en-GB', 'pt-BR');
		setup({ language: 'pt' });
		expect(await screen.findByText(HINT)).toBeTruthy();
	});

	it('says nothing when a European Portuguese voice is there, or in another language', async () => {
		voices('pt-BR', 'pt-PT');
		setup({ language: 'pt' });
		await screen.findByRole('checkbox', { name: /device voice/i });
		expect(screen.queryByText(HINT)).toBeNull();
		cleanup();
		voices('pt-BR');
		setup({ language: 'zh' });
		await screen.findByRole('checkbox', { name: /device voice/i });
		expect(screen.queryByText(HINT)).toBeNull();
	});

	it('says when the Android app has no Portuguese voice at all: the device voice stays silent', async () => {
		const isAvailable = vi.fn(async ({ lang }: { lang: string }) => ({ available: lang !== 'pt' }));
		win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinSpeech: { isAvailable } } };
		setup({ language: 'pt' });
		expect(await screen.findByText(/No Portuguese voice is installed/)).toBeTruthy();
		expect(screen.queryByText(HINT)).toBeNull();
	});

	it('says so in the Android app when the engine answers with a Brazilian voice', async () => {
		const isAvailable = vi.fn(async ({ lang }: { lang: string }) =>
			lang === 'pt' ? { available: true, tag: 'pt-BR' } : { available: true }
		);
		win.Capacitor = { isNativePlatform: () => true, Plugins: { QinqinSpeech: { isAvailable } } };
		setup({ language: 'pt' });
		expect(await screen.findByText(HINT)).toBeTruthy();
	});
});

describe('AudioSettings: a Spanish workspace with only a Latin American voice (#207)', () => {
	const win = window as unknown as { speechSynthesis?: unknown };
	afterEach(() => {
		delete win.speechSynthesis;
		resetSpeechCache();
	});

	it('names the Spanish of Spain, not Portuguese', async () => {
		win.speechSynthesis = {
			getVoices: () => [{ lang: 'es-MX' }],
			addEventListener: () => undefined,
			removeEventListener: () => undefined
		};
		setup({ language: 'es' });
		expect(await screen.findByText(/No voice from Spain on this device/)).toBeTruthy();
		expect(screen.queryByText(/European Portuguese/)).toBeNull();
	});
});
