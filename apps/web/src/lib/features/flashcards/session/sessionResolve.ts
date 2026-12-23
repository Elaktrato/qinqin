// How the study session turns a queue item into a card it can show (#101): the item's eligibility, its sentence, its
// cloze blanks, a listening, dictation or speaking card's sound, and the sound of the card on screen. Split out of
// sessionController.svelte.ts (#477); the controller keeps the state and calls these with itself.
import { hasHanScript, inHanScript, readHanScript, type HanScript } from '#lib/languages/hanScript.ts';
import { loadStrokeData } from '#lib/writing/strokeData.ts';
import { resolveAudio, type AudioResolution } from '#lib/api/audio.ts';
import { segmentBatch } from '#lib/api/segment.ts';
import { headwordClips } from '#lib/audio/button.ts';
import { withShownWritten } from '#lib/features/flashcards/cards/cardView.ts';
import { cardAudio } from '#lib/audio/cue.ts';
import type { Entry, SegmentMatch, Sentence } from '#lib/api/types.ts';
import { getEntryPitch } from '#lib/api/pitch.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { accentPatterns } from '#lib/pitch/answer.ts';
import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';
import type { KeptTake } from '#lib/speaking/recordings.ts';
import {
	listeningAudio,
	listeningSound,
	voiceReady,
	type ListeningSound,
	type NoSound
} from '#lib/features/flashcards/cards/listening.ts';
import { getHomophones } from '#lib/api/homophones.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { readSentenceOf } from '#lib/features/flashcards/cards/readSentence.ts';
import {
	clozeDistractorPool,
	isEligible,
	saladRotates,
	saladSentence,
	reviewCountFor,
	tierForCard,
	type FlowItem
} from '#lib/features/flashcards/session/cardFlow.ts';
import {
	acceptedClozeAnswers,
	clozeCandidates,
	clozeMode,
	pickDistractors,
	resolveClozeShowing,
	type ClozeMode,
	type ClozePrompt
} from '#lib/exercises/cloze.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import { shuffleTokens, type SaladTier } from '#lib/exercises/wordSalad.ts';
import { usableChars } from '#lib/exercises/writing.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';

/**
 * A queue item once it can be shown: its entry is loaded and its kind
 * is eligible for the word. Sentence cards carry their sentence,
 * writing cards the characters that have stroke data.
 */
export interface Resolved {
	item: FlowItem;
	entry: Entry;
	sentence: Sentence | null;
	chars: string[];
	tier: SaladTier;
	seed: string;
	/** Cloze: the shown sentence, its prompt, answer mode, choices and accepted answers. */
	cloze?: {
		sentence: Sentence;
		prompt: ClozePrompt;
		mode: ClozeMode;
		choices: string[];
		accepted: Set<string>;
	};
	/** Listening (#135): the word's sound, what the front can play, and why it cannot. */
	listening?: { audio: CardAudio; sound: ListeningSound; noSound: NoSound | null };
	/** Dictation (#229): the same sound as a listening card. */
	dictation?: { audio: CardAudio; sound: ListeningSound; noSound: NoSound | null };
	/** Speaking (#136): the model (a listening card's sound), the pitch accents (Japanese) and the first kept take. */
	speaking?: { audio: CardAudio; sound: ListeningSound; accents: PitchAccentPattern[]; earlier: KeptTake | null };
}

// Vocab, tone and reverse cards pronounce their word (reverse only after the reveal); a listening card's front
// is its word's sound (#135), and so is a dictation card's (#229).
export function hasWordAudio(item: FlowItem): boolean {
	return item.kind === 'vocab' || item.kind === 'tone' || item.kind === 'reverse' || hearsFirst(item);
}

/** A card whose front is its word's sound: listening (#135) and dictation (#229). */
export function hearsFirst(item: FlowItem): boolean {
	return item.kind === 'listening' || item.kind === 'dictation';
}

