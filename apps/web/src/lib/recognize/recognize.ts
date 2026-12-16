// Reading the text of a photo (#467, docs/contracts/recognize/): the client of `GET` and `POST /api/recognize`, the
// limits it shares with the server and the vertical rule. Search's photo lookup uses it; the scanned pages of a PDF in
// the Reader (#469) are meant to. The server reads the photo and drops it; nothing here keeps it either.

import { api } from '#lib/api/client.ts';
import type { AiStatus } from '#lib/api/ai.ts';

/** The most a photo may weigh (recognize.json limits.maxBytes; a larger one is shrunk on the device first). */
export const MAX_PHOTO_BYTES = 10 * 1024 * 1024;
/** The most text one read answers, in code points (limits.maxRunes: what POST /api/segment takes). */
export const MAX_TEXT_RUNES = 5000;

export type Engine = 'offline' | 'ai';
export type Layout = 'horizontal' | 'vertical';

/** What a read can use in a workspace: the person's AI and the server's offline models. */
export interface ReadingCapabilities {
	ai: AiStatus;
	ocr: { available: boolean; languageReady: boolean; verticalReady?: boolean; language: string };
}

/** The answer of a read (recognize.json "answer"). */
export interface RecognizeAnswer {
	text: string;
	engine: Engine;
	/** The AI model that answered; "" offline. */
	model: string;
	/** The AI found no readable text, or the text is empty. */
	unreadable: boolean;
	/** The text was cut at MAX_TEXT_RUNES. */
	truncated: boolean;
}

/** The language whose offline reading has a vertical model. */
export const VERTICAL_LANGUAGE = 'ja';

/** verticalAllowed: vertical text is read offline in a Japanese workspace only (the AI reads both directions). */
export function verticalAllowed(language: string, engine: Engine): boolean {
	return language === VERTICAL_LANGUAGE && engine === 'offline';
}

/** parseAnswer: the answer with every key, whatever an older or odd server sent. */
export function parseAnswer(raw: unknown): RecognizeAnswer {
	const o = (typeof raw === 'object' && raw !== null ? raw : {}) as Record<string, unknown>;
	const text = typeof o.text === 'string' ? o.text : '';
	return {
		text,
		engine: o.engine === 'ai' ? 'ai' : 'offline',
		model: typeof o.model === 'string' ? o.model : '',
		unreadable: o.unreadable === true || text === '',
		truncated: o.truncated === true
	};
}

/** getReadingCapabilities: GET /api/recognize?workspace=. */
export function getReadingCapabilities(workspaceId: number, signal?: AbortSignal): Promise<ReadingCapabilities> {
	return api<ReadingCapabilities, 'GET /api/recognize'>(`/api/recognize?workspace=${workspaceId}`, { signal });
}

/** recognizePhoto: POST /api/recognize with one photo; the server reads it and keeps nothing. */
export async function recognizePhoto(
	workspaceId: number,
	photo: Blob,
	opts: { engine: Engine; layout?: Layout },
	signal?: AbortSignal
): Promise<RecognizeAnswer> {
	const form = new FormData();
	form.set('workspace', String(workspaceId));
	form.set('engine', opts.engine);
	if (opts.layout) form.set('layout', opts.layout);
	form.set('file', photo, 'photo.jpg');
	return parseAnswer(await api<unknown>('/api/recognize', { method: 'POST', body: form, signal }));
}
