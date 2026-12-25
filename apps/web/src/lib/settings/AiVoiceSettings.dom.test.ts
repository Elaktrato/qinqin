import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { AiStatus, ProviderInfo } from '#lib/api/ai.ts';

vi.mock('#lib/api/ai.ts', () => ({
	getAiStatus: vi.fn(),
	getAiProviders: vi.fn(),
	getSpeechUsage: vi.fn(),
	clearSpeech: vi.fn(),
	fetchSpeech: vi.fn()
}));

import * as ai from '#lib/api/ai.ts';
import { testContext, type TestContext } from '#lib/testing/context.ts';
import AiVoiceSettings from './AiVoiceSettings.svelte';

// #301: Settings → Workspaces → Audio → AI voice.

const m = vi.mocked(ai);

const speech = {
	defaultModel: 'gpt-4o-mini-tts',
	models: [
		{ id: 'gpt-4o-mini-tts', label: 'GPT-4o mini TTS' },
		{ id: 'tts-1', label: 'TTS-1' }
	],
	defaultVoice: 'coral',
	voices: [
		{ id: 'coral', label: 'Coral' },
		{ id: 'nova', label: 'Nova' }
	]
};
const prov = (id: string, name: string, withSpeech: boolean): ProviderInfo => ({
	id,
	name,
	kind: 'openai',
	custom: false,
	keyRequired: true,
	defaultModel: 'm',
	models: [],
	structured: 'json_schema',
	vision: true,
	...(withSpeech ? { speech } : {})
});

function status(keys: string[], server: AiStatus['server'] = null): AiStatus {
	return {
		source: server ? 'server' : 'own',
		server,
		budget: null,
		secret: 'ok',
		provider: '',
		fake: false,
		key: null,
		active: null,
		models: [],
		available: true,
		reason: '',
		keys: keys.map((provider) => ({ provider, hint: '…1234', model: 'm', state: 'ok' as const, createdAt: '' })),
		usage: { callsLastHour: 0, limitPerHour: 30, inputTokens: 0, outputTokens: 0 }
	};
}

