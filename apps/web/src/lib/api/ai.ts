// The AI routes (server: handlers_ai.go, handlers_ai_custom.go). A key is
// only ever sent, never read back.

import type { Reauth } from '#lib/admin/reauth.ts';
import { api, apiBlob } from './client';

export interface StoredKey {
	provider: string;
	hint: string;
	model: string;
	state: 'ok' | 'undecryptable';
	createdAt: string;
	lastUsedAt?: string;
}

export type Structured = 'json_schema' | 'json_object' | 'prompt';

export interface ModelInfo {
	id: string;
	label: string;
	/** Overrides the provider's photo reading flag for this model. */
	vision?: boolean;
}

/** One provider as GET /api/ai/providers lists it. */
export interface ProviderInfo {
	id: string;
	name: string;
	kind: 'anthropic' | 'openai' | 'gemini';
	custom: boolean;
	keyRequired: boolean;
	keyUrl?: string;
	defaultModel: string;
	models: ModelInfo[];
	structured: Structured;
	vision: boolean;
	maxOutputTokens?: number;
	/** Custom endpoints only: the host for everyone, the full URL for admins. */
	host?: string;
	baseUrl?: string;
	/** The provider can speak (#301): its speech models and voices. */
	speech?: SpeechInfo;
	/** The provider can transcribe a recording (#430): its transcription models. */
	hearing?: { defaultModel: string; models: { id: string; label: string }[] };
}

/** A provider's AI voices (docs/contracts/audio/README.md). */
export interface SpeechInfo {
	defaultModel: string;
	models: { id: string; label: string }[];
	defaultVoice: string;
	voices: { id: string; label: string }[];
}

/** The learner's AI voice cache (GET /api/ai/speech). */
export interface SpeechUsage {
	bytes: number;
	clips: number;
	capBytes: number;
}

/** What POST /api/ai/speech speaks: the text and the voice; model and voice "" are the provider's defaults. */
export interface SpeechRequest {
	text: string;
	lang: string;
	provider: string;
	model?: string;
	voice?: string;
}

/** fetchSpeech answers the audio of a text (from the server's cache, or made with the learner's key). */
export function fetchSpeech(req: SpeechRequest): Promise<Blob> {
	const body: SpeechRequest = { text: req.text, lang: req.lang, provider: req.provider };
	if (req.model) body.model = req.model;
	if (req.voice) body.voice = req.voice;
	return apiBlob('/api/ai/speech', { method: 'POST', body });
}

/** GET /api/ai/speech: the person's AI speech usage. */
export function getSpeechUsage(): Promise<SpeechUsage> {
	return api<SpeechUsage, 'GET /api/ai/speech'>('/api/ai/speech');
}

/** DELETE /api/ai/speech: deletes the person's stored AI speech. */
export async function clearSpeech(): Promise<void> {
	await api<void, 'DELETE /api/ai/speech'>('/api/ai/speech', { method: 'DELETE' });
}

export interface ProvidersResponse {
	providers: ProviderInfo[];
	canManageCustom: boolean;
	privateAllowed: boolean;
}

export interface ActiveInfo {
	provider: string;
	name: string;
	model: string;
	vision: boolean;
	structured: Structured;
}

export interface AiStatus {
	secret: 'ok' | 'missing' | 'invalid';
	/** "fake" under the test switch, else the active provider id ("" when none). */
	provider: string;
	fake: boolean;
	/** The active provider's key. */
	key: StoredKey | null;
	keys: StoredKey[];
	active: ActiveInfo | null;
	models: { id: string; label: string }[];
	usage: {
		callsLastHour: number;
		limitPerHour: number;
		inputTokens: number;
		outputTokens: number;
	};
	available: boolean;
	reason: string;
	/** Providers with a stored key that the server turned off. */
	disabledProviders?: string[];
	/** Whose key AI calls use (#342): "own", "server" (the administrator's), "" (none). */
	source: AiSource;
	/** The administrator's key, when this person may use it now (also beside an own key: AI voices may speak with it). */
	server?: ServerAI | null;
	/** This month's budget of the server's key, when source is "server". */
	budget?: BudgetStatus | null;
}

export type AiSource = 'own' | 'server' | '';

/** The AI the administrator provides (docs/contracts/ai-server/README.md). */
export interface ServerAI extends ActiveInfo {
	/** The provider can speak with the server's key. */
	speech: boolean;
}

