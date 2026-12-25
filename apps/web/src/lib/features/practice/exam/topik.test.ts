import { describe, expect, it } from 'vitest';
import { examPayload, parseExamEvent, type ExamRecord } from './exam';
import { choiceMark, levelLabel, choiceStyle } from './labels';
import { parseItem, parsePackInfo, type ExamItem } from './pack';
import { scoreExam, topikMarks, wholeExam } from './report';

// The TOPIK side of the practice exams (docs/contracts/exam-packs/README.md, "Scores"): reading alone on 0–100,
// read as the TOPIK level it reaches, and choices marked ①–④.

/** n single questions of a TOPIK I pack, each answered right when its index is under `right`. */
function questions(n: number): ExamItem[] {
	return Array.from({ length: n }, (_, i) =>
		parseItem({
			id: `topik1-blank-${String(i + 1).padStart(4, '0')}`,
			section: 'reading',
			type: 'blank',
			stem: '덥습니다. 그래서 （　　）을 켭니다.',
			choices: ['에어컨', '우산', '모자', '시계'],
			answer: 0,
			explanation: { en: 'Air conditioner.' }
		})!
	);
}

function rec(level: string, items: ExamItem[], right: number): ExamRecord {
	const answers: ExamRecord['answers'] = {};
	items.forEach((it, i) => (answers[it.questions[0].id] = i < right ? 0 : 1));
	return {
		id: 'R',
		ts: '2026-12-25T09:00:00Z',
		pack: `ko-exam-${level}`,
		version: '0.1',
		level,
		scoring: 'topik',
		mode: 'full',
		minutes: 60,
		seconds: 1800,
		items,
		answers
	};
}

describe('TOPIK level marks', () => {
	it('scales the real marks to the 100 reading points, rounded up', () => {
		expect(topikMarks('topik1')).toEqual([
			{ level: 1, mark: 40 },
			{ level: 2, mark: 70 }
		]);
		expect(topikMarks('topik2')).toEqual([
			{ level: 3, mark: 40 },
			{ level: 4, mark: 50 },
			{ level: 5, mark: 64 },
			{ level: 6, mark: 77 }
		]);
	});
});

describe('scoring a TOPIK exam', () => {
	const items = questions(40);

	it('reads the reading score as the level it reaches', () => {
		const s = scoreExam(rec('topik1', items, 30));
		expect([s.scoring, s.total, s.max, s.topikLevel, s.passed, s.passMark]).toEqual([
			'topik',
			75,
			100,
			2,
			true,
			40
		]);
		expect(s.hskParts.map((p) => [p.section, p.scaled])).toEqual([['reading', 75]]);
		expect(wholeExam(rec('topik1', items, 30), s)).toBe(true);
	});

	it('reaches level 1 between the two marks and none below the first', () => {
		expect(scoreExam(rec('topik1', items, 16)).topikLevel).toBe(1);
		const below = scoreExam(rec('topik1', items, 15));
		expect([below.total, below.topikLevel, below.passed]).toEqual([38, null, false]);
	});

	it('gives TOPIK II levels 3 to 6', () => {
		const ii = (right: number) => scoreExam(rec('topik2', questions(50), right)).topikLevel;
		expect([ii(19), ii(20), ii(25), ii(32), ii(39), ii(50)]).toEqual([null, 3, 4, 5, 6, 6]);
	});
});

describe('TOPIK packs and events', () => {
	it('reads the topik scoring of a pack and keeps it in the event', () => {
		const info = parsePackInfo({
			packId: 'ko-exam-topik1',
			level: 'topik1',
			scoring: 'topik',
			minutes: 60,
			types: [{ type: 'blank', section: 'reading', items: 6, short: 2, instruction: { ko: '고르십시오.' } }]
		});
		expect(info?.scoring).toBe('topik');
		const r = rec('topik1', questions(2), 1);
		const payload = examPayload(r);
		expect(payload.scoring).toBe('topik');
		expect(parseExamEvent({ id: 'R', ts: r.ts, type: 'exam', payload })?.scoring).toBe('topik');
	});

	it('names the papers and marks choices with circled numbers', () => {
		expect([levelLabel('topik1'), levelLabel('topik2')]).toEqual(['TOPIK I', 'TOPIK II']);
		expect(choiceStyle('topik')).toBe('circled');
		expect([0, 3].map((i) => choiceMark(i, choiceStyle('topik')))).toEqual(['①', '④']);
		expect(choiceMark(1, choiceStyle('jlpt'))).toBe('2');
	});
});
