import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { runExercise } from './api';
import type { Exercise } from './exercise';

const apiErr = (status: number, code: string) => new ApiError(status, JSON.stringify({ error: code, message: 'x' }));
const noSleep = { sleep: async () => {}, intervalMs: 1, timeoutMs: 3 };
const ex: Exercise = {
	id: '01J0000000000000000000000A',
	promptKey: 'tatoeba:1',
	prompt: { source: 'tatoeba', text: 'I am fine.', language: 'en' },
	answer: '我很好。',
	annotations: [],
	summary: '',
	translations: ['我很好。'],
	model: 'm',
	provider: 'anthropic',
	createdAt: '2026-12-01T10:00:00Z'
};

describe('runExercise', () => {
	it('sends again after in_flight', async () => {
		const send = vi
			.fn<() => Promise<Exercise>>()
			.mockRejectedValueOnce(apiErr(409, 'in_flight'))
			.mockResolvedValueOnce(ex);
		const r = await runExercise({ send, reload: async () => null }, noSleep);
		expect(send).toHaveBeenCalledTimes(2);
		expect(r.exercise?.id).toBe(ex.id);
	});

	it('polls for the exercise after a lost answer', async () => {
		const send = vi.fn<() => Promise<Exercise>>().mockRejectedValue(new TypeError('Failed to fetch'));
		const reload = vi.fn<() => Promise<Exercise | null>>().mockResolvedValueOnce(null).mockResolvedValue(ex);
		const onWaiting = vi.fn();
		const r = await runExercise({ send, reload }, { ...noSleep, timeoutMs: 10, onWaiting });
		expect(onWaiting).toHaveBeenCalledOnce();
		expect(r).toEqual({ exercise: ex, error: null });
	});

	it('gives up with the error of a refused call (nothing is stored)', async () => {
		const err = apiErr(409, 'no_key');
		const reload = vi.fn();
		const r = await runExercise({ send: () => Promise.reject(err), reload }, noSleep);
		expect(r).toEqual({ exercise: null, error: err });
		expect(reload).not.toHaveBeenCalled();
	});
});