/** currentAudioOf: what the card on screen plays (a speaking card's model, a listening or dictation front, a word). */
export function currentAudioOf(c: StudySessionController, d: SessionDeps): CardAudio | null {
	return c.shownCard !== null && c.shownCard.item.kind === 'speaking'
		? c.shownCard.speaking !== undefined && c.shownCard.speaking.sound !== 'none'
			? c.shownCard.speaking.audio
			: null
		: c.shownCard !== null && hearsFirst(c.shownCard.item)
			? (c.shownCard.listening ?? c.shownCard.dictation) !== undefined &&
				(c.shownCard.listening ?? c.shownCard.dictation)?.sound !== 'none'
				? ((c.shownCard.listening ?? c.shownCard.dictation)?.audio ?? null)
				: null
			: c.shownCard !== null && hasWordAudio(c.shownCard.item)
				? cardAudio(
						c.shownCard.entry,
						c.audioMap[String(c.shownCard.item.entryId)],
						c.audioSettings,
						d.session.aiVoice.on && d.app.offline.online,
						d.session.naturalVoice.usable(c.shownCard.entry.language)
					)
				: null;
}

/** The card kinds drawn with the stored written form, whatever the script: the writing pad and the sentence cards. */
const SCRIPT_KEEPS: ReadonlySet<string> = new Set(['writing', 'sentence', 'cloze', 'read']);

/** The Chinese script of the session's workspace (simplified elsewhere and for other languages). */
function sessionScript(c: StudySessionController, d: SessionDeps): HanScript {
	const ws = d.session.workspaces.list.find((w) => w.id === c.sessionWorkspaceId);
	return ws !== undefined && hasHanScript(ws.language) ? readHanScript(ws.settings) : 'simplified';
}

/**
 * resolveItem decides whether an item can be shown now and gathers
 * what its card needs. Null means ineligible: the item is dropped from
 * this session, and a virtual one is never created.
 */
export async function resolveItem(
	c: StudySessionController,
	d: SessionDeps,
	item: FlowItem,
	entry: Entry
): Promise<Resolved | null> {
	// Every face shows the card's kana snapshot when it is a reading (a
	// starter deck's kana row), like the deck list.
	entry = withShownWritten(entry, item.card?.written ?? item.written);
	// A learner who chose traditional characters (the workspace's script, set in the course or Settings) sees the
	// word in them; the writing card keeps the stroke data's form, and sentence cards their sentence's words.
	if (!SCRIPT_KEEPS.has(item.kind)) entry = inHanScript(entry, sessionScript(c, d));
	const language = c.sessionLanguage || entry.language;
	const now = new Date();
	const history = [...c.reviews, ...c.sessionReviews];
	const base: Resolved = {
		item,
		entry,
		sentence: null,
		chars: [],
		tier: 0,
		seed: item.cardId
	};

	switch (item.kind) {
		case 'vocab':
			return base;
		case 'sentence': {
			// Word salad rotates through the word's sentences, the learner's own first (saladSentence).
			const cardId = item.virtual ? null : item.cardId;
			const recorded = reviewCountFor(cardId, history);
			// A later sentence card of the word keeps its own sentence (saladRotates).
			const pinned =
				item.card !== null && item.card.sentenceId !== undefined && !saladRotates(item.card, c.cards)
					? item.card.sentenceId
					: undefined;
			const sentence = saladSentence(entry.sentences, recorded, item.saladSentenceId ?? pinned);
			if (!isEligible('sentence', entry, { language, hasSentence: sentence !== null })) {
				return null;
			}
			const shown = sentence === null ? item : { ...item, saladSentenceId: sentence.id };
			return {
				...base,
				item: item.virtual ? { ...shown, sentenceId: sentence?.id } : shown,
				sentence,
				tier: item.tier ?? tierForCard(cardId, history, now, c.weights, c.sessionClock),
				seed: `${item.card?.id ?? item.cardId}:${recorded}`
			};
		}
		case 'writing': {
			const chars = await usableChars(item.written ?? entry.written, (ch) =>
				loadStrokeData(d.session.caches.strokes, ch, undefined, entry.language)
			);
			if (!isEligible('writing', entry, { language, hasSentence: false, usableChars: chars })) {
				return null;
			}
			return { ...base, chars };
		}
		case 'tone':
			return isEligible('tone', entry, { language, hasSentence: false }) ? base : null;
		case 'reverse':
			return isEligible('reverse', entry, { language, hasSentence: false }) ? base : null;
		case 'listening': {
			if (!isEligible('listening', entry, { language, hasSentence: false })) return null;
			const listening = await c.resolveListening(item, entry);
			// A planned card that cannot make a sound on this device is never created (#135); a stored one says why.
			if (listening.sound === 'none' && item.virtual) return null;
			c.fetchHomophones(item.entryId);
			return { ...base, listening };
		}
		case 'dictation': {
			if (!isEligible('dictation', entry, { language, hasSentence: false })) return null;
			const dictation = await c.resolveListening(item, entry);
			// As listening (#135): a planned card that cannot make a sound here is never created; a stored one says why.
			if (dictation.sound === 'none' && item.virtual) return null;
			return { ...base, dictation };
		}
		case 'speaking': {
			if (!isEligible('speaking', entry, { language, hasSentence: false })) return null;
			// No model never drops a speaking card (#136): the learner says it from the reading and records anyway.
			const { audio, sound } = await c.resolveListening(item, entry);
			const [accents, earlier] = await Promise.all([
				c.speakingAccents(entry, audio.speakText),
				c.firstKeptTake(item.entryId)
			]);
			return { ...base, speaking: { audio, sound, accents, earlier } };
		}
		case 'read': {
			// Exactly its own sentence (#184); one that is gone or blank drops the card.
			const own = readSentenceOf(item.card ?? {}, entry.sentences);
			const sentence = own === null ? null : (c.translatedSentences.get(own.id) ?? own);
			return isEligible('read', entry, { language, hasSentence: sentence !== null })
				? { ...base, sentence }
				: null;
		}
		case 'cloze':
			return c.resolveCloze(item, entry, language, history, now, base);
		default:
			return null;
	}
}