/** One budget meter: used this month, limit 0 means no limit. */
export interface BudgetMeter {
	used: number;
	limit: number;
}

export interface BudgetStatus {
	month: string;
	resetsAt: string;
	calls: BudgetMeter;
	tokens: BudgetMeter;
	/** "", or the scope that ran out: "person" or "total". */
	exhausted: '' | 'person' | 'total';
}

export interface CustomInput {
	name: string;
	baseUrl: string;
	defaultModel: string;
	vision: boolean;
	/** The transcription model (#430; "" none): an OpenAI-compatible /audio/transcriptions such as Whisper. */
	hearingModel?: string;
	keyRequired: boolean;
	structured: Structured;
	maxOutputTokens?: number;
}

export interface CustomPatch {
	defaultModel?: string;
	vision?: boolean;
	/** "" removes it. */
	hearingModel?: string;
	structured?: Structured;
	maxOutputTokens?: number;
}

/** GET /api/ai/providers: the AI providers on offer, built-in and custom. */
export function getAiProviders(): Promise<ProvidersResponse> {
	return api<ProvidersResponse, 'GET /api/ai/providers'>('/api/ai/providers');
}

/** GET /api/ai/status: the person's stored keys, models and active provider. */
export function getAiStatus(signal?: AbortSignal): Promise<AiStatus> {
	if (signal === undefined) return api<AiStatus, 'GET /api/ai/status'>('/api/ai/status');
	return api<AiStatus, 'GET /api/ai/status'>('/api/ai/status', { signal });
}

/** Stores the key (when given) and model for a provider, then returns the fresh status. */
export async function saveAiKey(provider: string, key: string, model: string): Promise<AiStatus> {
	const body: Record<string, string> = { model };
	if (key !== '') body.key = key;
	await api<AiStatus, 'PUT /api/ai/keys/{provider}'>(`/api/ai/keys/${encodeURIComponent(provider)}`, {
		method: 'PUT',
		body
	});
	return getAiStatus();
}

/** Changes only the model of a stored key. */
export async function setAiModel(provider: string, model: string): Promise<AiStatus> {
	await api<AiStatus, 'PUT /api/ai/keys/{provider}'>(`/api/ai/keys/${encodeURIComponent(provider)}`, {
		method: 'PUT',
		body: { model }
	});
	return getAiStatus();
}

/** Re-validates the stored key (one counted AI call). */
export function testAiKey(provider: string): Promise<AiStatus> {
	return api<AiStatus, 'POST /api/ai/keys/{provider}/test'>(`/api/ai/keys/${encodeURIComponent(provider)}/test`, {
		method: 'POST'
	});
}

/** DELETE /api/ai/keys/{provider}: removes the person's key for a provider. */
export async function deleteAiKey(provider: string): Promise<void> {
	await api<void, 'DELETE /api/ai/keys/{provider}'>(`/api/ai/keys/${encodeURIComponent(provider)}`, {
		method: 'DELETE'
	});
}

/** PUT /api/ai/active: picks the provider the AI features use; returns the fresh status. */
export function setActiveProvider(provider: string): Promise<AiStatus> {
	return api<AiStatus, 'PUT /api/ai/active'>('/api/ai/active', { method: 'PUT', body: { provider } });
}

/** POST /api/ai/custom-providers: adds a custom AI endpoint. */
export function createCustomProvider(input: CustomInput): Promise<ProviderInfo> {
	return api<ProviderInfo, 'POST /api/ai/custom-providers'>('/api/ai/custom-providers', {
		method: 'POST',
		body: input
	});
}

/** PATCH /api/ai/custom-providers/{id}: changes a custom endpoint. */
export function updateCustomProvider(id: string, patch: CustomPatch): Promise<ProviderInfo> {
	return api<ProviderInfo, 'PATCH /api/ai/custom-providers/{id}'>(
		`/api/ai/custom-providers/${encodeURIComponent(id)}`,
		{
			method: 'PATCH',
			body: patch
		}
	);
}

/** Every person's key for the endpoint goes with it: the administrator re-authenticates (#367). */
export async function deleteCustomProvider(id: string, reauth: Reauth): Promise<void> {
	await api<void, 'DELETE /api/ai/custom-providers/{id}'>(`/api/ai/custom-providers/${encodeURIComponent(id)}`, {
		method: 'DELETE',
		body: { ...reauth }
	});
}
