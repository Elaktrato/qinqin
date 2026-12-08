import { describe, expect, it } from 'vitest';
import { chartGroups } from './chart';
import { systemById } from './packs';
import { DAY, type ItemState } from './progress';

const T0 = Date.parse('2026-11-26T10:00:00Z');

describe('chart', () => {
	it('groups the cells in the system order with their stage (lib/stages scriptStage) and what is due', () => {
		const h = systemById('hiragana')!;
		const map = new Map<string, ItemState>([
			['hiragana:あ', { box: 4, correct: 4, wrong: 0, lastAt: T0, dueAt: T0 - DAY }],
			['hiragana:う', { box: 1, correct: 1, wrong: 0, lastAt: T0, dueAt: T0 + DAY }]
		]);
		const groups = chartGroups(h, map, T0);
		expect(groups.map((g) => g.id)).toEqual(['basic', 'dakuten', 'handakuten', 'combo']);
		expect(groups[0].cells[0]).toMatchObject({ stage: 'mature', known: true, due: true });
		expect(groups[0].cells[1]).toMatchObject({ stage: 'none', known: false, due: false });
		expect(groups[0].cells[2]).toMatchObject({ stage: 'learning', known: false, due: false });
		expect(groups.reduce((n, g) => n + g.cells.length, 0)).toBe(h.items.length);
	});
});
