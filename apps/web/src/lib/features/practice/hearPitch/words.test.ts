import { describe, expect, it } from 'vitest';
import type { EntryWithPitch } from '#lib/api/pitch.ts';
import type { PitchKind } from '#lib/pitch/pitch.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { addWords, deckEntryIds, MAX_DECK_ENTRIES, pitchItems, PITCH_WORDS, wordOf, type PitchWords } from './words';

const SOURCE = { packId: 'p', name: 'P', license: 'CC0-1.0' };

function row(
	id: number,
	written: string,
	reading: string,
	morae: string[],
	downsteps: number[],
	kinds: PitchKind[],
	readings = 1
): EntryWithPitch {
	return {
		base: {
			id,
			language: 'ja',
			kind: 'word',
			written,
			readings: Array.from({ length: readings }, (_, i) => ({
				type: 'kana',
				value: reading,
				plain: reading,
				ord: i
			})),
			attrs: {},
			radicalId: null
		},
		pitch:
			downsteps.length === 0
				? []
				: [
						{
							reading,
							morae,
							accents: downsteps.map((d, i) => ({ downstep: d, kind: kinds[i], pattern: 'x' })),
							source: SOURCE
						}
					]
	};
}

const SAKURA = row(1, '桜', 'さくら', ['さ', 'く', 'ら'], [0], ['heiban']);
const HASHI = row(2, '橋', 'はし', ['は', 'し'], [2], ['odaka']);
const ME = row(3, '目', 'め', ['め'], [1], ['atamadaka']);
const NONE = row(4, '無', 'む', ['む'], [], []);

describe('wordOf', () => {
	it('takes the first reading with a pitch and its first kind', () => {
		expect(wordOf(HASHI, true)).toMatchObject({
			entryId: 2,
			reading: 'はし',
			downsteps: [2],
			kind: 'odaka',
			speak: '橋',
			fromDeck: true
		});
	});
	it('speaks the reading when the entry has more than one kana reading', () => {
		expect(wordOf(row(5, '上手', 'じょうず', ['じょ', 'う', 'ず'], [3], ['odaka'], 2), false)?.speak).toBe(
			'じょうず'
		);
	});
	it('skips a word without pitch and one of a single mora', () => {
		expect(wordOf(NONE, true)).toBeNull();
		expect(wordOf(ME, true)).toBeNull();
	});
});

describe('addWords and pitchItems', () => {
	it('sorts words into kinds, deck words first, and rotates by the answers so far', () => {
		const deck = addWords(new Map(), [HASHI], true);
		const level = addWords(
			new Map(),
			[SAKURA, HASHI, row(6, '箸', 'はし', ['は', 'し'], [1], ['atamadaka'])],
			false
		);
		const answer = (item: string): DrillAnswer => ({ drill: 'hear-pitch', item }) as DrillAnswer;
		const items = pitchItems(deck, level, [
			answer('heiban'),
			answer('odaka'),
			{ drill: 'tone-pairs', item: 'odaka' } as DrillAnswer
		]);
		expect(items.map((i) => i.key)).toEqual(['heiban', 'atamadaka', 'odaka']);
		expect(items[2].data?.words.map((w) => w.entryId)).toEqual([2]);
		expect(items[0].data?.next).toBe(0); // 1 answer, 1 word
	});
	it('keeps PITCH_WORDS level words a kind', () => {
		const many = Array.from({ length: PITCH_WORDS + 3 }, (_, i) =>
			row(100 + i, 'x', 'さくら', ['さ', 'く', 'ら'], [0], ['heiban'])
		);
		const words: PitchWords = addWords(new Map(), many, false);
		expect(words.get('heiban')).toHaveLength(PITCH_WORDS);
	});
});

describe('deckEntryIds', () => {
	it('lists the newest cards first, each entry once, at most MAX_DECK_ENTRIES', () => {
		const card = (entryId: number, createdAt: string) => ({ entryId, createdAt }) as StudyCard;
		expect(deckEntryIds([card(1, '2026-01-01'), card(2, '2026-02-01'), card(1, '2026-03-01')])).toEqual([1, 2]);
		const lots = Array.from({ length: MAX_DECK_ENTRIES + 5 }, (_, i) =>
			card(i + 1, `2026-01-01T00:00:${String(i % 60).padStart(2, '0')}Z`)
		);
		expect(deckEntryIds(lots)).toHaveLength(MAX_DECK_ENTRIES);
	});
});
