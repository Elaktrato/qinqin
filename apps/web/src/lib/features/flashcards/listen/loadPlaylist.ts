// The words and voices of hands-free listening: the workspace's reviewed cards with their schedules, picked by
// playlist.ts, and the new words it may introduce (newWords.ts); each word made ready (its entry, recordings, meaning and sentence) just before it plays; and what one
// step says, through the session's shared player and its voice order (recording, AI voice, the server's natural
// voice, the device voice: lib/audio/player.ts).

import type { Session } from '#lib/context/session.svelte.ts';
import { resolveAudio } from '#lib/api/audio.ts';
import { activate, headwordClips } from '#lib/audio/button.ts';
import { naturalReading } from '#lib/audio/cue.ts';
import { readAudioSettings } from '#lib/audio/settings.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { getEntryOrOffline } from '#lib/offline/fallback.ts';
import { isBuriedOn } from '#lib/studycore/bury.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { scheduleIndex } from '#lib/studycore/scheduler.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import { buildVocabFaces, cardDictionaries } from '../cards/cardView';
import { loadNewWords } from './newWords';
import { pickListenItems, type ListenCard, type ListenItem, type NewWord } from './playlist';
import type { PreparedWord, SayRequest } from './runner.svelte';
import { spokenMeaning, spokenSentence, spokenWord } from './spoken';

/** The words a listening session may play: the reviewed ones (playlist.ts) and the new ones it may introduce. */
export interface ListenWords {
	reviewed: ListenItem[];
	fresh: NewWord[];
}

/**
 * loadListenItems: the workspace's reviewed words a listening session plays (playlist.ts), at most max, and up to
 * maxNew new words (newWords.ts; none when they cannot be read).
 */
export async function loadListenItems(
	session: Session,
	workspace: { id: number; language: string },
	max: number,
	maxNew: number
): Promise<ListenWords> {
	const workspaceId = workspace.id;
	const data = await loadStudyHistory(session.study, workspaceId, {});
	const weights = activeWeights(data) ?? DEFAULT_W;
	const now = Date.now();
	const ctx = contextForData(session.zone, data, workspaceId, now);
	const today = ctx.day.today(now);
	const index = scheduleIndex(data.cards, data.reviews, weights, ctx.clock);
	const decks = new Set([GENERAL_DECK_ID, ...data.decks.map((d) => d.id)]);
	const cards: ListenCard[] = [];
	for (const card of data.cards) {
		if (!card.deckIds.some((id) => decks.has(id))) continue;
		cards.push({
			entryId: card.entryId,
			...(card.written ? { written: card.written } : {}),
			...(card.reading ? { reading: card.reading } : {}),
			due: index.get(card.id)?.due ?? null,
			suspended: isSuspended(card),
			buried: isBuriedOn(card, today)
		});
	}
	return { reviewed: pickListenItems(cards, now, max), fresh: await loadNewWords(session, workspace, data, maxNew) };
}

/**
 * prepareListenWord: one word made ready to be read: its entry (the kept offline copy when the server is out of
 * reach), its recordings when online, the meaning the card's answer shows (the workspace's dictionary order and
 * hidden dictionaries, the card's pinned reading) and its first example sentence.
 */
export async function prepareListenWord(
	session: Session,
	online: boolean,
	workspaceId: number,
	item: ListenItem
): Promise<PreparedWord | null> {
	const entry = await getEntryOrOffline(item.entryId, (id) => session.offlineDictionaries.entry(id, session.user));
	// Without its recordings (offline, or the lookup failed) the word is still read, by a voice.
	const res = online
		? await resolveAudio(session.caches.audio, [item.entryId]).then(
				(got) => got[String(item.entryId)],
				() => undefined
			)
		: undefined;
	const dicts = cardDictionaries(
		session.workspaces.list,
		workspaceId,
		session.workspaces.current,
		session.dictionaries.view
	);
	const faces = buildVocabFaces(entry, null, entry.language, item.reading, dicts);
	const text = spokenWord(entry, item.reading);
	const meaning = spokenMeaning(faces.back.glosses);
	if (text === '') return null;
	// The natural voice reads a Chinese word with its pinyin (a kana language speaks its reading as the text).
	const reading = profileOf(entry.language).kana ? undefined : naturalReading(entry.readings, item.reading);
	return {
		item,
		written: item.written ?? entry.written,
		word: {
			text,
			lang: entry.language,
			// A German noun is said with its article: a recording of the bare word would leave the article out.
			clips: text === entry.written || profileOf(entry.language).kana ? headwordClips(res ?? null) : [],
			...(reading ? { reading } : {})
		},
		meaning,
		sentence: spokenSentence(entry.sentences ?? [], meaning?.lang)
	};
}

/**
 * sayWith: one step said through the session's player: the word's recordings first, then the voices in their order
 * (the AI voice while online and on, the server's natural voice when it speaks the language, the device voice when
 * the workspace allows it for its studied language, always for a meaning or translation in another language).
 */
export function sayWith(session: Session, online: boolean, request: SayRequest): Promise<void> {
	const workspace = session.workspaces.current;
	const settings = readAudioSettings(workspace?.settings);
	// "Use the device voice" is about the studied words: a meaning or translation in another language may use it.
	const deviceVoice = settings.deviceVoice || request.lang !== workspace?.language;
	return activate(
		session.player,
		{
			clips: online ? (request.clips ?? []) : [],
			speakText: request.text,
			deviceVoice,
			ai: session.aiVoice.on && online,
			// Before the server's answer is known the player may still try its natural voice.
			natural: session.naturalVoice.usable(request.lang) || session.naturalVoice.mayTry(request.lang),
			...(request.reading ? { reading: request.reading } : {})
		},
		request.lang
	);
}
