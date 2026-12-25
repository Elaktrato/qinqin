// The weekly coach's read: with the AI switch off it never asks for the AI status (a request develop never sent).
import { testContext } from '#lib/testing/context.ts';
import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', async (importOriginal) => ({
	...(await importOriginal<typeof import('#lib/studycore/data.ts')>()),
	loadStudyHistory: vi.fn()
}));
vi.mock('#lib/studyplan/load.ts', () => ({ loadStudyPlan: vi.fn(async () => ({ kind: 'none' })) }));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { historyOf } from '#lib/studycore/readModel.ts';
import { loadCoach } from './loadCoach';

describe('loadCoach', () => {
	it('with the AI switch off, does not ask for the AI status', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(historyOf(1, { decks: [], cards: [] }, []));
		const ctx = testContext();
		const settled = vi.spyOn(ctx.session.ai, 'whenSettled');
		const refresh = vi.spyOn(ctx.session.ai, 'refresh');
		const features = [{ id: 'ai', enabled: false }];
		await loadCoach(ctx.session, { id: 1, language: 'zh' }, features, '2026-12-14', 2);
		expect(settled).not.toHaveBeenCalled();
		expect(refresh).not.toHaveBeenCalled();
	});

	it('with the AI switch on, waits for the AI status', async () => {
		vi.mocked(loadStudyHistory).mockResolvedValue(historyOf(1, { decks: [], cards: [] }, []));
		const ctx = testContext();
		const settled = vi.spyOn(ctx.session.ai, 'whenSettled').mockResolvedValue(true);
		await loadCoach(ctx.session, { id: 1, language: 'zh' }, [], '2026-12-14', 2);
		expect(settled).toHaveBeenCalledTimes(1);
	});
});
