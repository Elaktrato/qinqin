// docs/contracts/translation/translation.json, the web's part: the constants and limits, the prompt keys, the grade
// and the drill event of an exercise, the translation drill's candidates and the lenient read of an exercise.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/translation/translation.json';
import { DRILL_IDS } from '#lib/studycore/drills.ts';
import {
	ANSWER_RUNES,
	PROMPT_CANDIDATES,
	TRANSLATION_DRILL,
	TRANSLATION_MODES,
	exerciseEvent,
	exerciseGrade,
	parseExercise,
	promptSource,
	translationCandidates,
	type Exercise
} from './exercise';

describe('translation contract', () => {
	it('constants and limits', () => {
		expect(fixture.constants.drill).toBe(TRANSLATION_DRILL);
		expect(DRILL_IDS).toContain(TRANSLATION_DRILL);
		expect(fixture.constants.modes).toEqual([...TRANSLATION_MODES]);
		expect(fixture.constants.promptCandidates).toBe(PROMPT_CANDIDATES);
		expect(fixture.limits.answerRunes).toBe(ANSWER_RUNES);
	});

	it.each(fixture.keys)('key $key', ({ key, source }) => {
		expect(promptSource(key as unknown)).toBe(source);
	});

	it.each(fixture.grade)('grade: $why', ({ kinds, grade }) => {
		const ex = parseExercise({
			...fixture.event.exercise,
			annotations: kinds.map((kind, i) => ({ id: `a${i + 1}`, quote: 'x', kind }))
		});
		expect(ex).not.toBeNull();
		expect(exerciseGrade(ex!)).toBe(grade);
	});

	it('event', () => {
		const ex = parseExercise(fixture.event.exercise)!;
		const event = exerciseEvent(7, ex, Date.parse('2026-12-01T10:00:05Z'));
		expect({ id: event.id, type: event.type, payload: event.payload }).toEqual(fixture.event.expect);
		expect(event.workspaceId).toBe(7);
		expect(event.ts).toBe('2026-12-01T10:00:05.000Z');
	});

	it.each(fixture.candidates)('candidates: $why', ({ exercises, expect: want }) => {
		const list = exercises
			.map((e) => parseExercise({ ...e, prompt: { text: 'p' }, answer: 'x', translations: ['y'] }))
			.filter((e): e is Exercise => e !== null);
		expect(translationCandidates(list)).toEqual(want);
	});

	it.each(fixture.reads)('reads: $why', ({ doc, expect: want }) => {
		expect(parseExercise(doc)).toEqual(want);
	});
});
