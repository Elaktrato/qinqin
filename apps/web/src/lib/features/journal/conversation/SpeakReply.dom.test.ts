import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import SpeakReply from './SpeakReply.svelte';
import type { HearingCapabilities, Transcription } from '#lib/speaking/hearing.ts';
import type { MicrophoneState } from '#lib/speaking/microphone.ts';
import { fakeMicrophone, type FakeTake } from '#lib/testing/fakeMicrophone.ts';

// Talk out loud with the partner: the recogniser is named before anything is sent, Stop sends the take, and the text
// it wrote down goes to the message field; nothing shows where no provider can hear.

const caps: HearingCapabilities = {
	available: true,
	reason: '',
	provider: 'openai',
	providerName: 'OpenAI',
	model: 'gpt-transcribe',
	source: 'own'
};
const said: Transcription = {
	text: ' 我想去公园。 ',
	provider: 'openai',
	providerName: 'OpenAI',
	model: 'm',
	source: 'own'
};
const take: FakeTake = { samples: new Float32Array(16000), sampleRate: 16000 };

function setup(over: { caps?: HearingCapabilities; take?: FakeTake; transcribe?: ReturnType<typeof vi.fn> } = {}) {
	const onheard = vi.fn();
	const onstart = vi.fn();
	const transcribe = over.transcribe ?? vi.fn(async () => said);
	render(SpeakReply, {
		workspaceId: 7,
		onheard,
		onstart,
		capabilities: async () => over.caps ?? caps,
		transcribe: transcribe as never,
		microphone: (onState: (s: MicrophoneState) => void) => fakeMicrophone(over.take ?? take, onState)
	});
	return { onheard, onstart, transcribe };
}

describe('SpeakReply', () => {
	it('names the recogniser, records, and hands over what it wrote down', async () => {
		const { onheard, onstart, transcribe } = setup();
		const record = await screen.findByRole('button', { name: 'Speak your reply' });
		expect(screen.getByText(/OpenAI \(gpt-transcribe\) writes down what you say/)).not.toBeNull();
		expect(transcribe).not.toHaveBeenCalled();
		await fireEvent.click(record);
		expect(onstart).toHaveBeenCalledTimes(1);
		await fireEvent.click(await screen.findByRole('button', { name: 'Stop and write it down' }));
		await waitFor(() => expect(onheard).toHaveBeenCalledWith('我想去公园。'));
		expect(transcribe).toHaveBeenCalledWith(7, expect.objectContaining({ sampleRate: 16000 }), expect.anything());
		expect(screen.getByText('Written down in the message field. Check it, then send.')).not.toBeNull();
	});

	it('writes the take down by itself at the limit, never left listening', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		try {
			const { onheard, transcribe } = setup();
			await vi.waitFor(() => screen.getByRole('button', { name: 'Speak your reply' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Speak your reply' }));
			await vi.waitFor(() => screen.getByRole('button', { name: 'Stop and write it down' }));
			expect(transcribe).not.toHaveBeenCalled();
			await vi.advanceTimersByTimeAsync(58_000);
			await vi.waitFor(() => expect(onheard).toHaveBeenCalledWith('我想去公园。'));
			expect(transcribe).toHaveBeenCalledTimes(1);
			expect(screen.getByRole('button', { name: 'Speak your reply' })).not.toBeNull();
		} finally {
			vi.useRealTimers();
		}
	});

	it('says when nothing could be made out, and hands over nothing', async () => {
		const { onheard } = setup({ transcribe: vi.fn(async () => ({ ...said, text: '' })) });
		await fireEvent.click(await screen.findByRole('button', { name: 'Speak your reply' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Stop and write it down' }));
		expect(await screen.findByText(/No words could be made out/)).not.toBeNull();
		expect(onheard).not.toHaveBeenCalled();
	});

	it('says when the take was too short to send', async () => {
		const { onheard } = setup({ transcribe: vi.fn(async () => null) });
		await fireEvent.click(await screen.findByRole('button', { name: 'Speak your reply' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Stop and write it down' }));
		expect(await screen.findByText('That was too short to write down. Try again.')).not.toBeNull();
		expect(onheard).not.toHaveBeenCalled();
	});

	it('shows a refused microphone', async () => {
		setup({ take: { problem: 'denied' } });
		await fireEvent.click(await screen.findByRole('button', { name: 'Speak your reply' }));
		expect(await screen.findByText(/The microphone isn’t allowed/)).not.toBeNull();
	});

	it('waits while the browser asks for the microphone, and closes it when the page went away meanwhile', async () => {
		let grant!: () => void;
		const cancel = vi.fn();
		let state: MicrophoneState = { kind: 'idle' };
		render(SpeakReply, {
			workspaceId: 7,
			onheard: vi.fn(),
			capabilities: async () => caps,
			transcribe: vi.fn() as never,
			microphone: (onState: (s: MicrophoneState) => void) => ({
				get state() {
					return state;
				},
				start: () => {
					state = { kind: 'asking' };
					onState(state);
					return new Promise<void>((r) => {
						grant = () => {
							state = { kind: 'recording' };
							onState(state);
							r();
						};
					});
				},
				stop: vi.fn(),
				cancel
			})
		});
		await fireEvent.click(await screen.findByRole('button', { name: 'Speak your reply' }));
		expect((screen.getByRole('button', { name: 'Speak your reply' }) as HTMLButtonElement).disabled).toBe(true);
		cleanup();
		const atLeave = cancel.mock.calls.length;
		grant();
		// Once more after the grant: the recorder the late answer started is closed too.
		await waitFor(() => expect(cancel.mock.calls.length).toBe(atLeave + 1));
	});

	it('shows nothing where no provider can hear', async () => {
		setup({ caps: { ...caps, available: false, reason: 'no_hearing' } });
		await Promise.resolve();
		await Promise.resolve();
		expect(screen.queryByRole('button', { name: 'Speak your reply' })).toBeNull();
	});
});
