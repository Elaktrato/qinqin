// Was it understood? (#430 stages 3 and 4, docs/contracts/hearing/): the client of `GET` and `POST /api/hearing`.
// After a take the learner may send it to a speech recogniser (their AI provider or the server's Whisper endpoint,
// named before anything is sent); the server compares what it heard with the word and answers unit by unit (a
// Chinese syllable, a Japanese mora, a word elsewhere), with sound-level hints where both sides had readings. The
// recording is sent only on that press and kept nowhere.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { api } from '#lib/api/client.ts';
import { SPOKEN_MAX_MS, wavOf } from './wav';

/** The most code points the target may have (hearing.json limits.maxTextRunes). */
export const MAX_TEXT_RUNES = 100;
/** The most code points its reading may have (limits.maxReadingRunes); a longer one is not sent. */
export const MAX_READING_RUNES = 800;

export type UnitStatus = 'ok' | 'same_sound' | 'tone' | 'different' | 'missed' | 'extra';
export type Understood = 'all' | 'partly' | 'none' | 'nothing_heard';
export type HintKind = 'initial' | 'final' | 'tone' | 'length' | 'geminate' | 'moraic_n' | 'voicing' | 'sound';

// The answer's members are typed as the server sends them (plain strings); the unions name the values it uses.
export interface Hint {
	kind: string;
	expected: string;
	heard: string;
	/** A known learner difficulty the page explains ("" none). */
	tip: string;
}

export interface HeardUnit {
	text: string;
	status: string;
	heard: string;
	hints: Hint[];
}

/** Whether a take can be checked here, and by whom (GET /api/hearing). */
export interface HearingCapabilities {
	available: boolean;
	/** Why not: an error code (no_hearing, no_hearing_server, permission_denied, no_secret, ...); "" when available. */
	reason: string;
	provider: string;
	providerName: string;
	model: string;
	source: string;
}

/** The answer of a check (POST /api/hearing). */
export interface HearingAnswer {
	heard: string;
	understood: string;
	byReading: boolean;
	units: HeardUnit[];
	provider: string;
	providerName: string;
	model: string;
	source: string;
}

/** getHearing: GET /api/hearing?workspace=. */
export function getHearing(workspaceId: number, signal?: AbortSignal): Promise<HearingCapabilities> {
	return api<HearingCapabilities, 'GET /api/hearing'>(`/api/hearing?workspace=${workspaceId}`, { signal });
}

/** The target of a check: the word as written and its reading (pinyin or kana; "" none). */
export interface HearingTarget {
	text: string;
	reading: string;
}

/** checkTake: POST /api/hearing with the take as a 16 kHz WAV; null when the take is too short to send. */
export async function checkTake(
	workspaceId: number,
	take: { samples: Float32Array; sampleRate: number },
	target: HearingTarget,
	signal?: AbortSignal
): Promise<HearingAnswer | null> {
	const wav = wavOf(take.samples, take.sampleRate);
	if (!wav) return null;
	const form = new FormData();
	form.set('workspace', String(workspaceId));
	form.set('text', Array.from(target.text.trim()).slice(0, MAX_TEXT_RUNES).join(''));
	// A cut reading would no longer fit the text: past the limit the server's dictionaries give the reading.
	const reading = target.reading.trim();
	if (reading && Array.from(reading).length <= MAX_READING_RUNES) form.set('reading', reading);
	form.set('file', new Blob([wav], { type: 'audio/wav' }), 'take.wav');
	return api<HearingAnswer, 'POST /api/hearing'>('/api/hearing', { method: 'POST', body: form, signal });
}

/** hearingReading: the reading a check sends with a word: its pinyin (Chinese) or kana (Japanese); "" none. */
export function hearingReading(language: string, readings: readonly { type: string; value: string }[]): string {
	const base = primaryLanguage(language);
	const type = base === 'zh' ? 'pinyin' : base === 'ja' ? 'kana' : '';
	return (type && readings.find((r) => r.type === type)?.value) || '';
}

/** The answer of a plain transcription (POST /api/hearing/transcribe): a spoken reply written down. */
export interface Transcription {
	text: string;
	provider: string;
	providerName: string;
	model: string;
	source: string;
}

/**
 * transcribeTake: POST /api/hearing/transcribe with a spoken reply (a conversation with the AI partner) as a 16 kHz
 * WAV of at most 60 s; null when the take is too short to send. Nothing is compared: the answer is the text.
 */
export async function transcribeTake(
	workspaceId: number,
	take: { samples: Float32Array; sampleRate: number },
	signal?: AbortSignal
): Promise<Transcription | null> {
	const wav = wavOf(take.samples, take.sampleRate, SPOKEN_MAX_MS);
	if (!wav) return null;
	const form = new FormData();
	form.set('workspace', String(workspaceId));
	form.set('file', new Blob([wav], { type: 'audio/wav' }), 'reply.wav');
	return api<Transcription, 'POST /api/hearing/transcribe'>('/api/hearing/transcribe', {
		method: 'POST',
		body: form,
		signal
	});
}
