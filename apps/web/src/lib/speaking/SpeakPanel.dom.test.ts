import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SpeakPanel from './SpeakPanel.svelte';
import { createAnalyser } from './worker';
import type { MicrophoneState } from './microphone';
import { fakeMicrophone, type FakeTake } from '#lib/testing/fakeMicrophone.ts';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;
// gù (4th tone, falling) then xiāng (1st tone, level high), as the mandarin tests say them.
const fall = (s: number) =>
	tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, 4 - (8 * t) / s), amplitude: 0.5 });
const level = (s: number) => tone({ sampleRate: RATE, seconds: s, f0: () => hz(200, 4), amplitude: 0.5 });
const dip = (s: number) =>
	tone({
		sampleRate: RATE,
		seconds: s,
		f0: (t) => hz(200, t < s / 2 ? -2 - (4 * t) / s : -4 + (12 * (t - s / 2)) / s),
		amplitude: 0.5
	});
const word = (second: Float32Array) =>
	concat(silence(RATE, 0.1), fall(0.3), silence(RATE, 0.07), second, silence(RATE, 0.1));

function setup(take: FakeTake, extra: Record<string, unknown> = {}) {
	const onTake = vi.fn();
	const onPlayModel = vi.fn();
	const playTake = vi.fn();
	const mics: unknown[] = [];
	render(SpeakPanel, {
		written: '故乡',
		language: 'zh',
		readings: [{ type: 'pinyin', value: 'gù xiāng' }],
		model: 'voice',
		onPlayModel,
		onTake,
		playTake,
		analyser: createAnalyser({ makeWorker: () => null }),
		microphone: (onState: (s: MicrophoneState) => void) => {
			const m = fakeMicrophone(take, onState);
			mics.push(m);
			return m;
		},
		...extra
	});
	return { onTake, onPlayModel, playTake, mics };
}

