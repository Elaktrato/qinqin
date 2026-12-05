import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../../docs/contracts/cards/read-sentence.json';
import type { SegmentMatch } from '#lib/api/types.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { planSentenceSave } from '#lib/features/reader/savedSentences.ts';
import { MAX_TRANSLATION_RUNES, cleanTranslation, readSentenceOf, unknownWords } from './readSentence';

// docs/contracts/cards/read-sentence.json (#184, Read the sentence): the
// translation rule (the server's too), making a read card, the sentence a card
// shows and the words its back lists.
describe('read-sentence contract: translation', () => {
	it('has the same limit', () => {
		expect(MAX_TRANSLATION_RUNES).toBe(fixture.limits.translationRunes);
	});
	for (const c of fixture.translation) {
		it(c.name, () => {
			const got = cleanTranslation(c.in);
			if ('error' in c && c.error) expect(got).toEqual({ ok: false, error: c.error });
			else expect(got).toEqual({ ok: true, text: c.out });
		});
	}
});

describe('read-sentence contract: plan', () => {
	for (const c of fixture.plan) {
		it(c.name, () => {
			expect(
				planSentenceSave({
					kind: 'read',
					entryId: c.entryId,
					entryKind: c.entryKind,
					text: c.text,
					sentences: c.sentences,
					cards: c.cards as StudyCard[]
				})
			).toEqual(c.want);
		});
	}
});

describe('read-sentence contract: show', () => {
	for (const c of fixture.show) {
		it(c.name, () => {
			const card = c.sentenceId === null ? {} : { sentenceId: c.sentenceId };
			expect(readSentenceOf(card, c.sentences)?.id ?? null).toBe(c.want);
		});
	}
});

describe('read-sentence contract: words', () => {
	for (const c of fixture.words) {
		it(c.name, () => {
			const index = {
				scores: new Map(Object.entries(c.index.scores).map(([id, score]) => [Number(id), score as number])),
				carded: new Set(c.index.carded),
				marks: new Set(c.index.marks)
			};
			const matches = c.matches.map((m) => ({ lemma: m.surface, reason: '', ...m })) as unknown as SegmentMatch[];
			expect(unknownWords(matches, index, c.threshold)).toEqual(c.want);
		});
	}
});
