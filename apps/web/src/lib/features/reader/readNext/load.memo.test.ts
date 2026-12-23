// loadReadNext replays the review log once per memo: the polls while texts are counted reuse the known set.
import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', () => ({ loadStudyHistory: vi.fn() }));
vi.mock('#lib/studycore/scheduler.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/scheduler.ts')>()),
	scheduleIndex: vi.fn(() => new Map())
}));
vi.mock('#lib/studycore/currentContext.ts', () => ({ contextForData: vi.fn(() => ({ clock: 0 })) }));
vi.mock('#lib/studycore/readModel.ts', () => ({ activeWeights: vi.fn(() => null) }));
vi.mock('./api', () => ({ fetchReadNext: vi.fn() }));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { fetchReadNext } from './api';
import { loadReadNext, type LearnerMemo } from './load';

const session = { study: {}, zone: {}, features: { list: [] } } as never;
const ws = { id: 3, language: 'zh', name: '', settings: {}, updatedAt: 't' };

describe('loadReadNext memo', () => {
	it('reads the learner once per memo and posts the marked words', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue({ cards: [], reviews: [], known: [7, 2] } as never);
		vi.mocked(fetchReadNext).mockResolvedValue({ candidates: [], pending: 1, retryAfter: 2 });
		const memo: LearnerMemo = {};
		await loadReadNext(session, ws, memo);
		await loadReadNext(session, ws, memo);
		expect(loadStudyHistory).toHaveBeenCalledTimes(1);
		expect(vi.mocked(fetchReadNext).mock.calls[0]).toEqual([3, [2, 7]]);
		memo.learner = undefined;
		await loadReadNext(session, ws, memo);
		expect(loadStudyHistory).toHaveBeenCalledTimes(2);
	});

	it('a failed read is not kept', async () => {
		vi.mocked(loadStudyHistory)
			.mockReset()
			.mockRejectedValueOnce(new Error('down'))
			.mockResolvedValue({ cards: [], reviews: [], known: [] } as never);
		const memo: LearnerMemo = {};
		await expect(loadReadNext(session, ws, memo)).rejects.toThrow('down');
		await loadReadNext(session, ws, memo);
		expect(loadStudyHistory).toHaveBeenCalledTimes(2);
	});
});