describe('SpeakPanel (#136, CardSpeaking)', () => {
	// jsdom draws no canvas: the waves (#492) skip their drawing.
	beforeEach(() => {
		vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
	});
	afterEach(() => {
		vi.restoreAllMocks();
	});

	it('names its three round buttons, plays the model and says how to go about it, before asking for anything', async () => {
		const { onPlayModel, mics } = setup({ samples: word(level(0.3)), sampleRate: RATE });
		expect(screen.getByRole('group', { name: 'Say it and compare' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(onPlayModel).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('button', { name: 'Record' })).not.toBeNull();
		expect((screen.getByRole('button', { name: 'Play your recording' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByTestId('speak-advice').textContent).toBe('Listen, say it, then grade yourself.');
		expect(
			screen.getByText(
				'Your recording stays on this device unless you check whether it was understood, and is gone when you leave the card.'
			)
		).not.toBeNull();
		// The microphone is made (and asked) only on the first Record.
		expect(mics).toHaveLength(0);
	});

	it('records with a visible state, plays the take back, draws the learner’s wave and judges the tones', async () => {
		const { onTake, playTake, mics } = setup({ samples: word(level(0.3)), sampleRate: RATE });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		expect(mics).toHaveLength(1);
		expect(screen.getByTestId('speak-status').textContent).toContain('Recording… Tap Stop when you’ve said it.');
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		expect(onTake).toHaveBeenCalledTimes(1);
		expect(onTake.mock.calls[0][0]).toBeInstanceOf(Blob);
		await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toBe('The tones sound right.'));
		// The device voice cannot be decoded: the learner's wave alone, and why.
		expect(screen.getByRole('img', { name: 'Sound wave of your recording' })).not.toBeNull();
		expect(screen.queryByRole('img', { name: /^Pitch/ })).toBeNull();
		expect(screen.getByTestId('speak-wave-note').textContent?.trim()).toBe(
			'Comparing the waves needs a recorded model. The voice that reads it out here can’t be shown as a wave.'
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Play your recording' }));
		expect(playTake).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('button', { name: 'Record again' })).not.toBeNull();
	});

	it("names the first tone heard wrong, with what it sounded like (on Strict, #213's thresholds)", async () => {
		setup({ samples: word(dip(0.4)), sampleRate: RATE }, { strictness: 'strict' });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() =>
			expect(screen.getByTestId('speak-advice').textContent).toMatch(
				/^xiāng: that sounded like tone [234], not tone 1\.$/
			)
		);
	});

	it('compares with a model clip: both waves at once, no pitch chart, Overlay kept for the next take', async () => {
		const model = word(level(0.3));
		const decode = vi.fn(async () => ({ samples: model.slice(), sampleRate: RATE }));
		const loadModel = vi.fn(async () => ({ blob: new Blob(['clip']), source: 'clip' as const }));
		const slidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() };
		const { playTake } = setup(
			{ samples: word(level(0.3)), sampleRate: RATE },
			{ model: 'clip', loadModel, decode, slidePlayer }
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		// The waves (#492) show straight away, not behind a button; the pitch lines are only a switch.
		expect(await screen.findByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
		expect(screen.getByRole('slider', { name: 'Position of your recording' })).not.toBeNull();
		expect(screen.queryByRole('img', { name: /^Pitch/ })).toBeNull();
		expect(screen.getByRole('switch', { name: 'Show pitch' }).getAttribute('aria-checked')).toBe('false');
		expect(screen.queryByTestId('speak-wave-note')).toBeNull();
		expect(loadModel).toHaveBeenCalledTimes(1);
		// A clip's row says only Model.
		expect(screen.getByText('Model', { selector: '.label' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Both together' }));
		expect(slidePlayer.play).toHaveBeenCalledTimes(1);
		// A round button plays alone: the waves' playback stops first.
		slidePlayer.stop.mockClear();
		await fireEvent.click(screen.getByRole('button', { name: 'Play your recording' }));
		expect(slidePlayer.stop).toHaveBeenCalled();
		expect(playTake).toHaveBeenCalledTimes(1);
		await fireEvent.click(screen.getByRole('switch', { name: 'Overlay' }));
		slidePlayer.stop.mockClear();
		// A new recording silences the speaker first, so the playback does not bleed into the take.
		await fireEvent.click(screen.getByRole('button', { name: 'Record again' }));
		expect(slidePlayer.stop).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() => expect(screen.getByRole('slider', { name: 'Position of your recording' })).not.toBeNull());
		expect(screen.getByRole('switch', { name: 'Overlay' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.getByTestId('slide-compare').getAttribute('data-layout')).toBe('overlay');
		expect(loadModel).toHaveBeenCalledTimes(1);
	});

	describe('a voice as the model’s wave (#519)', () => {
		const model = word(level(0.3));
		const decode = vi.fn(async () => ({ samples: model.slice(), sampleRate: RATE }));

		it('the AI voice’s clip: both waves, the model’s row names the voice, and they compare', async () => {
			const loadModel = vi.fn(async () => ({
				blob: new Blob(['ai'], { type: 'audio/mpeg' }),
				source: 'ai' as const
			}));
			setup({ samples: word(level(0.3)), sampleRate: RATE }, { model: 'voice', loadModel, decode });
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			expect(await screen.findByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
			expect(screen.getByTestId('slide-compare').getAttribute('data-layout')).toBe('stacked');
			expect(screen.getByText('Model · AI voice', { selector: '.label' })).not.toBeNull();
			expect(screen.getByRole('slider', { name: 'Position of your recording' })).not.toBeNull();
			expect(screen.queryByTestId('speak-wave-note')).toBeNull();
			expect(loadModel).toHaveBeenCalledTimes(1);
			// Tones are still judged; the waves are there to compare too.
			await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toBe('The tones sound right.'));
		});

		it('the device voice spoken into a file in the Android app: both waves, named as the device voice', async () => {
			const loadModel = vi.fn(async () => ({
				blob: new Blob(['RIFF'], { type: 'audio/wav' }),
				source: 'device' as const
			}));
			setup({ samples: word(level(0.3)), sampleRate: RATE }, { model: 'voice', loadModel, decode });
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			expect(await screen.findByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
			expect(screen.getByText('Model · device voice', { selector: '.label' })).not.toBeNull();
			expect(screen.getByRole('button', { name: 'Both together' })).not.toBeNull();
			expect(screen.queryByTestId('speak-wave-note')).toBeNull();
		});

		it('a voice whose audio could not be had after all: the take’s wave alone, with the note', async () => {
			setup(
				{ samples: word(level(0.3)), sampleRate: RATE },
				{ model: 'voice', loadModel: async () => null, decode }
			);
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			await screen.findByRole('img', { name: 'Sound wave of your recording' });
			expect(screen.getByTestId('slide-compare').getAttribute('data-layout')).toBe('single');
			expect(screen.getByTestId('speak-wave-note').textContent?.trim()).toBe(
				'Comparing the waves needs a recorded model. The voice that reads it out here can’t be shown as a wave.'
			);
		});
	});

	it('the browser’s device voice (no model audio can be had: no loader) shows the take’s wave alone and says why', async () => {
		setup({ samples: word(level(0.3)), sampleRate: RATE });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await screen.findByRole('img', { name: 'Sound wave of your recording' });
		expect(screen.getByTestId('slide-compare').getAttribute('data-layout')).toBe('single');
		expect(screen.queryByRole('slider')).toBeNull();
		expect(screen.queryByRole('switch', { name: 'Overlay' })).toBeNull();
		expect(screen.getByTestId('speak-wave-note').textContent?.trim()).toBe(
			'Comparing the waves needs a recorded model. The voice that reads it out here can’t be shown as a wave.'
		);
	});

	it('says so when the word’s recording cannot be decoded, and still shows the take’s wave', async () => {
		const decode = vi.fn(async (blob: Blob) => {
			if ((await blob.text()) === 'clip') throw new Error('undecodable');
			return { samples: word(level(0.3)), sampleRate: RATE };
		});
		setup(
			{ samples: word(level(0.3)), sampleRate: RATE },
			{ model: 'clip', loadModel: async () => ({ blob: new Blob(['clip']), source: 'clip' }), decode }
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await screen.findByRole('img', { name: 'Sound wave of your recording' });
		expect(screen.getByTestId('speak-wave-note').textContent?.trim()).toBe(
			'The word’s recording couldn’t be read, so only your wave is shown.'
		);
	});

	it('shows a refused microphone as a state and stays usable', async () => {
		setup({ problem: 'denied' });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		expect(screen.getByTestId('speak-status').textContent).toContain('The microphone isn’t allowed.');
		expect(screen.getByTestId('speak-status').getAttribute('data-state')).toBe('problem');
		expect((screen.getByRole('button', { name: 'Record' }) as HTMLButtonElement).disabled).toBe(false);
	});

	it('without a model says so, and still records', async () => {
		const { onTake } = setup({ samples: word(level(0.3)), sampleRate: RATE }, { model: 'none' });
		expect((screen.getByRole('button', { name: 'Play the model' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByTestId('speak-no-model').textContent).toBe(
			'There’s no model to listen to on this device. Say it from the reading.'
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		expect(onTake).toHaveBeenCalledTimes(1);
		// The take's wave; the note above already says there is no model, so the waves add none of their own.
		await screen.findByRole('img', { name: 'Sound wave of your recording' });
		expect(screen.queryByTestId('speak-wave-note')).toBeNull();
	});

	it('offers the first kept try and says takes are kept', async () => {
		const { playTake } = setup(
			{ samples: word(level(0.3)), sampleRate: RATE },
			{ kept: true, earlier: { blob: new Blob(['old']), at: '2026-11-03T10:00:00Z' } }
		);
		expect(
			screen.getByText(
				'Your recordings are kept on this device only; a check whether it was understood sends one take and keeps nothing. Delete them in Settings.'
			)
		).not.toBeNull();
		const earlier = screen.getByTestId('speak-earlier');
		expect(earlier.textContent).toMatch(/^\s*Play your first try \(.*2026.*\)\s*$/);
		await fireEvent.click(earlier);
		expect(playTake).toHaveBeenCalledTimes(1);
	});
	describe('How strict (#136 part 2)', () => {
		// mā (1st tone) said with a rise of 4 semitones: a 2nd tone, but only just past #213's threshold.
		const rise = tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, (4 * t) / 0.3), amplitude: 0.5 });
		const take = { samples: concat(silence(RATE, 0.1), rise, silence(RATE, 0.1)), sampleRate: RATE };
		const ma = { written: '妈', readings: [{ type: 'pinyin', value: 'mā' }] };

		it('names a mistake that is only just clear on Strict', async () => {
			setup(take, { ...ma, strictness: 'strict' });
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			await waitFor(() =>
				expect(screen.getByTestId('speak-advice').textContent).toBe('mā: that sounded like tone 2, not tone 1.')
			);
		});

		it('leaves it unnamed on Normal, the default: hard to tell', async () => {
			setup(take, ma);
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			await waitFor(() =>
				expect(screen.getByTestId('speak-advice').textContent).toBe(
					'Hard to tell from this take. Listen and compare.'
				)
			);
		});
	});

	it('as free practice says the take is gone when it closes', () => {
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { practice: true, model: 'none' });
		expect(
			screen.getByText(
				'Your recording stays on this device unless you check whether it was understood, and is gone when you close this.'
			)
		).not.toBeNull();
		// No grade outside a card: the advice does not ask for one.
		expect(screen.getByTestId('speak-advice').textContent).toBe('Listen, then say it.');
		expect(screen.getByTestId('speak-no-model').textContent).toBe(
			'There’s no model to listen to on this device. Say it as you read it.'
		);
	});
});
