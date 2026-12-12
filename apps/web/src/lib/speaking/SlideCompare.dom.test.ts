import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SlideCompare from './SlideCompare.svelte';
import type { Contour } from './contour';
import type { SlidePlayer } from './slidePlayer';
import { waveform } from './waveform';

const RATE = 8000;
const second = () => new Float32Array(RATE).map((_, i) => Math.sin(i / 5) * (i > RATE / 4 ? 0.6 : 0));
const line = (start: number): Contour => ({
	points: Array.from({ length: 50 }, (_, i) => ({
		time: start + i * 0.01,
		st: i < 25 ? i / 5 : 5 - (i - 25) / 5,
		level: 0
	})),
	medianHz: 200,
	start,
	end: start + 0.49
});

/** A 2D context that records what is drawn. */
function fakeContext() {
	const calls: string[] = [];
	const ctx: Record<string, unknown> = { calls };
	return new Proxy(ctx, {
		get(target, key: string) {
			if (key in target) return target[key];
			return (...args: unknown[]) => calls.push(`${key}(${args.length})`);
		},
		set(target, key: string, value) {
			target[key] = value;
			return true;
		}
	});
}

let contexts: ReturnType<typeof fakeContext>[] = [];
let reduced = true;

beforeEach(() => {
	contexts = [];
	reduced = true;
	vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockImplementation(function () {
		const c = fakeContext();
		contexts.push(c);
		return c as unknown as CanvasRenderingContext2D;
	} as unknown as typeof HTMLCanvasElement.prototype.getContext);
	vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(300);
	vi.stubGlobal('matchMedia', (q: string) => ({
		matches: reduced && q === '(prefers-reduced-motion: reduce)',
		addEventListener: () => undefined,
		removeEventListener: () => undefined
	}));
});

