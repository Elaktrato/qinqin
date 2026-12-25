// AI voices (#301, docs/contracts/audio/ai-voice.json): the workspace setting `aiVoice` and the voice order of a
// play. The session's AiVoice (aiVoice.svelte.ts) fetches the clips; the player and the read-aloud source use them.
import { primaryLanguage } from '#lib/languages/primary.ts';

/** The workspace-settings key. */
export const AI_VOICE_KEY = 'aiVoice';
/** The speeds Settings offers (applied on playback, pitch kept). */
export const AI_VOICE_SPEEDS = [0.75, 0.9, 1, 1.25] as const;
export const DEFAULT_AI_SPEED = 1;
/** How long the AI voice is skipped after a failure (a rate limit: its Retry-After instead). */
export const AI_VOICE_COOLDOWN_MS = 60_000;
/** The longest cool-down after a used-up AI budget (#342): its Retry-After counts to next month. */
export const AI_VOICE_BUDGET_COOLDOWN_MS = 10 * 60_000;
/** The longest text one request may carry (the server's limit). */
export const AI_VOICE_MAX_TEXT = 300;

const MAX_ID = 200;

export interface AiVoiceSettings {
	/** Switched on by the learner (off by default: owner decision 2026-11-27). */
	enabled: boolean;
	/** The provider id ("" none chosen). */
	provider: string;
	/** The speech model and voice ("" the provider's default). */
	model: string;
	voice: string;
	speed: number;
}

function id(v: unknown): string {
	if (typeof v !== 'string') return '';
	const s = v.trim();
	return s.length > MAX_ID ? '' : s;
}

/** snapSpeed: the nearest step, ties to the slower; anything but a finite number is the default. */
export function snapSpeed(v: unknown): number {
	if (typeof v !== 'number' || !Number.isFinite(v)) return DEFAULT_AI_SPEED;
	let best: number = AI_VOICE_SPEEDS[0];
	for (const s of AI_VOICE_SPEEDS) if (Math.abs(s - v) < Math.abs(best - v)) best = s;
	return best;
}

/** readAiVoice reads `aiVoice` of a workspace's settings, member by member. */
export function readAiVoice(settings: Record<string, unknown> | null | undefined): AiVoiceSettings {
	const raw = settings?.[AI_VOICE_KEY];
	const o = raw !== null && typeof raw === 'object' && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {};
	return {
		enabled: o.enabled === true,
		provider: id(o.provider),
		model: id(o.model),
		voice: id(o.voice),
		speed: snapSpeed(o.speed)
	};
}

/** aiVoiceOn: switched on with a provider chosen. */
export function aiVoiceOn(s: AiVoiceSettings): boolean {
	return s.enabled && s.provider !== '';
}

/** aiVoicePatch is the merge patch of one or more members. */
export function aiVoicePatch(change: Partial<AiVoiceSettings>): Record<string, unknown> {
	return { [AI_VOICE_KEY]: { ...change } };
}

// The sentence Settings' Listen speaks, in the study language (target-language content, not interface text).
const SAMPLES: Record<string, string> = {
	zh: '你好！很高兴认识你。',
	ja: 'こんにちは。今日はいい天気ですね。',
	ko: '안녕하세요. 만나서 반갑습니다.',
	de: 'Hallo! Schön, dich kennenzulernen.',
	en: 'Hello! Nice to meet you.',
	es: '¡Hola! Es un placer conocerte.',
	pt: 'Olá! Muito prazer em conhecer-te.',
	ru: 'Здравствуйте! Очень приятно познакомиться.'
};

/** aiVoiceSample: the sample sentence for a study language ("" for one without a sample). */
export function aiVoiceSample(lang: string): string {
	return SAMPLES[primaryLanguage(lang)] ?? '';
}

/** What decides the steps of a play (contract `order.cases[].input`). */
export interface OrderInput {
	clips: boolean;
	text: boolean;
	/** aiVoice on (switched on, a provider chosen). */
	ai: boolean;
	/** The server's natural voice offered for the language and chosen (naturalVoice not off; docs/contracts/speech/). */
	natural: boolean;
	online: boolean;
	cooling: boolean;
	/** The natural voice cooling down after a failure. */
	naturalCooling: boolean;
	/** The workspace's device-voice fallback. */
	deviceSetting: boolean;
	/** The device has a voice for the language. */
	deviceVoice: boolean;
	/** Read aloud: the device voice is an explicit request, whatever the fallback setting. */
	readAloud: boolean;
}

export type VoiceStep = 'clip' | 'ai' | 'natural' | 'device';

/** voiceOrder: what a play tries, in order, each once (a failing step falls through to the next). */
export function voiceOrder(i: OrderInput): VoiceStep[] {
	const out: VoiceStep[] = [];
	if (i.clips) out.push('clip');
	if (i.text && i.ai && i.online && !i.cooling) out.push('ai');
	if (i.text && i.natural && i.online && !i.naturalCooling) out.push('natural');
	if (i.text && i.deviceVoice && (i.deviceSetting || i.readAloud)) out.push('device');
	return out;
}
