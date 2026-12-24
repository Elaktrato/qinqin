// ReadNextView: loads once, asks again while texts are being counted (at most MAX_POLLS times), keeps what it shows
// across a reload, and stops at dispose.
import { describe, expect, it, vi } from 'vitest';
import { MAX_POLLS, ReadNextView } from './view.svelte';
import type { ReadNextAnswer } from './api';

const answer = (pending: number, keys: string[] = []): ReadNextAnswer => ({
	candidates: keys.map((key) => ({
		key,
		kind: 'graded',
		language: 'zh',
		title: key,
		tokens: 10,
		known: 10,
		percent: 100,
		newWords: 0,
		sampled: false,
		graded: { id: key, level: 0, levelName: 'HSK 1', bookId: null, chapter: 0 }
	})),
	pending,
	retryAfter: pending > 0 ? 2 : 0
});

function timers() {
	const queue: { fn: () => void; ms: number }[] = [];
	return {
		queue,
		setTimer: (fn: () => void, ms: number) => {
			queue.push({ fn, ms });
			return queue.length;
		},
		clearTimer: vi.fn()
	};
}

describe('ReadNextView', () => {
	it('loads, then asks again after retryAfter while something is pending', async () => {
		const load = vi
			.fn()
			.mockResolvedValueOnce(answer(2, ['a']))
			.mockResolvedValueOnce(answer(0, ['a', 'b']));
		const tm = timers();
		const view = new ReadNextView({ load, setTimer: tm.setTimer, clearTimer: tm.clearTimer });
		await view.refresh();
		expect(view.status).toBe('ready');
		expect(view.answer?.candidates.map((c) => c.key)).toEqual(['a']);
		expect(tm.queue).toHaveLength(1);
		expect(tm.queue[0].ms).toBe(2000);
		tm.queue[0].fn();
		await vi.waitFor(() => expect(view.answer?.pending).toBe(0));
		expect(view.answer?.candidates.map((c) => c.key)).toEqual(['a', 'b']);
		expect(tm.queue).toHaveLength(1);
		expect(load).toHaveBeenCalledTimes(2);
	});

	it('stops asking after MAX_POLLS answers that are still pending', async () => {
		const load = vi.fn().mockResolvedValue(answer(1));
		const tm = timers();
		const view = new ReadNextView({ load, setTimer: tm.setTimer, clearTimer: tm.clearTimer });
		await view.refresh();
		for (let i = 0; i < MAX_POLLS + 5 && tm.queue.length > 0; i++) {
			const next = tm.queue.shift()!;
			next.fn();
			await vi.waitFor(() => expect(load).toHaveBeenCalledTimes(i + 2));
		}
		expect(load).toHaveBeenCalledTimes(MAX_POLLS + 1);
	});

	it('an error shows only when nothing is shown yet; a failed reload keeps the answer', async () => {
		const load = vi
			.fn()
			.mockRejectedValueOnce(new Error('down'))
			.mockResolvedValueOnce(answer(0, ['a']))
			.mockRejectedValueOnce(new Error('down'));
		const tm = timers();
		const view = new ReadNextView({ load, setTimer: tm.setTimer, clearTimer: tm.clearTimer });
		await view.refresh();
		expect(view.status).toBe('error');
		await view.refresh();
		expect(view.status).toBe('ready');
		await view.refresh();
		expect(view.status).toBe('ready');
		expect(view.answer?.candidates).toHaveLength(1);
	});

	it('a dispose stops the timer and drops a late answer', async () => {
		let resolve: (a: ReadNextAnswer) => void = () => {};
		const load = vi.fn(() => new Promise<ReadNextAnswer>((r) => (resolve = r)));
		const tm = timers();
		const view = new ReadNextView({ load, setTimer: tm.setTimer, clearTimer: tm.clearTimer });
		const done = view.refresh();
		view.dispose();
		resolve(answer(3, ['late']));
		await done;
		expect(view.answer).toBeNull();
		expect(tm.queue).toHaveLength(0);
	});

	it('a refresh replaces a waiting retry', async () => {
		const load = vi.fn().mockResolvedValue(answer(1));
		const tm = timers();
		const view = new ReadNextView({ load, setTimer: tm.setTimer, clearTimer: tm.clearTimer });
		await view.refresh();
		await view.refresh();
		expect(tm.clearTimer).toHaveBeenCalledWith(1);
	});

	it('shows a held answer at once and hands every new one on', async () => {
		const held = answer(0, ['held']);
		const seen: ReadNextAnswer[] = [];
		const load = vi.fn().mockResolvedValue(answer(0, ['new']));
		const tm = timers();
		const view = new ReadNextView({
			load,
			setTimer: tm.setTimer,
			clearTimer: tm.clearTimer,
			initial: held,
			onAnswer: (a) => seen.push(a)
		});
		expect(view.status).toBe('ready');
		expect(view.answer).toBe(held);
		await view.refresh();
		expect(view.answer?.candidates[0].key).toBe('new');
		expect(seen).toHaveLength(1);
	});
});