let ctx: TestContext;
beforeEach(() => {
	ctx = testContext();
	m.getAiProviders.mockResolvedValue({
		providers: [
			prov('anthropic', 'Anthropic', false),
			prov('openai', 'OpenAI', true),
			prov('gemini', 'Google Gemini', true)
		],
		canManageCustom: false,
		privateAllowed: false
	});
	m.getSpeechUsage.mockResolvedValue({ bytes: 3_200_000, clips: 12, capBytes: 200_000_000 });
	m.clearSpeech.mockResolvedValue(undefined);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

function setup(settings: Record<string, unknown>, keys: string[]) {
	m.getAiStatus.mockResolvedValue(status(keys));
	const onChange = vi.fn(async () => undefined);
	const view = render(AiVoiceSettings, { props: { settings, language: 'zh', onChange }, context: ctx.context });
	return { onChange, ...view };
}

describe('AiVoiceSettings', () => {
	it('is off by default; switching on chooses the first provider with voices the learner has a key for', async () => {
		const { onChange } = setup({}, ['anthropic', 'gemini']);
		const box = await screen.findByRole('checkbox', { name: 'Use an AI voice where there is no recording' });
		await waitFor(() => expect((box as HTMLInputElement).disabled).toBe(false));
		expect((box as HTMLInputElement).checked).toBe(false);
		expect(screen.queryByRole('combobox', { name: 'Provider' })).toBeNull();
		await fireEvent.click(box);
		expect(onChange).toHaveBeenCalledWith({ aiVoice: { enabled: true, provider: 'gemini' } });
	});

	it('says what is sent and kept, and offers provider, voice, model, speed and a sample', async () => {
		setup({ aiVoice: { enabled: true, provider: 'openai', voice: 'nova' } }, ['openai', 'gemini']);
		const providerBox = await screen.findByRole('combobox', { name: 'Provider' });
		expect((providerBox as HTMLSelectElement).value).toBe('openai');
		expect((screen.getByRole('combobox', { name: 'Voice' }) as HTMLSelectElement).value).toBe('nova');
		expect((screen.getByRole('combobox', { name: 'Model' }) as HTMLSelectElement).value).toBe('gpt-4o-mini-tts');
		expect((screen.getByRole('combobox', { name: 'Speed' }) as HTMLSelectElement).value).toBe('1');
		expect(screen.getByRole('button', { name: 'Listen' })).toBeTruthy();
		expect(screen.getByText(/Only the text to be spoken is sent to OpenAI/)).toBeTruthy();
		expect(screen.getByText(/up to 200 MB/)).toBeTruthy();
		expect(screen.getByText(/Made by AI/)).toBeTruthy();
		expect(
			await screen.findByText('AI audio stored on this server for your account: 3.2 MB of 200 MB')
		).toBeTruthy();
	});

	it('a new provider starts from its default model and voice', async () => {
		const { onChange } = setup({ aiVoice: { enabled: true, provider: 'openai', voice: 'nova' } }, [
			'openai',
			'gemini'
		]);
		const providerBox = await screen.findByRole('combobox', { name: 'Provider' });
		await fireEvent.change(providerBox, { target: { value: 'gemini' } });
		expect(onChange).toHaveBeenCalledWith({ aiVoice: { provider: 'gemini', model: '', voice: '' } });
	});

	it('without a key for a provider with voices the section is left out, with no hint or settings link', async () => {
		setup({}, ['anthropic']);
		await waitFor(() => expect(m.getAiProviders).toHaveBeenCalled());
		await waitFor(() => expect(m.getAiStatus).toHaveBeenCalled());
		await Promise.resolve();
		await Promise.resolve();
		expect(screen.queryByRole('checkbox', { name: 'Use an AI voice where there is no recording' })).toBeNull();
		expect(screen.queryByRole('link', { name: 'Open AI settings' })).toBeNull();
	});

	it('one switched on earlier stays shown without a provider with voices, so it can be switched off', async () => {
		const { onChange } = setup({ aiVoice: { enabled: true, provider: 'openai' } }, ['anthropic']);
		const box = await screen.findByRole('checkbox', { name: 'Use an AI voice where there is no recording' });
		expect((box as HTMLInputElement).disabled).toBe(false);
		await fireEvent.click(box);
		expect(onChange).toHaveBeenCalledWith({ aiVoice: { enabled: false } });
	});

	it('one switched on earlier stays shown when the groups deny AI (#319), so it can be switched off', async () => {
		m.getAiStatus.mockResolvedValue({ ...status([]), available: false, reason: 'permission_denied' });
		const onChange = vi.fn(async () => undefined);
		const settings = { aiVoice: { enabled: true, provider: 'openai' } };
		render(AiVoiceSettings, { props: { settings, language: 'zh', onChange }, context: ctx.context });
		const box = await screen.findByRole('checkbox', { name: 'Use an AI voice where there is no recording' });
		await fireEvent.click(box);
		expect(onChange).toHaveBeenCalledWith({ aiVoice: { enabled: false } });
	});

	it('follows a key added in Settings → AI on the same page', async () => {
		setup({}, ['anthropic']);
		await waitFor(() => expect(m.getAiStatus).toHaveBeenCalled());
		await Promise.resolve();
		await Promise.resolve();
		expect(screen.queryByRole('checkbox', { name: 'Use an AI voice where there is no recording' })).toBeNull();
		ctx.session.ai.set(status(['anthropic', 'openai']));
		expect(
			await screen.findByRole('checkbox', { name: 'Use an AI voice where there is no recording' })
		).toBeTruthy();
	});

	it('offers the provider of the server key when it can speak (#342), and no own key without aiOwnKey', async () => {
		ctx.session.permissions.set({ aiOwnKey: { allowed: false, reason: 'group' } });
		m.getAiStatus.mockResolvedValue(
			status(['gemini'], {
				provider: 'openai',
				name: 'OpenAI',
				model: 'm',
				vision: true,
				structured: 'json_schema',
				speech: true
			})
		);
		const onChange = vi.fn(async () => undefined);
		render(AiVoiceSettings, { props: { settings: {}, language: 'zh', onChange }, context: ctx.context });
		const box = await screen.findByRole('checkbox', { name: 'Use an AI voice where there is no recording' });
		await waitFor(() => expect((box as HTMLInputElement).disabled).toBe(false));
		await fireEvent.click(box);
		expect(onChange).toHaveBeenCalledWith({ aiVoice: { enabled: true, provider: 'openai' } });
	});

	it('on the server key no voice model is offered (#342)', async () => {
		ctx.session.permissions.set({ aiOwnKey: { allowed: false, reason: 'group' } });
		m.getAiStatus.mockResolvedValue(
			status([], {
				provider: 'openai',
				name: 'OpenAI',
				model: 'm',
				vision: true,
				structured: 'json_schema',
				speech: true
			})
		);
		render(AiVoiceSettings, {
			props: { settings: { aiVoice: { enabled: true, provider: 'openai' } }, language: 'zh', onChange: vi.fn() },
			context: ctx.context
		});
		expect(await screen.findByText(/default voice model/)).toBeTruthy();
		expect(screen.queryByRole('combobox', { name: 'Model' })).toBeNull();
		expect(screen.getByRole('combobox', { name: 'Voice' })).toBeTruthy();
		expect(screen.getByText(/with your administrator's key/)).toBeTruthy();
		expect(screen.getByText(/counts toward your monthly AI budget/)).toBeTruthy();
	});

	it('clears the AI audio and says so', async () => {
		setup({ aiVoice: { enabled: true, provider: 'openai' } }, ['openai']);
		const button = await screen.findByRole('button', { name: 'Clear AI audio' });
		m.getSpeechUsage.mockResolvedValue({ bytes: 0, clips: 0, capBytes: 200_000_000 });
		await fireEvent.click(button);
		expect(m.clearSpeech).toHaveBeenCalledOnce();
		await waitFor(() => expect(screen.getByRole('status').textContent).toBe('AI audio cleared.'));
		expect(screen.queryByRole('button', { name: 'Clear AI audio' })).toBeNull();
	});

	it('a failing sample shows the provider error', async () => {
		const { ApiError } = await import('#lib/api/client.ts');
		m.fetchSpeech.mockRejectedValue(new ApiError(422, JSON.stringify({ error: 'key_rejected', message: 'x' })));
		setup({ aiVoice: { enabled: true, provider: 'openai' } }, ['openai']);
		await fireEvent.click(await screen.findByRole('button', { name: 'Listen' }));
		expect((await screen.findByRole('alert')).textContent).toMatch(/rejected/i);
		expect(m.fetchSpeech).toHaveBeenCalledWith({
			text: '你好！很高兴认识你。',
			lang: 'zh',
			provider: 'openai',
			model: '',
			voice: ''
		});
	});
});
