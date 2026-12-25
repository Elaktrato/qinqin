import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/studycore/data.ts', () => ({ loadStudyHistory: vi.fn(), loadRawStudyData: vi.fn() }));
vi.mock('#lib/features/courses/courseData.ts', () => ({ workspaceCourse: vi.fn() }));
vi.mock('#lib/api/starter.ts', () => ({ starterSets: vi.fn(), starterSet: vi.fn() }));

import type { Course } from '#lib/api/courses.ts';
import { starterSet, starterSets } from '#lib/api/starter.ts';
import { workspaceCourse } from '#lib/features/courses/courseData.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { loadNewWords } from './newWords';

const session = { study: {} } as never;
const ws = { id: 1, language: 'de' };
const course = {
	id: 'de.A1',
	title: { en: 'German' },
	source: {},
	sections: [{ units: [{ id: 'u1', lessons: [], words: [{ key: 'a', form: 'a', entryId: 10 }] }] }]
} as unknown as Course;

beforeEach(() => {
	vi.resetAllMocks();
	vi.mocked(loadStudyHistory).mockResolvedValue({ cards: [], known: [], courseEvents: [] } as never);
	vi.mocked(workspaceCourse).mockResolvedValue(null);
	vi.mocked(starterSets).mockResolvedValue([{ id: 'starter-de', language: 'de' }] as never);
	vi.mocked(starterSet).mockResolvedValue({
		language: 'de',
		name: 'Starter',
		entries: [{ id: 20, kind: 'word', written: 'Hund', reading: '' }]
	} as never);
});

describe('loadNewWords', () => {
	it('reads nothing when the learner chose none', async () => {
		expect(await loadNewWords(session, ws, 0)).toEqual([]);
		expect(loadStudyHistory).not.toHaveBeenCalled();
	});

	it("takes the course's next words first", async () => {
		vi.mocked(workspaceCourse).mockResolvedValue(course);
		expect((await loadNewWords(session, ws, 3)).map((w) => w.entryId)).toEqual([10]);
		expect(starterSets).not.toHaveBeenCalled();
	});

	it('falls back to the Starter set without a course, or once the course has no word left', async () => {
		expect((await loadNewWords(session, ws, 3)).map((w) => w.entryId)).toEqual([20]);
		vi.mocked(workspaceCourse).mockResolvedValue(course);
		vi.mocked(loadStudyHistory).mockResolvedValue({
			cards: [{ id: 'c', kind: 'vocab', entryId: 10, deckIds: [] }],
			known: [],
			courseEvents: []
		} as never);
		expect((await loadNewWords(session, ws, 3)).map((w) => w.entryId)).toEqual([20]);
	});

	it('answers none when the language has no Starter set or it cannot be read', async () => {
		vi.mocked(starterSets).mockResolvedValue([{ id: 'starter-ja', language: 'ja' }] as never);
		expect(await loadNewWords(session, ws, 3)).toEqual([]);
		vi.mocked(starterSets).mockRejectedValue(new Error('offline'));
		expect(await loadNewWords(session, ws, 3)).toEqual([]);
	});
});