/**
 * resolveListening finds a listening card's sound (#135): a headword clip of the installed packs (online only:
 * recordings are not kept offline), else the AI voice when it is on and online (#301), else the device voice when
 * the setting is on and the device has one.
 */
export async function resolveListening(
	c: StudySessionController,
	d: SessionDeps,
	item: FlowItem,
	entry: Entry
): Promise<NonNullable<Resolved['listening']>> {
	const session = d.session;
	const app = d.app;
	const online = app.offline.online;
	let res: AudioResolution | undefined = online ? c.audioMap[String(item.entryId)] : undefined;
	if (res === undefined && online && app.auth.token) {
		res = (await resolveAudio(session.caches.audio, [item.entryId]))[String(item.entryId)];
	}
	// The AI voice (#301) only online: offline it would only delay the device voice.
	const ai = session.aiVoice.on && online;
	const voice =
		headwordClips(res ?? null).length === 0 && c.audioSettings.deviceVoice
			? await voiceReady(entry.language)
			: false;
	// Without a recording, the AI voice or a device voice, the card sounds only if the server's natural voice speaks
	// its language: ask the server once per session (GET /api/speech) rather than hide the card's sound.
	if (
		online &&
		!ai &&
		!voice &&
		headwordClips(res ?? null).length === 0 &&
		session.naturalVoice.mayTry(entry.language)
	) {
		await session.naturalVoice.getSpeechStatus();
	}
	const audio = listeningAudio(
		entry,
		res,
		c.audioSettings,
		item.card?.reading,
		ai,
		session.naturalVoice.usable(entry.language)
	);
	const sound = listeningSound(audio, voice);
	return {
		audio,
		sound,
		noSound: sound === 'none' ? { offline: !online, voiceOff: !c.audioSettings.deviceVoice } : null
	};
}

/** speakingAccents: the pitch accents of the reading a Japanese speaking card says (#182, #136); none on failure. */
export async function speakingAccents(
	c: StudySessionController,
	d: SessionDeps,
	entry: Entry,
	said: string
): Promise<PitchAccentPattern[]> {
	if (!profileOf(entry.language).kana || !d.app.auth.token || !d.app.offline.online) return [];
	try {
		const pitch = await getEntryPitch(entry.id);
		const reading = pitch.find((r) => r.reading === said) ?? pitch[0];
		return reading ? accentPatterns(reading) : [];
	} catch {
		return [];
	}
}

