import { describe, expect, it } from 'vitest';
import { DRILL_IDS } from '#lib/studycore/drills.ts';
import {
	AI_MODE,
	DEFAULT_GOALS,
	GOALS,
	GOAL_MODES,
	goalModes,
	modeChoice,
	modeOn,
	setupModes,
	type Goal
} from './modes';

const every = () => true;
const keys = (languages: string[], applies: (id: string) => boolean = every) =>
	setupModes(languages, applies).map((m) => m.key);

describe('study modes (Setup step 4)', () => {
	it('lists the areas that apply, every card type, then the drills of the languages', () => {
		expect(keys(['zh'], (id) => id !== 'scripts')).toEqual([
			'area:reader',
			'area:journal',
			'area:grammar',
			'area:courses',
			'area:stats',
			'card:reverse',
			'card:cloze',
			'card:listening',
			'card:dictation',
			'card:speaking',
			'drill:tone-pairs',
			'drill:measure-words',
			'drill:look-alikes',
			'drill:translation',
			'drill:sentence-dictation',
			'drill:hear-tones',
			'drill:similar-words',
			'drill:collocations'
		]);
		const ja = keys(['ja']).filter((k) => k.startsWith('drill:'));
		expect(ja).toEqual([
			'drill:conjugation',
			'drill:counters',
			'drill:counter-readings',
			'drill:look-alikes',
			'drill:translation',
			'drill:sentence-dictation',
			'drill:hear-pitch',
			'drill:sound-pairs',
			'drill:similar-words',
			'drill:collocations'
		]);
		// Spanish has conjugation (its verbs' tables), translation (#207), sentence dictation and its grammar drills (#207,
		// Spanish plan S6); a language without a profile lists no drill.
		expect(keys(['es']).filter((k) => k.startsWith('drill:'))).toEqual([
			'drill:conjugation',
			'drill:translation',
			'drill:sentence-dictation',
			'drill:sound-pairs',
			'drill:similar-words',
			'drill:genders',
			'drill:plurals',
			'drill:verb-forms',
			'drill:collocations'
		]);
		// Malay has translation, sentence dictation and its verb prefix and counting-word drills.
		expect(keys(['ms']).filter((k) => k.startsWith('drill:'))).toEqual([
			'drill:translation',
			'drill:sentence-dictation',
			'drill:similar-words',
			'drill:affixes',
			'drill:classifiers'
		]);
		expect(keys(['nl']).filter((k) => k.startsWith('drill:'))).toEqual([]);
	});

	it('starts with Words and Reading, and Stats on whatever is picked', () => {
		expect(DEFAULT_GOALS).toEqual(['words', 'reading']);
		expect(goalModes([]).has('area:stats')).toBe(true);
		expect(modeOn('area:reader', ['words'], {})).toBe(false);
		expect(modeOn('area:reader', ['reading'], {})).toBe(true);
	});

	it('every goal names known modes only (a drill may be one a later change registers)', () => {
		for (const goal of GOALS)
			for (const key of GOAL_MODES[goal]) {
				const [group, id] = key.split(':');
				expect(['area', 'card', 'drill'], key).toContain(group);
				if (group === 'drill') expect(id, key).toMatch(/^[a-z][a-z0-9]*(-[a-z0-9]+)*$/);
			}
		// Every registered drill belongs to a goal, so none is left off for good.
		const named = new Set(GOALS.flatMap((g) => GOAL_MODES[g]));
		for (const id of DRILL_IDS) expect(named.has(`drill:${id}`), id).toBe(true);
	});

	it('the learner’s own switch wins over the goals', () => {
		expect(modeOn('card:listening', ['words'], { 'card:listening': true })).toBe(true);
		expect(modeOn('area:reader', ['reading'], { 'area:reader': false })).toBe(false);
	});

	it('writes the areas, Practice while a drill is on, the card types and each language’s drills', () => {
		const modes = setupModes(['zh', 'ja'], every);
		const goals: Goal[] = ['words'];
		const choice = modeChoice(modes, goals, { 'drill:translation': true, 'area:stats': false }, true);
		expect(choice.areas).toEqual({
			reader: false,
			journal: false,
			grammar: false,
			scripts: false,
			courses: true,
			stats: false,
			practice: true,
			ai: true
		});
		expect(choice.cardTypes).toEqual(['reverse']);
		expect(choice.drills('zh')).toEqual({
			'tone-pairs': false,
			'measure-words': true,
			'look-alikes': false,
			translation: true,
			'sentence-dictation': false,
			'hear-tones': false,
			'similar-words': true,
			collocations: true
		});
		expect(choice.drills('ja')).toEqual({
			conjugation: false,
			counters: true,
			'counter-readings': true,
			'look-alikes': false,
			translation: true,
			'sentence-dictation': false,
			'hear-pitch': false,
			'sound-pairs': false,
			'similar-words': true,
			collocations: true
		});
	});

	it('AI starts on whatever the goals, and the learner’s own switch wins', () => {
		const zh = setupModes(['zh'], every);
		expect(modeChoice(zh, [], {}, true).areas.ai).toBe(true);
		expect(modeChoice(zh, ['listening'], { [AI_MODE]: false }, true).areas.ai).toBe(false);
		// AI off still writes the AI drills as the goals say (Practice hides them while AI is off).
		expect(modeChoice(zh, ['words'], { [AI_MODE]: false }, true).drills('zh').translation).toBe(false);
		expect(modeChoice(zh, ['reading'], {}, true).drills('zh').translation).toBe(true);
		// Nor do they keep Practice on: Reading's only Chinese drill is translation.
		expect(modeChoice(zh, ['reading'], { [AI_MODE]: false }, true).areas.practice).toBe(false);
		expect(modeChoice(zh, ['reading'], {}, true).areas.practice).toBe(true);
	});

	it('without an AI key the AI drills do not keep Practice on, and AI stays as the learner set it', () => {
		const zh = setupModes(['zh'], every);
		expect(modeChoice(zh, ['reading'], {}, false).areas.practice).toBe(false);
		expect(modeChoice(zh, ['reading'], {}, false).areas.ai).toBe(true);
		expect(modeChoice(zh, ['reading'], {}, false).drills('zh').translation).toBe(true);
		expect(modeChoice(zh, ['words'], {}, false).areas.practice).toBe(true);
	});

	it('a stored Practice switch wins over the drills', () => {
		const zh = setupModes(['zh'], every);
		expect(modeChoice(zh, ['words'], { 'area:practice': false }, true).areas.practice).toBe(false);
	});

	it('Practice is off when no drill is on, and not written when no drill applies', () => {
		const zh = setupModes(['zh'], every);
		expect(modeChoice(zh, ['writing'], { 'drill:look-alikes': false }, true).areas.practice).toBe(false);
		// Sentence dictation applies to every profiled language: only an unprofiled one has no drill.
		const fr = setupModes(['nl'], every);
		expect('practice' in modeChoice(fr, ['words'], {}, true).areas).toBe(false);
	});
});
