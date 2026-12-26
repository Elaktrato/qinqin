// The Practice area (/practice, docs/contracts/drills/): no widgets yet; the drills' own data is credited here (the
// measure-word and counter drills, #179: the project's counters table and its corrections to CC-CEDICT's measure
// words, server/internal/counters/table; the look-alike sets, #228, lib/features/practice/lookAlikes/data; the
// Russian grammar drills' aspect pairs, sentence frames and skip list, #722, the Portuguese ones' articles, person
// cues and skip lists, #746, the Spanish ones', #207, the Malay prefix sentences and counting words, and the Korean
// drills' frames, verbs and counters, #209,
// lib/features/practice/grammarData; the sound-pair drill's contrasts and word sets, lib/features/practice/soundPairs; the similar-words groups,
// lib/features/practice/similarWords).
import type { FeatureDef } from '#lib/features/index.ts';
import { t } from '#lib/i18n/index.ts';

export const practiceDef: FeatureDef = Object.freeze({
	sources: [
		{
			name: 'qinqin counters and measure words',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.counters');
			}
		},
		{
			name: 'qinqin look-alike sets',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.lookAlikes');
			}
		},
		{
			name: 'qinqin Russian grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.grammarDrills');
			}
		},
		{
			name: 'qinqin Portuguese grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.ptGrammarDrills');
			}
		},
		{
			name: 'qinqin Spanish grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.esGrammarDrills');
			}
		},
		{
			name: 'qinqin French grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.frGrammarDrills');
			}
		},
		{
			name: 'qinqin Italian grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.itGrammarDrills');
			}
		},
		{
			name: 'qinqin Malay grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.msGrammarDrills');
			}
		},
		{
			name: 'qinqin Korean grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.koGrammarDrills');
			}
		},
		{
			name: 'qinqin German grammar drills',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.deGrammarDrills');
			}
		},
		{
			name: 'qinqin sound pairs',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.soundPairs');
			}
		},
		{
			name: 'qinqin similar words',
			url: 'https://github.com/Elaktrato/qinqin',
			license: 'CC BY-SA 4.0',
			attribution: 'qinqin contributors, CC BY-SA 4.0',
			get notice() {
				return t('sources.credit.similarWords');
			}
		}
	]
});
