import { describe, expect, it } from 'vitest';
import { previewLines } from './deleteView';

const zero = {
	workspaces: 0,
	studyEvents: 0,
	keyedRows: 0,
	books: 0,
	journalPhotos: 0,
	aiKeys: 0,
	sessions: 0,
	overlays: 0,
	sentences: 0
};

describe('previewLines', () => {
	it('words only what exists, singular and plural', () => {
		const lines = previewLines({ ...zero, workspaces: 1, studyEvents: 120, books: 2, sessions: 1 });
		expect(lines).toEqual([
			'1 workspace',
			'120 recorded reviews and study events',
			'2 books in the library, with their bookmarks and highlights',
			'1 signed-in session'
		]);
	});
	it('counts flashcards apart from the other saved items', () => {
		expect(previewLines({ ...zero, cards: 1, keyedRows: 2 })).toEqual([
			'1 flashcard, with its decks and study settings',
			'2 other saved items (notes, known words, settings)'
		]);
		expect(previewLines({ ...zero, cards: 3 })).toEqual(['3 flashcards, with their decks and study settings']);
	});
	it('counts the journal conversations', () => {
		expect(previewLines({ ...zero, journalEntries: 2, journalConversations: 1 })).toEqual([
			'2 journal entries, with their reviews',
			'1 journal conversation'
		]);
	});
	it('counts the reports of AI examples (#186)', () => {
		expect(previewLines({ ...zero, sentences: 2, exampleReports: 3 })).toEqual([
			'2 sentences they added',
			'3 reports of AI example sentences'
		]);
		expect(previewLines({ ...zero, exampleReports: 1 })).toEqual(['1 report of an AI example sentence']);
		expect(previewLines({ ...zero, pictureReports: 2 })).toEqual(['2 reports of wrong pictures']);
	});
	it('counts access tokens', () => {
		expect(previewLines({ ...zero, accessTokens: 1 })).toEqual(['1 personal access token']);
		expect(previewLines({ ...zero, accessTokens: 3 })).toEqual(['3 personal access tokens']);
	});
	it('counts the profile picture (#189)', () => {
		expect(previewLines({ ...zero, avatar: 1 })).toEqual(['The profile picture']);
		expect(previewLines({ ...zero, avatar: 0 })).toEqual(['Nothing else: there is no data in this account yet.']);
	});
	it('counts the search index of own content (#308)', () => {
		expect(previewLines({ ...zero, searchIndex: 1 })).toEqual(['1 passage in the search index of their own texts']);
		expect(previewLines({ ...zero, searchIndex: 12 })).toEqual([
			'12 passages in the search index of their own texts'
		]);
		expect(previewLines({ ...zero, ownThemes: 1 })).toEqual(['1 theme of their own']);
		expect(previewLines({ ...zero, ownThemes: 3 })).toEqual(['3 themes of their own']);
	});
	it('says so when there is nothing', () => {
		expect(previewLines(zero)).toEqual(['Nothing else: there is no data in this account yet.']);
	});
});
