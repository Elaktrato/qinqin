import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SpeakPanel from './SpeakPanel.svelte';
import { createAnalyser } from './worker';
import type { MicrophoneState } from './microphone';
import { fakeMicrophone, type FakeTake } from '#lib/testing/fakeMicrophone.ts';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

// Say it with the server's natural voice as the model (plan 2026-12-09-kokoro-speech-pack.md, task E1, review focus
// 6): the row names the natural voice, the privacy line says the text goes to the learner's own server, and a clip
// of NaN or silence never shows as a flat model wave.

const RATE = 16000;
const fall = (s: number) =>
	tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, 4 - (8 * t) / s), amplitude: 0.5 });
const level = (s: number) => tone({ sampleRate: RATE, seconds: s, f0: () => hz(200, 4), amplitude: 0.5 });
const word = (second: Float32Array) =>
	concat(silence(RATE, 0.1), fall(0.3), silence(RATE, 0.07), second, silence(RATE, 0.1));

function setup(take: FakeTake, extra: Record<string, unknown> = {}) {
	render(SpeakPanel, {
		written: '故乡',
		language: 'zh',
		readings: [{ type: 'pinyin', value: 'gù xiāng' }],
		model: 'voice',
		onPlayModel: vi.fn(),
		onTake: vi.fn(),
		playTake: vi.fn(),
		analyser: createAnalyser({ makeWorker: () => null }),
		microphone: (onState: (s: MicrophoneState) => void) => fakeMicrophone(take, onState),
		...extra
	});
}

async function recordOnce(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
}

describe('SpeakPanel with the natural voice as the model', () => {
	beforeEach(() => {
		vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
	});
	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('both waves; the model’s row says natural voice and the privacy line says where the voice is made', async () => {
		const model = word(level(0.3));
		const loadModel = vi.fn(async () => ({
			blob: new Blob(['RIFF'], { type: 'audio/wav' }),
			source: 'natural' as const
		}));
		const decode = vi.fn(async () => ({ samples: model.slice(), sampleRate: RATE }));
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { loadModel, decode });
		expect(screen.queryByTestId('speak-privacy-natural')).toBeNull();
		await recordOnce();
		expect(await screen.findByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
		expect(screen.getByText('Model · natural voice', { selector: '.label' })).not.toBeNull();
		expect(screen.queryByTestId('speak-wave-note')).toBeNull();
		expect(screen.getByTestId('speak-privacy-natural').textContent).toBe(
			'The model’s natural voice is made on your own server from the text, never from your recording.'
		);
		expect(loadModel).toHaveBeenCalledTimes(1);
	});

	it('a silent clip: the take’s wave alone with the note, no flat model wave', async () => {
		const loadModel = vi.fn(async () => ({
			blob: new Blob(['RIFF'], { type: 'audio/wav' }),
			source: 'natural' as const
		}));
		const decode = vi.fn(async () => ({ samples: new Float32Array(RATE), sampleRate: RATE }));
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { loadModel, decode });
		await recordOnce();
		await screen.findByRole('img', { name: 'Sound wave of your recording' });
		expect(screen.queryByRole('img', { name: 'Sound wave of the model' })).toBeNull();
		expect(screen.getByTestId('slide-compare').getAttribute('data-layout')).toBe('single');
		expect(screen.getByTestId('speak-wave-note')).not.toBeNull();
		expect(screen.queryByTestId('speak-privacy-natural')).toBeNull();
	});

	it('a clip of NaN: no flat model wave either', async () => {
		const loadModel = vi.fn(async () => ({
			blob: new Blob(['RIFF'], { type: 'audio/wav' }),
			source: 'natural' as const
		}));
		const decode = vi.fn(async () => ({ samples: new Float32Array(RATE).fill(Number.NaN), sampleRate: RATE }));
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { loadModel, decode });
		await recordOnce();
		await screen.findByRole('img', { name: 'Sound wave of your recording' });
		expect(screen.queryByRole('img', { name: 'Sound wave of the model' })).toBeNull();
		expect(screen.getByTestId('speak-wave-note')).not.toBeNull();
	});
});
