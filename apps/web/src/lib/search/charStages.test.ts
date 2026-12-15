// Your stage of characters for the Dictionary's stage marks (find by parts, the draw page; #361): one load of the
// study history, then the shared mastery (the map's) for any set of glyphs.
import { describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', () => ({ loadStudyHistory: vi.fn(async () => ({ cards: ['c'], reviews: ['r'] })) }));
vi.mock('#lib/studycore/readModel.ts', () => ({ activeWeights: vi.fn(() => [0.4]) }));
vi.mock('#lib/studycore/currentContext.ts', () => ({ contextForData: vi.fn(() => ({ clock: { tz: 'x' } })) }));
vi.mock('#lib/studycore/mastery.ts', () => ({
	masteryForChars: vi.fn(
		(chars: string[]) => new Map(chars.map((c) => [c, { score: 70, stage: c === '好' ? 'mature' : 'none' }]))
	)
}));

import { loadStudyHistory } from '#lib/studycore/data.ts';
import { masteryForChars } from '#lib/studycore/mastery.ts';
import { charStager } from './charStages';

describe('charStager', () => {
	it('loads the history once and maps each glyph to its stage', async () => {
		const session = { study: 'study', zone: 'zone' } as never;
		const stagesOf = await charStager(session, 3);
		expect(loadStudyHistory).toHaveBeenCalledWith('study', 3);
		expect([...stagesOf(['好', '女'])]).toEqual([
			['好', 'mature'],
			['女', 'none']
		]);
		expect(stagesOf([]).size).toBe(0);
		expect(loadStudyHistory).toHaveBeenCalledTimes(1);
		expect(vi.mocked(masteryForChars).mock.calls[0].slice(0, 3)).toEqual([['好', '女'], ['c'], ['r']]);
	});
});
