// sessionResolve (#477, split out of the session controller): which cards sound their word, what the card on screen
// plays, and the session's cache of sentence segments.
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/segment.ts', () => ({ segmentBatch: vi.fn() }));

import { segmentBatch } from '#lib/api/segment.ts';
import type { SegmentMatch, Sentence } from '#lib/api/types.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { CARD_KINDS, type StudyCardKind } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';
import { fromCard } from './cardFlow';
import type { StudySessionController } from './sessionController.svelte';
import { newBook, type SessionDeps } from './sessionDeps';
import { currentAudioOf, hasWordAudio, hearsFirst, segmentOf, type Resolved } from './sessionResolve';

const item = (kind: StudyCardKind) => fromCard(build.card({ id: `c-${kind}`, kind }));
const kindsWhere = (test: (kind: StudyCardKind) => boolean) => CARD_KINDS.filter(test);

afterEach(() => {
	vi.clearAllMocks();
});

describe('hearsFirst and hasWordAudio', () => {
	it('a listening or dictation card starts from the sound', () => {
		expect(kindsWhere((kind) => hearsFirst(item(kind)))).toEqual(['listening', 'dictation']);
	});

	it('vocab, tone, reverse and the cards that start from the sound pronounce their word', () => {
		expect(kindsWhere((kind) => hasWordAudio(item(kind))).sort()).toEqual(
			['dictation', 'listening', 'reverse', 'tone', 'vocab'].sort()
		);
	});
});

describe('currentAudioOf', () => {
	const audio = { clips: [], speakText: '水', lang: 'ja', deviceVoice: true } as CardAudio;
	const deps = {} as SessionDeps;
	const showing = (shownCard: Partial<Resolved> | null) => ({ shownCard }) as unknown as StudySessionController;

	it('plays nothing without a card on screen', () => {
		expect(currentAudioOf(showing(null), deps)).toBeNull();
	});

	it("plays a speaking card's model, unless it has none", () => {
		const speaking = { item: item('speaking') };
		const model = { audio, sound: 'clip', accents: [], earlier: null } as unknown as Resolved['speaking'];
		expect(currentAudioOf(showing({ ...speaking, speaking: model }), deps)).toBe(audio);
		const none = { audio, sound: 'none', accents: [], earlier: null } as unknown as Resolved['speaking'];
		expect(currentAudioOf(showing({ ...speaking, speaking: none }), deps)).toBeNull();
		expect(currentAudioOf(showing(speaking), deps)).toBeNull();
	});

	it("plays a listening or dictation card's front, unless it has none", () => {
		const front = { audio, sound: 'clip', noSound: null } as unknown as Resolved['listening'];
		const silent = { audio, sound: 'none', noSound: 'noClip' } as unknown as Resolved['listening'];
		expect(currentAudioOf(showing({ item: item('listening'), listening: front }), deps)).toBe(audio);
		expect(currentAudioOf(showing({ item: item('dictation'), dictation: front }), deps)).toBe(audio);
		expect(currentAudioOf(showing({ item: item('listening'), listening: silent }), deps)).toBeNull();
		expect(currentAudioOf(showing({ item: item('dictation') }), deps)).toBeNull();
	});

	it('plays nothing for a card that does not sound its word', () => {
		expect(currentAudioOf(showing({ item: item('sentence') }), deps)).toBeNull();
		expect(currentAudioOf(showing({ item: item('writing') }), deps)).toBeNull();
	});
});

describe('segmentOf', () => {
	const sentence = { id: 5, hanzi: '水を飲む' } as Sentence;
	const matches = [{ start: 0 }] as unknown as SegmentMatch[];
	const controller = {} as StudySessionController;

	it('asks the segmenter once per sentence for the session', async () => {
		vi.mocked(segmentBatch).mockResolvedValue(matches);
		const deps = { book: newBook() } as SessionDeps;
		await expect(segmentOf(controller, deps, 'ja', sentence)).resolves.toBe(matches);
		await expect(segmentOf(controller, deps, 'ja', sentence)).resolves.toBe(matches);
		expect(segmentBatch).toHaveBeenCalledTimes(1);
		expect(segmentBatch).toHaveBeenCalledWith('ja', '水を飲む');
	});

	it('forgets a failed request, so the next showing asks again', async () => {
		vi.mocked(segmentBatch).mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(matches);
		const deps = { book: newBook() } as SessionDeps;
		await expect(segmentOf(controller, deps, 'ja', sentence)).rejects.toThrow('offline');
		expect(deps.book.segmentCache.has(sentence.id)).toBe(false);
		await expect(segmentOf(controller, deps, 'ja', sentence)).resolves.toBe(matches);
		expect(segmentBatch).toHaveBeenCalledTimes(2);
	});
});
