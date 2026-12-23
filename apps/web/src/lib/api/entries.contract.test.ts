import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/entry.json';
import editFx from '../../../../../docs/contracts/dictionary/edit.json';
import { EntryBasesCache } from '#lib/context/caches.ts';
import { updateEntry } from './edit';
import { answerWith, keys, members, requestOf } from '#lib/testing/contract.ts';
import { addSentence, getCharsUnderRadical, getEntry, putSentenceTranslation, removeSentence } from './entries';
import type {
	Badge,
	Entry,
	EntryBase,
	EntryCharacter,
	Reading,
	SearchLevel,
	Sentence,
	SenseGroup,
	SenseView
} from './types';

// docs/contracts/dictionary/entry.json (compared with a live server by contract_dictionary_test.go): the entry
// answers decode unchanged through entries.ts, and every member is one the client's types declare or named unread.
const BASE_UNREAD = ['updatedAt', 'deletedAt'];
const BASE = {
	id: true,
	language: true,
	kind: true,
	written: true,
	readings: true,
	attrs: true,
	radicalId: true
} as const;

function checkBase(b: EntryBase) {
	expect(keys(b)).toEqual(members<EntryBase>(BASE, BASE_UNREAD));
	for (const r of b.readings)
		expect(keys(r)).toEqual(members<Reading>({ type: true, value: true, plain: true, ord: true }));
}

function checkSentence(s: Sentence) {
	// credit, source and translationAi: only when they apply (a pack sentence, a sentence from the reader, an AI translation).
	expect(keys(s)).toEqual(
		members<Sentence>(
			{
				id: true,
				entryId: true,
				sourcePack: true,
				userId: true,
				hanzi: true,
				pinyin: true,
				translation: true,
				ai: true,
				credit: false,
				source: false,
				translationAi: false
			},
			BASE_UNREAD
		)
	);
}

function checkEntry(e: Entry, pri: boolean) {
	expect(keys(e)).toEqual(
		members<Entry>(
			{
				...BASE,
				badges: true,
				variants: true,
				sentences: true,
				senses: true,
				forms: true,
				senseGroups: true,
				characters: true,
				pictureTargets: true,
				corrections: false,
				grammar: true
			},
			BASE_UNREAD
		)
	);
	for (const r of e.readings)
		expect(keys(r)).toEqual(members<Reading>({ type: true, value: true, plain: true, ord: true }));
	for (const f of e.forms ?? []) expect(keys(f)).toEqual(['flags', 'text', ...(pri ? ['pri'] : [])].sort());
	for (const s of e.senses) {
		expect(keys(s)).toEqual(
			members<SenseView>({
				dictionaryId: true,
				dictionaryName: true,
				packId: true,
				license: true,
				attribution: true,
				gloss: true,
				glossLanguage: true
			})
		);
	}
	for (const g of e.senseGroups ?? []) {
		expect(keys(g)).toEqual(
			members<SenseGroup>({
				dictionaryId: true,
				dictionaryName: true,
				packId: true,
				license: true,
				attribution: true,
				pos: true,
				tags: true,
				glosses: true,
				xrefs: true,
				glossLanguage: true,
				rich: false,
				scope: false,
				corrected: false,
				correctionId: false
			})
		);
	}
	for (const b of e.badges)
		expect(keys(b)).toEqual(members<Badge>({ schemeId: true, schemeName: true, levelName: true, derived: true }));
	for (const v of e.variants) checkBase(v);
	for (const s of e.sentences) checkSentence(s);
	for (const c of e.characters ?? []) {
		expect(keys(c)).toEqual(
			members<EntryCharacter>({
				id: true,
				written: true,
				reading: true,
				gloss: true,
				radical: true,
				strokes: true,
				levels: true
			})
		);
		for (const l of c.levels) expect(keys(l)).toEqual(members<SearchLevel>({ scheme: true, level: true }));
	}
}

describe('dictionary entry.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('getEntry() returns each entry answer unchanged', async () => {
		const answers: [Entry, boolean][] = [
			[fx.character.answer, false],
			[fx.word.answer, false],
			[fx.japaneseWord.answer, true],
			[fx.variants.answer, false]
		];
		for (const [answer, pri] of answers) {
			const fetchMock = answerWith(answer);
			expect(await getEntry(answer.id)).toEqual(answer);
			expect(requestOf(fetchMock).url.pathname).toBe(`/api/entries/${answer.id}`);
			checkEntry(answer, pri);
		}
		// Each part shows its element: an own sentence, a word's character, variants, a ranked form.
		expect(fx.character.answer.sentences).toHaveLength(1);
		expect(fx.word.answer.characters).toHaveLength(1);
		expect(fx.variants.answer.variants).toHaveLength(2);
	});

	it('getCharsUnderRadical() returns the entry bases', async () => {
		const answer: EntryBase[] = fx.charsUnderRadical.answer;
		const fetchMock = answerWith(answer);
		expect(await getCharsUnderRadical(9)).toEqual(answer);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/entries/9/chars');
		for (const b of answer) checkBase(b);
	});

	it('the sentence routes answer the sentence', async () => {
		const added: Sentence = fx.addSentence.answer;
		const translated: Sentence = fx.sentenceTranslation.answer;
		const fetchMock = answerWith(added, translated, undefined);
		expect(await addSentence(4, '你好。')).toEqual(added);
		expect(await putSentenceTranslation(4, 1, 'Hello.')).toEqual(translated);
		await removeSentence(4, 1);
		expect(
			[0, 1, 2].map((n) => `${requestOf(fetchMock, n).method} ${requestOf(fetchMock, n).url.pathname}`)
		).toEqual([
			'POST /api/entries/4/sentences',
			'PUT /api/entries/4/sentences/1/translation',
			'DELETE /api/entries/4/sentences/1'
		]);
		expect(requestOf(fetchMock, 1).body).toEqual({ translation: 'Hello.' });
		checkSentence(added);
		checkSentence(translated);
	});
});

describe('dictionary edit.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('updateEntry() returns the patched entry, an entry answer like any other', async () => {
		const answer: Entry = editFx.edit.answer;
		const fetchMock = answerWith(answer);
		const patch = { written: '好', readings: [{ type: 'pinyin', value: 'hǎo' }] };
		expect(await updateEntry(new EntryBasesCache(), 4, patch)).toEqual(answer);
		expect(requestOf(fetchMock)).toMatchObject({ method: 'PUT', body: patch });
		checkEntry(answer, false);
		// A reading sent as {type, value} reads back plain "" (docs/contracts/overlays/README.md).
		expect(answer.readings).toEqual([{ type: 'pinyin', value: 'hǎo', plain: '', ord: 0 }]);
	});
});
