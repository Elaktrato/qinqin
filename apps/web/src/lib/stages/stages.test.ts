// The shared stage module against docs/contracts/stages/stages.json.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/stages/stages.json';
import {
	CHAR_STAGE_FROM,
	MASTERED_STABILITY_DAYS,
	MASTERY_THRESHOLD,
	MATURE_STABILITY_DAYS,
	STAGES,
	STAGE_INFO,
	charStage,
	grammarStage,
	scriptStage,
	SCRIPT_KNOWN_BOX,
	isMatureOrBeyond,
	stageToken,
	wordStage,
	type Stage
} from './stages';

describe('stages (stages/stages.json)', () => {
	it('lists the stages in order', () => {
		expect([...STAGES]).toEqual(fixture.order);
		expect(STAGE_INFO.map((s) => s.stage)).toEqual(fixture.order);
		for (const info of STAGE_INFO) expect(info.label).toMatch(/\S/);
	});

	it('names each stage token', () => {
		for (const stage of STAGES) expect(stageToken(stage)).toBe(`var(${fixture.tokens[stage]})`);
	});

	it('words: the thresholds', () => {
		expect(MATURE_STABILITY_DAYS).toBe(fixture.words.matureStabilityDays);
		expect(MASTERED_STABILITY_DAYS).toBe(fixture.words.masteredStabilityDays);
	});

	for (const c of fixture.words.cases) {
		it(`words: ${c.name}`, () => {
			const got: Stage = c.card ? wordStage(c.schedule) : 'none';
			expect(got).toBe(c.expect);
		});
	}

	it('characters: the band edges', () => {
		expect(CHAR_STAGE_FROM).toEqual(fixture.characters.from);
		expect(MASTERY_THRESHOLD).toBe(fixture.characters.masteryThreshold);
	});

	for (const c of fixture.characters.cases) {
		it(`characters: score ${c.score}`, () => {
			expect(charStage(c.score)).toBe(c.expect);
		});
	}

	it('characters: a score outside 0..100 or not a number is clamped, never thrown', () => {
		expect(charStage(-5)).toBe('none');
		expect(charStage(Number.NaN)).toBe('none');
		expect(charStage(140)).toBe('mastered');
	});

	it('mature or beyond', () => {
		for (const stage of STAGES) {
			expect(isMatureOrBeyond(stage), stage).toBe(fixture.matureOrBeyond[stage]);
		}
	});

	for (const c of fixture.grammar.cases) {
		it(`grammar points: ${c.name}`, () => {
			expect(grammarStage(c.practised, c.schedule)).toBe(c.expect);
		});
	}

	it('script letters: the known box', () => {
		expect(SCRIPT_KNOWN_BOX).toBe(fixture.scripts.knownBox);
	});

	for (const c of fixture.scripts.cases) {
		it(`script letters: box ${c.box}`, () => {
			expect(scriptStage(c.box)).toBe(c.expect);
		});
	}

	it('script letters: a box past the last is Mastered, a negative one New', () => {
		expect(scriptStage(9)).toBe('mastered');
		expect(scriptStage(-1)).toBe('new');
	});
});