afterEach(() => {
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

function setup(player: SlidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() }) {
	const sources = { model: new Blob(['model']), take: new Blob(['take']) };
	render(SlideCompare, {
		model: { wave: waveform(second(), RATE), contour: line(0.25) },
		take: { wave: waveform(second(), RATE), contour: line(0.5) },
		suggested: 0.25,
		sources,
		player
	});
	return { player, sources };
}

const slider = () => screen.getByRole('slider', { name: 'Position of your recording' });
const view = () => screen.getByTestId('slide-compare');
const drawn = () => contexts.flatMap((c) => c.calls as string[]);
const playGroup = () => screen.getByRole('group', { name: 'Play' });

describe('SlideCompare (#492, the owner’s view: two voice-message waves)', () => {
	it('shows the model’s and the learner’s waves at once, one labelled row each with its length, drawn as rounded bars', async () => {
		setup();
		expect(screen.getByRole('group', { name: 'The model and your recording, side by side' })).not.toBeNull();
		expect(view().getAttribute('data-layout')).toBe('stacked');
		expect(screen.getByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
		// Labelled in words (never colour alone), each with its length: shown short, read out in full.
		expect(screen.getByText('Model', { selector: '.label' })).not.toBeNull();
		expect(screen.getByText('You', { selector: '.label' })).not.toBeNull();
		expect(screen.getAllByText('1.0 s')).toHaveLength(2);
		expect(screen.getAllByText('1.0 seconds')).toHaveLength(2);
		expect(slider().getAttribute('aria-valuetext')).toBe('Starts with the model');
		// The pitch lines are secondary: a switch, off by default.
		expect(screen.getByRole('switch', { name: 'Show pitch' }).getAttribute('aria-checked')).toBe('false');
		expect(screen.getByRole('switch', { name: 'Overlay' }).getAttribute('aria-checked')).toBe('false');
		await waitFor(() => expect(contexts.length).toBeGreaterThanOrEqual(2));
		expect(drawn()).toContain('roundRect(5)');
		expect(drawn()).toContain('fill(0)');
		// No lines at all: the bars are rounded rectangles; a pitch line (or a play head) would be drawn with lineTo.
		expect(drawn()).not.toContain('lineTo(2)');
	});

	it('Overlay draws both waves on one row (the model’s bars outlined, the take’s filled) that still slides', async () => {
		setup();
		await fireEvent.click(screen.getByRole('switch', { name: 'Overlay' }));
		expect(view().getAttribute('data-layout')).toBe('overlay');
		expect(screen.getByRole('switch', { name: 'Overlay' }).getAttribute('aria-checked')).toBe('true');
		expect(screen.queryByRole('img', { name: 'Sound wave of the model' })).toBeNull();
		// Both still named, as a legend over the one row.
		expect(screen.getByText('Model', { selector: '.label' })).not.toBeNull();
		expect(screen.getByText('You', { selector: '.label' })).not.toBeNull();
		contexts.forEach((c) => (c.calls as string[]).splice(0));
		await fireEvent.keyDown(slider(), { key: 'ArrowLeft' });
		expect(slider().getAttribute('aria-valuetext')).toBe('0.01 seconds earlier than the model');
		await waitFor(() => expect(drawn()).toContain('stroke(0)'));
		expect(drawn()).toContain('fill(0)');
		// Back to one row each: the take stays where it was slid.
		await fireEvent.click(screen.getByRole('switch', { name: 'Overlay' }));
		expect(view().getAttribute('data-layout')).toBe('stacked');
		expect(slider().getAttribute('aria-valuenow')).toBe('-10');
	});

	it('Show pitch draws the pitch lines over the bars', async () => {
		setup();
		await fireEvent.click(screen.getByRole('switch', { name: 'Show pitch' }));
		await waitFor(() => expect(drawn()).toContain('lineTo(2)'));
	});

	it('moves the take in 10 ms steps on the arrow keys, 100 ms on Page Up/Down, and says where it is', async () => {
		setup();
		await fireEvent.keyDown(slider(), { key: 'ArrowRight' });
		expect(slider().getAttribute('aria-valuenow')).toBe('10');
		expect(slider().getAttribute('aria-valuetext')).toBe('0.01 seconds later than the model');
		await fireEvent.keyDown(slider(), { key: 'PageDown' });
		expect(slider().getAttribute('aria-valuenow')).toBe('-90');
		expect(slider().getAttribute('aria-valuetext')).toBe('0.09 seconds earlier than the model');
		expect(screen.getByTestId('slide-where').textContent).toBe('0.09 seconds earlier than the model');
		// The range keeps the take on the fixed time line (-0.03…1.28 s here): a quarter of it stays drawn at either end.
		expect(slider().getAttribute('aria-valuemin')).toBe('-700');
		expect(slider().getAttribute('aria-valuemax')).toBe('950');
		await fireEvent.keyDown(slider(), { key: 'Home' });
		expect(slider().getAttribute('aria-valuenow')).toBe('-700');
		await fireEvent.keyDown(slider(), { key: 'End' });
		expect(slider().getAttribute('aria-valuenow')).toBe('950');
	});

	it('has three play buttons, the model, the take and both together, and plays both lined up from the slid offset', async () => {
		const { player, sources } = setup();
		const buttons = within(playGroup()).getAllByRole('button');
		expect(buttons.map((b) => b.textContent?.trim())).toEqual(['Model', 'Your recording', 'Both together']);
		await fireEvent.keyDown(slider(), { key: 'PageUp' });
		await fireEvent.click(screen.getByRole('button', { name: 'Both together' }));
		expect(player.play).toHaveBeenLastCalledWith(
			{
				parts: [
					{ track: 'model', delay: 0, from: 0, length: 1 },
					{ track: 'take', delay: 0.1, from: 0, length: 1 }
				],
				axisStart: 0,
				seconds: 1.1
			},
			sources
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Model' }));
		expect(vi.mocked(player.play).mock.lastCall?.[0].parts).toEqual([
			{ track: 'model', delay: 0, from: 0, length: 1 }
		]);
		await fireEvent.click(screen.getByRole('button', { name: 'Your recording' }));
		expect(vi.mocked(player.play).mock.lastCall?.[0].parts).toEqual([
			{ track: 'take', delay: 0, from: 0, length: 1 }
		]);
	});

	it('shows which one plays (pressed) and stops it when pressed again; with reduced motion the end still frees it', async () => {
		let active = true;
		const player: SlidePlayer = {
			play: vi.fn(async () => ({ startsAt: 0.05, now: () => 0, active: () => active })),
			stop: vi.fn(() => (active = false)),
			dispose: vi.fn()
		};
		setup(player);
		const both = screen.getByRole('button', { name: 'Both together' });
		await fireEvent.click(both);
		await waitFor(() => expect(both.getAttribute('aria-pressed')).toBe('true'));
		expect(screen.getByRole('button', { name: 'Model' }).getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(both);
		expect(player.stop).toHaveBeenCalled();
		expect(both.getAttribute('aria-pressed')).toBe('false');
		expect(player.play).toHaveBeenCalledTimes(1);
		// Played to its end (1 s and the lead): no longer pressed, though no play head moved.
		active = true;
		const model = screen.getByRole('button', { name: 'Model' });
		await fireEvent.click(model);
		await waitFor(() => expect(model.getAttribute('aria-pressed')).toBe('true'));
		await waitFor(() => expect(model.getAttribute('aria-pressed')).toBe('false'), { timeout: 2500 });
	});

	it('stops the play head when the audio clock stands still (iOS "interrupted")', async () => {
		reduced = false;
		let wall = 0;
		vi.spyOn(performance, 'now').mockImplementation(() => wall);
		let frames = 0;
		const raf = window.requestAnimationFrame.bind(window);
		vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => {
			frames++;
			return raf(cb);
		});
		setup({
			play: vi.fn(async () => ({ startsAt: 5, now: () => 5, active: () => true })),
			stop: vi.fn(),
			dispose: vi.fn()
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Model' }));
		await waitFor(() => expect(frames).toBeGreaterThan(2));
		wall = 5000;
		await new Promise((r) => setTimeout(r, 100));
		const settled = frames;
		await new Promise((r) => setTimeout(r, 100));
		expect(frames).toBe(settled);
		expect(screen.getByRole('button', { name: 'Model' }).getAttribute('aria-pressed')).toBe('false');
	});

	it('Align snaps to the engine’s match and announces it (at once with reduced motion)', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		expect(slider().getAttribute('aria-valuenow')).toBe('250');
		expect(screen.getByTestId('slide-status').textContent).toBe(
			'Lined up at the best match: 0.25 seconds later than the model'
		);
		// Said again after another Align: the words change invisibly so a screen reader reads them again.
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		expect(screen.getByTestId('slide-status').textContent?.trim()).toBe(
			'Lined up at the best match: 0.25 seconds later than the model'
		);
		expect(screen.getByTestId('slide-status').textContent).not.toBe(
			'Lined up at the best match: 0.25 seconds later than the model'
		);
	});

	it('Align glides there when motion is allowed', async () => {
		reduced = false;
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		await waitFor(() => expect(slider().getAttribute('aria-valuenow')).toBe('250'));
		await waitFor(() =>
			expect(screen.getByTestId('slide-status').textContent).toBe(
				'Lined up at the best match: 0.25 seconds later than the model'
			)
		);
	});

	it('slides the take when dragged sideways and announces where it ended', async () => {
		setup();
		const s = slider();
		await fireEvent.pointerDown(s, { pointerId: 1, clientX: 100, button: 0, pointerType: 'touch' });
		await fireEvent.pointerMove(s, { pointerId: 1, clientX: 130, pointerType: 'touch' });
		// The time line shown is 1.25 s (both clips at the match) and a little: 30 of 300 px is 0.13 s.
		expect(slider().getAttribute('aria-valuenow')).toBe('130');
		expect(screen.getByTestId('slide-status').textContent).toBe('');
		await fireEvent.pointerUp(s, { pointerId: 1, clientX: 130, pointerType: 'touch' });
		expect(screen.getByTestId('slide-status').textContent).toBe('0.13 seconds later than the model');
	});

	it('without a model wave shows the take’s alone: no slider, no Overlay, no Align, and only the take plays', async () => {
		const player: SlidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() };
		const sources = { model: null, take: new Blob(['take']) };
		render(SlideCompare, {
			model: null,
			take: { wave: waveform(second(), RATE), contour: line(0.5) },
			sources,
			player
		});
		expect(view().getAttribute('data-layout')).toBe('single');
		expect(screen.getByRole('group', { name: 'Sound wave of your recording' })).not.toBeNull();
		expect(screen.getByRole('img', { name: 'Sound wave of your recording' })).not.toBeNull();
		expect(screen.getByText('You', { selector: '.label' })).not.toBeNull();
		expect(screen.queryByText('Model', { selector: '.label' })).toBeNull();
		expect(screen.queryByRole('slider')).toBeNull();
		expect(screen.queryByRole('switch', { name: 'Overlay' })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Align' })).toBeNull();
		expect(screen.getByRole('switch', { name: 'Show pitch' })).not.toBeNull();
		expect(
			within(playGroup())
				.getAllByRole('button')
				.map((b) => b.textContent?.trim())
		).toEqual(['Your recording']);
		await fireEvent.click(screen.getByRole('button', { name: 'Your recording' }));
		expect(player.play).toHaveBeenLastCalledWith(
			{ parts: [{ track: 'take', delay: 0, from: 0, length: 1 }], axisStart: 0, seconds: 1 },
			sources
		);
		await waitFor(() => expect(drawn()).toContain('roundRect(5)'));
	});

	it('names the voice on a voice’s model row (#519), in both layouts; a clip’s row says only Model', async () => {
		const player: SlidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() };
		const sources = { model: new Blob(['wav']), take: new Blob(['take']) };
		const voice = () => ({ wave: waveform(second(), RATE), contour: line(0.25) });
		const { unmount } = render(SlideCompare, {
			model: voice(),
			modelSource: 'device',
			take: voice(),
			sources,
			player
		});
		expect(view().getAttribute('data-layout')).toBe('stacked');
		expect(screen.getByText('Model · device voice', { selector: '.label' })).not.toBeNull();
		expect(screen.getByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
		await fireEvent.click(screen.getByRole('switch', { name: 'Overlay' }));
		expect(screen.getByText('Model · device voice', { selector: '.label' })).not.toBeNull();
		unmount();
		render(SlideCompare, { model: voice(), modelSource: 'ai', take: voice(), sources, player });
		expect(screen.getByText('Model · AI voice', { selector: '.label' })).not.toBeNull();
		expect(
			within(playGroup())
				.getAllByRole('button')
				.map((b) => b.textContent?.trim())
		).toEqual(['Model', 'Your recording', 'Both together']);
	});
});
