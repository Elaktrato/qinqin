// Was it understood? (#430 stages 3 and 4, docs/contracts/hearing/): the client of `GET` and `POST /api/hearing`.
// After a take the learner may send it to a speech recogniser (their AI provider or the server's Whisper endpoint,
// named before anything is sent); the server compares what it heard with the word and answers unit by unit (a
// Chinese syllable, a Japanese mora, a word elsewhere), with sound-level hints where both sides had readings. The
// recording is sent only on that press and kept nowhere.

import { api } from '#lib/api/client.ts';
import { wavOf } from './wav';

/** The most code points the target and its reading may have (hearing.json limits.maxTextRunes). */
export const MAX_TEXT_RUNES = 100;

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
	/** Why not: an error code (no_hearing, permission_denied, no_secret, ...); "" when available. */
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
	form.set('text', clip(target.text));
	if (target.reading) form.set('reading', clip(target.reading));
	form.set('file', new Blob([wav], { type: 'audio/wav' }), 'take.wav');
	return api<HearingAnswer, 'POST /api/hearing'>('/api/hearing', { method: 'POST', body: form, signal });
}

function clip(s: string): string {
	return Array.from(s.trim()).slice(0, MAX_TEXT_RUNES).join('');
}

/** hearingReading: the reading a check sends with a word: its pinyin (Chinese) or kana (Japanese); "" none. */
export function hearingReading(language: string, readings: readonly { type: string; value: string }[]): string {
	const base = language.toLowerCase().split(/[-_]/)[0];
	const type = base === 'zh' ? 'pinyin' : base === 'ja' ? 'kana' : '';
	return (type && readings.find((r) => r.type === type)?.value) || '';
}
