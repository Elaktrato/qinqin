// The drills the Practice area offers (docs/contracts/drills/README.md, "Adding a drill"). DRILLS holds the
// registered drills, the same ids as the core's DRILL_IDS (a test checks it); a drill's builder adds its definition
// here and its languages in ./applies.ts. The sample drill is a test harness: it is offered only on a device whose
// developer flag names it (DOM tests and the e2e suite set it), its events count nowhere on the server (it is not
// registered), and it shows the whole path in a real browser before the first drill exists.

import type { DrillDef } from './types';
import { affixesDrill } from './affixes/affixesDrill';
import { articlesDrill } from './articles/articlesDrill';
import { aspectPairsDrill } from './aspectPairs/aspectPairsDrill';
import { caseEndingsDrill } from './caseEndings/caseEndingsDrill';
import { classifiersDrill } from './classifiers/classifiersDrill';
import { collocationsDrill } from './collocations/collocationsDrill';
import { gendersDrill } from './genders/gendersDrill';
import { pluralsDrill } from './plurals/pluralsDrill';
import { verbFormsDrill } from './verbForms/verbFormsDrill';
import { casesDrill } from './cases/casesDrill';
import { adjectiveEndingsDrill } from './adjectiveEndings/adjectiveEndingsDrill';
import { separableVerbsDrill } from './separableVerbs/separableVerbsDrill';
import { wordOrderDrill } from './wordOrder/wordOrderDrill';
import { particlesDrill } from './particles/particlesDrill';
import { politeFormsDrill } from './politeForms/politeFormsDrill';
import { numberReadingsDrill } from './numberReadings/numberReadingsDrill';
import { devDrillIds } from './applies';
import { hearPitchDrill } from './hearPitch/hearPitchDrill';
import { hearTonesDrill } from './hearTones/hearTonesDrill';
import { soundPairsDrill } from './soundPairs/soundPairsDrill';
import { similarWordsDrill } from './similarWords/similarWordsDrill';
import { conjugationDrill } from './conjugation/conjugationDrill';
import { sentenceDictationDrill } from './dictation/dictationDrill';
import { counterReadingsDrill, countersDrill, measureWordsDrill } from './counters/counterDrills';
import { lookAlikeDrill } from './lookAlikes/lookAlikeDrill';
import { sampleDrill } from './sample/sampleDrill';
import { tonePairDrill } from './tonePairs/tonePairDrill';
import { translationDrill } from './translation/translationDrill';

/** The registered drills, in the order the list shows them. */
export const DRILLS: readonly DrillDef[] = Object.freeze<DrillDef[]>([
	tonePairDrill, // #180
	conjugationDrill, // #178
	measureWordsDrill, // #179
	countersDrill, // #179
	counterReadingsDrill, // #179
	lookAlikeDrill, // #228
	translationDrill, // #307
	sentenceDictationDrill, // dictation of saved sentences
	hearTonesDrill, // contract 211
	hearPitchDrill, // contract 211
	soundPairsDrill, // hear a word among two or three that differ in one sound (ko, de, ru, es, pt, ja)
	similarWordsDrill, // the word of a similar meaning that fits a sentence (知道 · 认识, wissen · kennen)
	articlesDrill, // der, die or das (German)
	gendersDrill, // the gender of a Russian noun (#722), a Portuguese or Spanish noun's article (#746, #207)
	aspectPairsDrill, // a Russian verb's aspect partner (#722)
	caseEndingsDrill, // a Russian noun's case in a short sentence (#722)
	pluralsDrill, // a Portuguese, Spanish or German noun's plural (#746, #207)
	verbFormsDrill, // a Portuguese or Spanish verb's form for a person and tense (#746, #207)
	affixesDrill, // a Malay verb's prefix (meN-, di-, ber-) in a sentence
	classifiersDrill, // a Malay noun's counting word (orang, ekor, buah …)
	particlesDrill, // a Korean noun's subject, topic or object particle in a short frame (#209)
	politeFormsDrill, // a Korean verb's polite present or past (#209)
	numberReadingsDrill, // a Korean number with its counter, native or Sino-Korean (#209)
	casesDrill, // a German noun's definite article in a case frame (mit dem Hund)
	adjectiveEndingsDrill, // a German adjective's ending after der, ein or no article
	separableVerbsDrill, // the right sentence with a German separable or inseparable verb
	wordOrderDrill, // a German sentence's blocks put in order
	collocationsDrill // the partner of a word in a typical phrase (the languages with a collocation pack)
]);

/** devDrills: the harness drills this device's developer flag names. */
export function devDrills(storage: Pick<Storage, 'getItem'> | null): DrillDef[] {
	return devDrillIds(storage).length > 0 ? [sampleDrill] : [];
}

/** availableDrills: the drills that apply to a language (the registered ones, then the flagged harness). */
export function availableDrills(language: string, storage: Pick<Storage, 'getItem'> | null): DrillDef[] {
	return [...DRILLS, ...devDrills(storage)].filter((d) => d.appliesTo(language));
}
