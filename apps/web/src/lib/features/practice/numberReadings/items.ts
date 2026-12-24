// The items of the number drill (drill id `number-readings`, Korean plan K19; docs/contracts/drills/README.md, "Grammar
// drills"): every counter of the Korean drill data with each of its numbers, in passes (each counter's first number,
// then each counter's second …). A question shows the number in digits with its counter (사과 3개, 3층) and asks how
// it is read: the right reading (native before 개, 명, 살, 시 …: 세 개; Sino-Korean before 분, 원, 층, 월, 일, 개월:
// 삼 층; the months 유월 and 시월), the other system's reading, the native number's whole form where it differs from
// the form before a counter (셋 개, 스물 살) and, for June and October, the month as it is not said (육월, 십월), in an
// order fixed by the item. From 20 up a native count (스무 개, 스물네 명) gets no Sino-Korean reading to choose: Seoul
// speech often counts things that high in Sino-Korean (이십 명), so it would not be wrong; ages keep it (이십 살 is
// wrong, the Sino-Korean age counter is 세). Below 6 a count of months offers no native reading (세 개월, 두세 개월 are
// heard in speech for small amounts), so it has no item; the data asks 개월 from 6 up. The item is
// `<counter>:<number>`.

import { stableOrder } from '../grammarData/drillData';
import type { KoreanCounter, KoreanDrillData, NumberSystem } from '../grammarData/korean';
import type { DrillItem } from '../types';
import { monthName, nativeNumber, sinoNumber } from './numbers';

export const NUMBER_READINGS_DRILL = 'number-readings';

/** The counter of the months: written with its number as one word (삼월, 유월). */
const MONTH = '월';
/** The counter of ages, whose Sino-Korean reading stays wrong past 20 (the Sino-Korean ages take 세). */
const AGE = '살';
/** The first native count whose Sino-Korean reading is no longer offered as wrong (except for ages). */
const SINO_SAID_FROM = 20;
/** The counter of a number of months, and the first count whose native reading (여섯 개월) is wrong, not colloquial. */
const MONTHS_COUNT = '개월';
const NATIVE_WRONG_FROM = 6;

export interface NumberItemData {
	/** What the question shows: the context word, the number in digits and the counter (사과 3개, 지하철로 5분). */
	shown: string;
	system: NumberSystem;
	answer: string;
	choices: string[];
}

const spaced = (number: string | null, counter: string): string | null =>
	number === null ? null : `${number} ${counter}`;

/** numberReading: how a number is read before a counter of the data. */
export function numberReading(counter: Pick<KoreanCounter, 'counter' | 'system'>, n: number): string | null {
	if (counter.system === 'native') return spaced(nativeNumber(n, true), counter.counter);
	if (counter.counter === MONTH) return monthName(n);
	return spaced(sinoNumber(n), counter.counter);
}

/** numberChoices: the right reading and the wrong ones (distinct, the right first). */
export function numberChoices(counter: Pick<KoreanCounter, 'counter' | 'system'>, n: number): string[] {
	const right = numberReading(counter, n);
	if (right === null) return [];
	const c = counter.counter;
	const sino = c === MONTH ? `${sinoNumber(n)}${MONTH}` : spaced(sinoNumber(n), c);
	const sinoSaidToo = counter.system === 'native' && n >= SINO_SAID_FROM && c !== AGE;
	if (c === MONTHS_COUNT && n < NATIVE_WRONG_FROM) return [right];
	const wrong = [
		counter.system === 'native' ? (sinoSaidToo ? null : sino) : spaced(nativeNumber(n, true), c),
		spaced(nativeNumber(n, false), c),
		// 육월, 십월: the months 6 and 10 as their numbers are read elsewhere.
		counter.system === 'sino' ? sino : null
	];
	return [...new Set([right, ...wrong.filter((w): w is string => w !== null)])];
}

/** numberItems: each counter's numbers, in passes. */
export function numberItems(data: Pick<KoreanDrillData, 'counters'>): DrillItem<NumberItemData>[] {
	const out: DrillItem<NumberItemData>[] = [];
	const longest = Math.max(0, ...data.counters.map((c) => c.numbers.length));
	for (let i = 0; i < longest; i++) {
		for (const counter of data.counters) {
			const n = counter.numbers[i];
			if (n === undefined) continue;
			const choices = numberChoices(counter, n);
			if (choices.length < 2) continue;
			const key = `${counter.counter}:${n}`;
			out.push({
				key,
				data: {
					shown: `${counter.context === '' ? '' : `${counter.context} `}${n}${counter.counter}`,
					system: counter.system,
					answer: choices[0],
					choices: stableOrder(choices, key)
				}
			});
		}
	}
	return out;
}

/** isRight: the pick is the number's reading. */
export const isRight = (data: NumberItemData, picked: string): boolean => picked === data.answer;