/** firstKeptTake: the first take of the word this person kept on this device (Keep my recordings, #136). */
export async function firstKeptTake(
	c: StudySessionController,
	d: SessionDeps,
	entryId: number
): Promise<KeptTake | null> {
	const workspace = c.sessionWorkspaceId;
	if (!d.session.recordings.on || workspace === null) return null;
	return (await d.session.recordings.store?.first({ workspace, entryId })) ?? null;
}

/** fetchHomophones asks once per entry for the words that sound the same; a failure only means none are shown. */
export function fetchHomophones(c: StudySessionController, d: SessionDeps, entryId: number): void {
	const key = String(entryId);
	if (key in c.homophones || !d.app.auth.token || !d.app.offline.online) return;
	void getHomophones(entryId).then(
		(words) => (c.homophones = { ...c.homophones, [key]: words }),
		() => undefined
	);
}

/** segmentOf caches one sentence's segmenter matches for the session. */
export function segmentOf(
	c: StudySessionController,
	d: SessionDeps,
	language: string,
	sentence: Sentence
): Promise<SegmentMatch[]> {
	let found = d.book.segmentCache.get(sentence.id);
	if (found === undefined) {
		const cache = d.book.segmentCache;
		found = segmentBatch(language, sentence.hanzi);
		// A failed request is not cached: the next showing asks again.
		found.catch(() => cache.delete(sentence.id));
		cache.set(sentence.id, found);
	}
	return found;
}

/**
 * resolveCloze picks the sentence and blanks of a cloze showing. A failed
 * segment request rejects: the item is dropped without being remembered
 * as ineligible (the word is checked again next session).
 */
export async function resolveCloze(
	c: StudySessionController,
	item: FlowItem,
	entry: Entry,
	language: string,
	history: readonly ReviewEvent[],
	now: Date,
	base: Resolved
): Promise<Resolved | null> {
	const candidates = clozeCandidates(entry.sentences);
	const matches = new Map<number, SegmentMatch[]>();
	await Promise.all(
		candidates.map(async (sentence) => {
			matches.set(sentence.id, await c.segmentOf(language, sentence));
		})
	);
	const cardId = item.virtual ? null : item.cardId;
	const recorded = reviewCountFor(cardId, history);
	const showing = resolveClozeShowing({
		entry,
		sentences: entry.sentences,
		matchesOf: (sentence) => matches.get(sentence.id) ?? [],
		recorded,
		fixedSentenceId: item.clozeSentenceId
	});
	if (!isEligible('cloze', entry, { language, hasSentence: false, hasCloze: showing !== null })) {
		return null;
	}
	if (showing === null) return null;
	const { prompt, sentence } = showing;
	const seed = `${item.card?.id ?? item.cardId}:${recorded}`;
	const forms = [entry.written, ...(entry.forms ?? []).map((form) => form.text)];
	const distractors = pickDistractors({
		answer: prompt.answer,
		sentence: sentence.hanzi,
		candidates: clozeDistractorPool(c.cards, c.config.deckIds, item.entryId),
		seed
	});
	const mode =
		item.clozeMode ??
		clozeMode({
			tier: tierForCard(cardId, history, now, c.weights, c.sessionClock),
			answer: prompt.answer,
			entryForms: forms,
			distractors
		});
	return {
		...base,
		item: { ...item, clozeSentenceId: sentence.id, clozeMode: mode },
		seed,
		cloze: {
			sentence,
			prompt,
			mode,
			choices: mode === 'choose' ? shuffleTokens([prompt.answer, ...distractors], seed) : [],
			accepted: acceptedClozeAnswers(prompt.answer, entry)
		}
	};
}

/** keepSpokenTake: a graded speaking card's last take goes to this device's kept recordings, if the person keeps them. */
export function keepSpokenTake(c: StudySessionController, d: SessionDeps, item: FlowItem, workspaceId: number): void {
	const take = d.book.spokenTake;
	d.book.spokenTake = null;
	if (
		item.kind !== 'speaking' ||
		take === null ||
		take.key !== `${c.index}:${item.cardId}` ||
		!d.session.recordings.on
	)
		return;
	void d.session.recordings.store?.keep({ workspace: workspaceId, entryId: item.entryId }, take.blob, new Date());
}
