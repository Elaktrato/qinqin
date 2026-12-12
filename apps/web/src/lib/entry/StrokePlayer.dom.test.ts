import { testContext, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const writer = {
	animateCharacter: vi.fn(() => Promise.resolve()),
	animateStroke: vi.fn((_stroke: number) => Promise.resolve()),
	loopCharacterAnimation: vi.fn(() => Promise.resolve()),
	showCharacter: vi.fn(() => Promise.resolve()),
	hideCharacter: vi.fn((_options?: { duration?: number }) => Promise.resolve()),
	pauseAnimation: vi.fn(() => Promise.resolve())
};
vi.mock('hanzi-writer', () => ({ default: { create: vi.fn(() => writer) } }));
vi.mock('#lib/writing/strokeData.ts', () => ({ fetchStrokeData: vi.fn() }));

import HanziWriter from 'hanzi-writer';
import { fetchStrokeData } from '#lib/writing/strokeData.ts';
import StrokePlayer from './StrokePlayer.svelte';

let ctx: TestContext = testContext();
beforeEach(() => {
	ctx = testContext();
});

const fetchMock = vi.mocked(fetchStrokeData);
const data = { strokes: Array.from({ length: 13 }, () => ({})) };

function deferred<T = void>() {
	let resolve!: (v: T) => void;
	const promise = new Promise<T>((res) => {
		resolve = res;
	});
	return { promise, resolve };
}

beforeEach(() => {
	// reset (not just clear): a test's queued returnValueOnce must not leak here.
	for (const fn of Object.values(writer)) fn.mockReset();
	writer.animateStroke.mockImplementation(() => Promise.resolve());
	vi.mocked(HanziWriter.create).mockReset();
	vi.mocked(HanziWriter.create).mockImplementation(() => writer as never);
});
afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('StrokePlayer', () => {
	it('shows a quiet loading placeholder while the data loads', async () => {
		fetchMock.mockReturnValue(new Promise(() => {}));
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		expect(await screen.findByText('Loading stroke order…')).toBeTruthy();
	});

	it('holds the progress line in place while loading, so nothing below jumps when it is filled (#18)', async () => {
		const load = deferred<{ kind: 'ok'; data: typeof data }>();
		fetchMock.mockReturnValue(load.promise);
		const { container } = render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		await screen.findByText('Loading stroke order…');
		const held = container.querySelector('[data-progress]');
		expect(held).not.toBeNull();
		expect(held?.textContent?.trim()).toBe('');
		expect(held?.getAttribute('aria-hidden')).toBe('true');
		load.resolve({ kind: 'ok', data });
		await screen.findByRole('button', { name: 'Play' });
		// The same element, now with the text: one line held from the start.
		expect(container.querySelector('[data-progress]')).toBe(held);
		expect(held?.textContent).toContain('好 · 0 of 13');
		expect(held?.getAttribute('aria-hidden')).toBeNull();
	});

	it('shows Play and Loop once ready and drops the placeholder', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		expect(await screen.findByRole('button', { name: 'Play' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Loop' }).getAttribute('aria-pressed')).toBe('false');
		expect(screen.getAllByRole('button').map((b) => b.textContent?.trim())).toEqual(['Play', 'Loop']);
		expect(screen.queryByText('Loading stroke order…')).toBeNull();
	});

	it('says the failed text for a character without stroke data (no empty box)', async () => {
		fetchMock.mockResolvedValue({ kind: 'missing' });
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		expect(await screen.findByText('Stroke order could not be loaded.')).toBeTruthy();
		expect(screen.queryByRole('img')).toBeNull();
	});

	it('offers Try again after a transient failure and recovers', async () => {
		fetchMock
			.mockResolvedValueOnce({ kind: 'error', unreachable: false })
			.mockResolvedValueOnce({ kind: 'ok', data });
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		const retry = await screen.findByRole('button', { name: 'Try again' });
		expect(screen.getByText('Stroke order could not be loaded.')).toBeTruthy();
		await fireEvent.click(retry);
		await screen.findByRole('button', { name: 'Play' });
		expect(fetchMock).toHaveBeenCalledTimes(2);
	});

	it('plays stroke by stroke with "勤 · 3 of 13" progress that is not announced', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const strokes = [deferred(), deferred(), deferred()];
		for (let i = 0; i < 13; i++) {
			writer.animateStroke.mockReturnValueOnce((strokes[i] ?? deferred()).promise as never);
		}
		const { container } = render(StrokePlayer, { props: { char: '勤' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		strokes[0].resolve();
		await waitFor(() => expect(container.textContent).toContain('勤 · 1 of 13'));
		strokes[1].resolve();
		await waitFor(() => expect(container.textContent).toContain('勤 · 2 of 13'));
		strokes[2].resolve();
		await waitFor(() => expect(container.textContent).toContain('勤 · 3 of 13'));
		const progress = container.querySelector('[data-progress]');
		expect(progress?.getAttribute('aria-live')).toBe('off');
		expect(writer.animateStroke.mock.calls.map((c) => c[0])).toEqual([0, 1, 2, 3]);
	});

	it('Play first clears the drawn character, so the strokes appear one by one over the outline (#18)', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		writer.hideCharacter.mockImplementation(() => Promise.resolve());
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		await waitFor(() => expect(writer.animateStroke).toHaveBeenCalledTimes(13));
		expect(writer.hideCharacter).toHaveBeenCalledTimes(1);
		expect(writer.hideCharacter.mock.invocationCallOrder[0]).toBeLessThan(
			writer.animateStroke.mock.invocationCallOrder[0]
		);
	});

	it('a rejected hideCharacter is handled and the strokes still play (#18)', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const rejected = Promise.reject(new Error('hide failed'));
		const handled = vi.spyOn(rejected, 'catch');
		writer.hideCharacter.mockReturnValueOnce(rejected);
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		await waitFor(() => expect(writer.animateStroke).toHaveBeenCalledTimes(13));
		expect(handled).toHaveBeenCalled();
	});

	it('Pause stops at the current stroke and becomes Play again', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const pending = deferred();
		writer.animateStroke.mockImplementation(() => pending.promise as never);
		const { container } = render(StrokePlayer, { props: { char: '勤' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		await waitFor(() => expect(container.textContent).toContain('勤 · 1 of 13'));
		await fireEvent.click(screen.getByRole('button', { name: 'Pause' }));
		expect(await screen.findByRole('button', { name: 'Play' })).toBeTruthy();
		expect(writer.pauseAnimation).toHaveBeenCalled();
		pending.resolve();
		await waitFor(() => expect(container.textContent).toContain('勤 · 1 of 13'));
		expect(writer.animateStroke).toHaveBeenCalledTimes(1);
	});

	it('Play after Pause plays every stroke, even when the paused stroke settles late (#18)', async () => {
		// Hanzi Writer settles a paused stroke only when the next animation cancels it: the old run must not stop
		// the new one (seen in the browser: Play after Pause stayed at "0 of 6").
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const paused = deferred();
		writer.animateStroke.mockReturnValueOnce(paused.promise as never);
		writer.animateStroke.mockImplementation(() => Promise.resolve());
		let plays = 0;
		writer.hideCharacter.mockImplementation(() => {
			// The second run starts: Hanzi Writer cancels the paused chain, which resolves.
			if (++plays === 2) paused.resolve();
			return Promise.resolve();
		});
		const { container } = render(StrokePlayer, { props: { char: '勤' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		await waitFor(() => expect(container.textContent).toContain('勤 · 1 of 13'));
		await fireEvent.click(screen.getByRole('button', { name: 'Pause' }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		await waitFor(() => expect(container.textContent).toContain('勤 · 13 of 13'));
		expect(writer.animateStroke).toHaveBeenCalledTimes(14);
		expect(await screen.findByRole('button', { name: 'Play' })).toBeTruthy();
	});

	it('Loop is a toggle with aria-pressed', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		const loop = await screen.findByRole('button', { name: 'Loop' });
		const progress = document.querySelector('[data-progress]');
		expect(progress?.textContent).toContain('好 · 0 of 13');
		await fireEvent.click(loop);
		expect(loop.getAttribute('aria-pressed')).toBe('true');
		expect(writer.loopCharacterAnimation).toHaveBeenCalled();
		// The loop does not count strokes: the line is held empty instead of a stale "n of 13" (#18).
		expect(progress?.textContent?.trim()).toBe('');
		await fireEvent.click(loop);
		expect(loop.getAttribute('aria-pressed')).toBe('false');
	});

	it('reads the stroke and outline colours from --accent and --line', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const { container } = render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		const canvas = container.querySelector('.canvas') as HTMLElement;
		canvas.style.setProperty('--accent', 'rgb(1, 2, 3)');
		canvas.style.setProperty('--line', 'rgb(4, 5, 6)');
		await waitFor(() => expect(HanziWriter.create).toHaveBeenCalled());
		const options = vi.mocked(HanziWriter.create).mock.calls[0][2] as unknown as Record<string, unknown>;
		expect(options.strokeColor).toBe('rgb(1, 2, 3)');
		expect(options.outlineColor).toBe('rgb(4, 5, 6)');
	});

	it('without theme tokens it still passes colours Hanzi Writer can read (it throws on currentColor) (#18)', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		await screen.findByRole('button', { name: 'Play' });
		const options = vi.mocked(HanziWriter.create).mock.calls[0][2] as unknown as Record<string, string>;
		// Hanzi Writer's colorStringToVals: #rgb, #rrggbb, rgb() or rgba(), nothing else.
		const readable = /^(#([a-f0-9]{3}){1,2}|rgba?\(\d+\s*,\s*\d+\s*,\s*\d+(\s*,\s*\d*\.?\d+)?\))$/i;
		expect(options.strokeColor).toMatch(readable);
		expect(options.outlineColor).toMatch(readable);
	});

	it('Loop on and off handles rejected animation promises (no unhandled rejection) (#18)', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const loopFailed = Promise.reject(new Error('loop failed'));
		const showFailed = Promise.reject(new Error('show failed'));
		const loopHandled = vi.spyOn(loopFailed, 'catch');
		const showHandled = vi.spyOn(showFailed, 'catch');
		writer.loopCharacterAnimation.mockReturnValueOnce(loopFailed as never);
		writer.showCharacter.mockReturnValueOnce(showFailed as never);
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		const loop = await screen.findByRole('button', { name: 'Loop' });
		await fireEvent.click(loop);
		expect(loop.getAttribute('aria-pressed')).toBe('true');
		await fireEvent.click(loop);
		expect(loop.getAttribute('aria-pressed')).toBe('false');
		expect(loopHandled).toHaveBeenCalled();
		expect(showHandled).toHaveBeenCalled();
	});

	it('handles a rejected animation promise (no unhandled rejection)', async () => {
		fetchMock.mockResolvedValue({ kind: 'ok', data });
		const rejected = Promise.reject(new Error('animation failed'));
		const handled = vi.spyOn(rejected, 'catch');
		writer.animateStroke.mockReturnValueOnce(rejected);
		render(StrokePlayer, { props: { char: '好' }, context: ctx.context });
		await fireEvent.click(await screen.findByRole('button', { name: 'Play' }));
		// The play loop starts asynchronously; let its first stroke begin.
		await new Promise((r) => setTimeout(r, 0));
		await waitFor(() => expect(handled).toHaveBeenCalled());
	});
});
