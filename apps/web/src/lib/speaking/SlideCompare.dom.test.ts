import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SlideCompare from './SlideCompare.svelte';
import type { Contour } from './contour';
import type { SlidePlayer } from './slidePlayer';
import { waveform } from './waveform';

const RATE = 8000;
const second = () => new Float32Array(RATE).map((_, i) => Math.sin(i / 5) * (i > RATE / 4 ? 0.6 : 0));
const line = (start: number): Contour => ({
	points: Array.from({ length: 50 }, (_, i) => ({ time: start + i * 0.01, st: i < 25 ? i / 5 : 5 - (i - 25) / 5, level: 0 })),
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

function setup() {
	const player: SlidePlayer = { play: vi.fn(async () => null), stop: vi.fn(), dispose: vi.fn() };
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

describe('SlideCompare (#492)', () => {
	it('is collapsed until opened, then shows both labelled tracks and draws them', async () => {
		setup();
		const open = screen.getByRole('button', { name: 'Compare the sound waves' });
		expect(open.getAttribute('aria-expanded')).toBe('false');
		expect(screen.queryByRole('slider')).toBeNull();
		await fireEvent.click(open);
		expect(open.getAttribute('aria-expanded')).toBe('true');
		expect(screen.getByRole('group', { name: 'The model and your recording, side by side' })).not.toBeNull();
		expect(screen.getByRole('img', { name: 'Sound wave of the model' })).not.toBeNull();
		expect(screen.getByText('Model')).not.toBeNull();
		expect(screen.getByText('Your recording')).not.toBeNull();
		expect(slider().getAttribute('aria-valuetext')).toBe('Starts with the model');
		expect(screen.getByRole('switch', { name: 'Pitch lines' }).getAttribute('aria-checked')).toBe('true');
		// Both tracks were drawn: a wave (fill for the take, stroke for the model) and the pitch lines.
		await waitFor(() => expect(contexts.length).toBeGreaterThanOrEqual(2));
		const all = contexts.flatMap((c) => c.calls as string[]);
		expect(all).toContain('fill(0)');
		expect(all).toContain('setLineDash(1)');
	});

	it('moves the take in 10 ms steps on the arrow keys, 100 ms on Page Up/Down, and says where it is', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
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
		const player: SlidePlayer = {
			play: vi.fn(async () => ({ startsAt: 5, now: () => 5, active: () => true })),
			stop: vi.fn(),
			dispose: vi.fn()
		};
		render(SlideCompare, {
			model: { wave: waveform(second(), RATE), contour: line(0.25) },
			take: { wave: waveform(second(), RATE), contour: line(0.5) },
			suggested: 0.25,
			sources: { model: new Blob(['m']), take: new Blob(['t']) },
			player
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		await waitFor(() => expect(frames).toBeGreaterThan(2));
		wall = 5000;
		await new Promise((r) => setTimeout(r, 100));
		const settled = frames;
		await new Promise((r) => setTimeout(r, 100));
		expect(frames).toBe(settled);
	});

	it('Align snaps to the engine’s match and announces it (at once with reduced motion)', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		expect(slider().getAttribute('aria-valuenow')).toBe('250');
		expect(screen.getByTestId('slide-status').textContent).toBe('Lined up at the best match: 0.25 seconds later than the model');
		// Said again after another Align: the words change invisibly so a screen reader reads them again.
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		expect(screen.getByTestId('slide-status').textContent?.trim()).toBe('Lined up at the best match: 0.25 seconds later than the model');
		expect(screen.getByTestId('slide-status').textContent).not.toBe('Lined up at the best match: 0.25 seconds later than the model');
	});

	it('Align glides there when motion is allowed', async () => {
		reduced = false;
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Align' }));
		await waitFor(() => expect(slider().getAttribute('aria-valuenow')).toBe('250'));
		await waitFor(() => expect(screen.getByTestId('slide-status').textContent).toBe('Lined up at the best match: 0.25 seconds later than the model'));
	});

	it('slides the take when dragged sideways and announces where it ended', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		const s = slider();
		await fireEvent.pointerDown(s, { pointerId: 1, clientX: 100, button: 0, pointerType: 'touch' });
		await fireEvent.pointerMove(s, { pointerId: 1, clientX: 130, pointerType: 'touch' });
		// The time line shown is 1.25 s (both clips at the match) and a little: 30 of 300 px is 0.13 s.
		expect(slider().getAttribute('aria-valuenow')).toBe('130');
		expect(screen.getByTestId('slide-status').textContent).toBe('');
		await fireEvent.pointerUp(s, { pointerId: 1, clientX: 130, pointerType: 'touch' });
		expect(screen.getByTestId('slide-status').textContent).toBe('0.13 seconds later than the model');
	});

	it('plays the model, the take, or both lined up from the model’s start', async () => {
		const { player, sources } = setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		await fireEvent.keyDown(slider(), { key: 'PageUp' });
		await fireEvent.click(screen.getByRole('button', { name: 'Play both together' }));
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
		await fireEvent.click(screen.getByRole('button', { name: 'Play the model' }));
		expect(vi.mocked(player.play).mock.lastCall?.[0].parts).toEqual([{ track: 'model', delay: 0, from: 0, length: 1 }]);
		await fireEvent.click(screen.getByRole('button', { name: 'Play your recording' }));
		expect(vi.mocked(player.play).mock.lastCall?.[0].parts).toEqual([{ track: 'take', delay: 0, from: 0, length: 1 }]);
		// Closing the view stops the sound.
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		expect(player.stop).toHaveBeenCalled();
	});

	it('Pitch on top draws both pitch lines on one track that still slides', async () => {
		setup();
		await fireEvent.click(screen.getByRole('button', { name: 'Compare the sound waves' }));
		await fireEvent.click(screen.getByRole('tab', { name: 'Pitch on top' }));
		expect(screen.queryByRole('img', { name: 'Sound wave of the model' })).toBeNull();
		expect(screen.queryByRole('switch', { name: 'Pitch lines' })).toBeNull();
		await fireEvent.keyDown(slider(), { key: 'ArrowLeft' });
		expect(slider().getAttribute('aria-valuetext')).toBe('0.01 seconds earlier than the model');
		await fireEvent.click(screen.getByRole('tab', { name: 'Waves' }));
		expect(slider().getAttribute('aria-valuenow')).toBe('-10');
	});
});
