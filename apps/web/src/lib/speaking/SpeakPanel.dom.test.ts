import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { describe, expect, it, onTestFinished, vi } from 'vitest';
import SpeakPanel from './SpeakPanel.svelte';
import { createAnalyser } from './worker';
import type { MicrophoneState } from './microphone';
import { fakeMicrophone, type FakeTake } from '#lib/testing/fakeMicrophone.ts';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;
// gù (4th tone, falling) then xiāng (1st tone, level high), as the mandarin tests say them.
const fall = (s: number) => tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => hz(200, 4 - (8 * t) / s), amplitude: 0.5 });
const level = (s: number) => tone({ sampleRate: RATE, seconds: s, f0: () => hz(200, 4), amplitude: 0.5 });
const dip = (s: number) => tone({ sampleRate: RATE, seconds: s, f0: (t) => hz(200, t < s / 2 ? -2 - (4 * t) / s : -4 + (12 * (t - s / 2)) / s), amplitude: 0.5 });
const word = (second: Float32Array) => concat(silence(RATE, 0.1), fall(0.3), silence(RATE, 0.07), second, silence(RATE, 0.1));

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
	it('names its three round buttons, plays the model and says how to go about it, before asking for anything', async () => {
		const { onPlayModel, mics } = setup({ samples: word(level(0.3)), sampleRate: RATE });
		expect(screen.getByRole('group', { name: 'Say it and compare' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(onPlayModel).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('button', { name: 'Record' })).not.toBeNull();
		expect((screen.getByRole('button', { name: 'Play your recording' }) as HTMLButtonElement).disabled).toBe(true);
		expect(screen.getByTestId('speak-advice').textContent).toBe('Listen, say it, then grade yourself.');
		expect(screen.getByText('Your recording stays on this device and is gone when you leave the card.')).not.toBeNull();
		// The microphone is made (and asked) only on the first Record.
		expect(mics).toHaveLength(0);
	});

	it('records with a visible state, plays the take back, draws the learner’s line and judges the tones', async () => {
		const { onTake, playTake, mics } = setup({ samples: word(level(0.3)), sampleRate: RATE });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		expect(mics).toHaveLength(1);
		expect(screen.getByTestId('speak-status').textContent).toContain('Recording… Tap Stop when you’ve said it.');
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		expect(onTake).toHaveBeenCalledTimes(1);
		expect(onTake.mock.calls[0][0]).toBeInstanceOf(Blob);
		await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toBe('The tones sound right.'));
		// The device voice cannot be measured: the learner's line alone.
		expect(screen.getByRole('img', { name: 'Pitch of your recording' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Play your recording' }));
		expect(playTake).toHaveBeenCalledTimes(1);
		expect(screen.getByRole('button', { name: 'Record again' })).not.toBeNull();
	});

	it('names the first tone heard wrong, with what it sounded like (on Strict, #213\'s thresholds)', async () => {
		setup({ samples: word(dip(0.4)), sampleRate: RATE }, { strictness: 'strict' });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toMatch(/^xiāng: that sounded like tone [234], not tone 1\.$/));
	});

	it('compares with a model clip: both lines', async () => {
		// jsdom draws no canvas: the side-by-side view skips its drawing.
		const canvas = vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
		onTestFinished(() => canvas.mockRestore());
		const model = word(level(0.3));
		const decode = vi.fn(async () => ({ samples: model.slice(), sampleRate: RATE }));
		const loadModel = vi.fn(async () => new Blob(['clip']));
		const slidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() };
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { model: 'clip', loadModel, decode, slidePlayer });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		expect(await screen.findByRole('img', { name: 'Pitch of the model and of your recording' })).not.toBeNull();
		expect(loadModel).toHaveBeenCalledTimes(1);
		// The side-by-side waves (#492) are offered, collapsed; opened, they stay open for the next take.
		const open = screen.getByRole('button', { name: 'Compare the sound waves' });
		expect(open.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(open);
		expect(screen.getByRole('slider', { name: 'Position of your recording' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('button', { name: 'Play both together' }));
		expect(slidePlayer.play).toHaveBeenCalledTimes(1);
		slidePlayer.stop.mockClear();
		// A new recording silences the speaker first, so the playback does not bleed into the take.
		await fireEvent.click(screen.getByRole('button', { name: 'Record again' }));
		expect(slidePlayer.stop).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await waitFor(() => expect(screen.getByRole('slider', { name: 'Position of your recording' })).not.toBeNull());
		expect(loadModel).toHaveBeenCalledTimes(1);
	});

	it('offers no side-by-side waves without a model clip (a device voice cannot be drawn)', async () => {
		setup({ samples: word(level(0.3)), sampleRate: RATE });
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		await screen.findByRole('img', { name: 'Pitch of your recording' });
		expect(screen.queryByRole('button', { name: 'Compare the sound waves' })).toBeNull();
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
		expect(screen.getByTestId('speak-no-model').textContent).toBe('There’s no model to listen to on this device. Say it from the reading.');
		await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
		expect(onTake).toHaveBeenCalledTimes(1);
	});

	it('offers the first kept try and says takes are kept', async () => {
		const { playTake } = setup({ samples: word(level(0.3)), sampleRate: RATE }, { kept: true, earlier: { blob: new Blob(['old']), at: '2026-11-03T10:00:00Z' } });
		expect(screen.getByText('Your recordings are kept on this device only. Delete them in Settings.')).not.toBeNull();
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
			await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toBe('mā: that sounded like tone 2, not tone 1.'));
		});

		it('leaves it unnamed on Normal, the default: hard to tell', async () => {
			setup(take, ma);
			await fireEvent.click(screen.getByRole('button', { name: 'Record' }));
			await fireEvent.click(screen.getByRole('button', { name: 'Stop recording' }));
			await waitFor(() => expect(screen.getByTestId('speak-advice').textContent).toBe('Hard to tell from this take. Listen and compare.'));
		});
	});

	it('as free practice says the take is gone when it closes', () => {
		setup({ samples: word(level(0.3)), sampleRate: RATE }, { practice: true, model: 'none' });
		expect(screen.getByText('Your recording stays on this device and is gone when you close this.')).not.toBeNull();
		// No grade outside a card: the advice does not ask for one.
		expect(screen.getByTestId('speak-advice').textContent).toBe('Listen, then say it.');
		expect(screen.getByTestId('speak-no-model').textContent).toBe('There’s no model to listen to on this device. Say it as you read it.');
	});
});
