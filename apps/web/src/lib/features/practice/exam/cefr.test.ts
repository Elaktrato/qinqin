import { describe, expect, it } from 'vitest';
import { examPayload, parseExamEvent, type ExamRecord } from './exam';
import { choiceMark, choiceStyle, levelLabel, typeLabel } from './labels';
import { parseItem, parsePackInfo, type ExamItem } from './pack';
import { lessonLinks, scoreExam } from './report';
import { parseRunning } from './running';
import { tutorFacts } from './tutor';

// The CEFR side of the practice exams (German, docs/contracts/exam-packs/README.md): vocabulary, grammar and reading
// each out of 100, a pass at 60% of the parts taken, choices marked a, b, c, notices matched to situations.

const word = parseItem({
	id: 'a1-context-0001',
	section: 'vocab',
	type: 'context',
	stem: 'Ich habe Hunger. Ich möchte etwas （　　）.',
	choices: ['essen', 'schlafen', 'fahren'],
	answer: 0,
	explanation: { en: 'Eat.', hr: 'Jesti.' },
	tests: { word: { form: 'essen' } }
})!;
const form = parseItem({
	id: 'a1-grammar-form-0001',
	section: 'grammar',
	type: 'grammar-form',
	stem: 'Du （　　） aus Polen.',
	choices: ['bist', 'bin', 'ist'],
	answer: 0,
	explanation: { en: 'du bist.' },
	tests: { grammar: 'de-grammar-en:a1-sein' }
})!;
const notices = parseItem({
	id: 'a1-match-texts-0001',
	section: 'reading',
	type: 'match-texts',
	bank: ['Schwimmbad: Sa und So 9–18 Uhr', 'Yoga am Montag, 19 Uhr', 'Fahrrad zu verkaufen, 50 Euro'],
	questions: [
		{
			id: 'a1-match-texts-0001-1',
			stem: 'Sie möchten am Samstag schwimmen.',
			answer: 0,
			explanation: { en: 'Pool.' }
		},
		{ id: 'a1-match-texts-0001-2', stem: 'Sie suchen ein Fahrrad.', answer: 2, explanation: { en: 'Bike.' } }
	]
})!;

function rec(items: ExamItem[], answers: ExamRecord['answers'], mode: ExamRecord['mode'] = 'full'): ExamRecord {
	return {
		id: 'R',
		ts: '2026-12-25T09:00:00Z',
		pack: 'de-exam-a1',
		version: '0.1',
		level: 'a1',
		scoring: 'cefr',
		mode,
		minutes: 40,
		seconds: 600,
		items,
		answers
	};
}

describe('a CEFR paper', () => {
	it('reads the scoring of a pack and of an event, and keeps it in the running exam', () => {
		expect(
			parsePackInfo({ packId: 'p', minutes: 40, scoring: 'cefr', types: [{ type: 'x', section: 'reading' }] })
				?.scoring
		).toBe('cefr');
		const r = rec([word, notices], { 'a1-context-0001': 0, 'a1-match-texts-0001-1': 0 });
		const { id: _id, ts: _ts, ...rest } = r;
		const p = examPayload(rest);
		expect(Object.keys(p).slice(0, 4)).toEqual(['pack', 'version', 'level', 'scoring']);
		const back = parseExamEvent({ id: 'R', ts: r.ts, type: 'exam', payload: p })!;
		expect(back.scoring).toBe('cefr');
		expect(back.items[1].bank).toEqual(notices.bank);
		expect(back.answers).toEqual(r.answers);
		const running = parseRunning(
			JSON.stringify({
				pack: 'de-exam-a1',
				scoring: 'cefr',
				minutes: 40,
				startedAt: 0,
				items: [word],
				answers: {}
			}),
			0
		);
		expect(running?.scoring).toBe('cefr');
	});

	it('scores vocabulary, grammar and reading out of 100 each and passes at 60% of the parts taken', () => {
		const s = scoreExam(
			rec([word, form, notices], {
				'a1-context-0001': 0,
				'a1-grammar-form-0001': 1,
				'a1-match-texts-0001-1': 0,
				'a1-match-texts-0001-2': 2
			})
		);
		expect(s.scoring).toBe('cefr');
		expect(s.hskParts).toEqual([
			{ section: 'vocab', right: 1, total: 1, scaled: 100 },
			{ section: 'grammar', right: 0, total: 1, scaled: 0 },
			{ section: 'reading', right: 2, total: 2, scaled: 100 }
		]);
		expect([s.total, s.max, s.passMark, s.passed]).toEqual([200, 300, 180, true]);
		const part = scoreExam(rec([form], { 'a1-grammar-form-0001': 0 }, 'part'));
		expect([part.total, part.max, part.passMark, part.passed, part.partOnly]).toEqual([100, 100, 60, true, true]);
	});

	it('tells the tutor the parts by name', () => {
		expect(tutorFacts(rec([word, form], {}))[0]).toBe(
			'Scores: vocabulary 0 of 1 right; grammar 0 of 1 right; 2 questions in all.'
		);
	});

	it('marks choices a, b, c and names the level and the type', () => {
		expect([0, 1, 6].map((i) => choiceMark(i, choiceStyle('cefr')))).toEqual(['a', 'b', 'g']);
		expect(choiceMark(1, choiceStyle('hsk'))).toBe('B');
		expect(choiceMark(1, choiceStyle('jlpt'))).toBe('2');
		expect(levelLabel('a1')).toBe('A1');
		expect(typeLabel('match-texts')).not.toBe('match-texts');
	});
});

describe('lessonLinks', () => {
	const packs = [{ packId: 'de-grammar-hr', lessons: [{ id: 'a1-sein', title: 'sein (hr)' }] }];

	it('links the named pack’s lesson when it is installed', () => {
		const both = lessonLinks([...packs, { packId: 'de-grammar-en', lessons: [{ id: 'a1-sein', title: 'sein' }] }]);
		expect(both('de-grammar-en:a1-sein')).toEqual({ pack: 'de-grammar-en', lesson: 'a1-sein', title: 'sein' });
	});

	it('falls back to the same lesson in another installed pack when the named one is missing', () => {
		expect(lessonLinks(packs)('de-grammar-en:a1-sein')).toEqual({
			pack: 'de-grammar-hr',
			lesson: 'a1-sein',
			title: 'sein (hr)'
		});
	});

	it('falls back when the named pack is installed but lacks the lesson', () => {
		const en = { packId: 'de-grammar-en', lessons: [{ id: 'a1-haben', title: 'haben' }] };
		expect(lessonLinks([en, ...packs])('de-grammar-en:a1-sein')).toEqual({
			pack: 'de-grammar-hr',
			lesson: 'a1-sein',
			title: 'sein (hr)'
		});
	});

	it('keeps the ref as written when no pack has the lesson', () => {
		expect(lessonLinks(packs)('de-grammar-en:gone')).toEqual({ pack: 'de-grammar-en', lesson: 'gone' });
		expect(lessonLinks([])('ja-grammar:n1-x')).toEqual({ pack: 'ja-grammar', lesson: 'n1-x' });
	});
});
