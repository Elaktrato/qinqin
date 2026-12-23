// What the photo lookup page says and decides (#467), apart from the component: which languages it reads, which
// engine it starts with, the line under the read button, the vertical switch, which engine read the text, and the
// error of a read. The engines and their consent follow the journal's photo to entry (lib/features/journal/photoFlow).

import { errorText } from '#lib/api/apiErrors.ts';
import { ApiError } from '#lib/api/client.ts';
import { t } from '#lib/i18n/index.ts';
import { isUnreachable } from '#lib/offline/fallback.ts';
import {
	verticalAllowed,
	type Engine,
	type ReadingCapabilities,
	type RecognizeAnswer
} from '#lib/recognize/recognize.ts';

/** The languages the page reads: the server's offline models (chi_sim+chi_tra, jpn) and the segmenter's. */
export const PHOTO_LANGUAGES = ['zh', 'ja'] as const;

/** Whether the photo lookup reads the language (#467). */
export function photoLookupLanguage(lang: string | null): boolean {
	return lang !== null && (PHOTO_LANGUAGES as readonly string[]).includes(lang);
}

function offlineReady(caps: ReadingCapabilities): boolean {
	return caps.ocr.available && caps.ocr.languageReady;
}

/** The engine the page starts with: the server's text recognition, the AI only where the server cannot read. */
export function defaultEngine(caps: ReadingCapabilities | null): Engine {
	return caps === null || offlineReady(caps) ? 'offline' : 'ai';
}

/** The line under the read button: what a read does, or why it cannot run (`ok` false: the button is disabled). */
export function readNote(
	caps: ReadingCapabilities | null,
	engine: Engine,
	languageName: string
): { ok: boolean; text: string } {
	if (caps === null) return { ok: false, text: t('search.photo.checking') };
	if (engine === 'offline') {
		if (!caps.ocr.available) return { ok: false, text: t('search.photo.ocrMissing') };
		if (!caps.ocr.languageReady)
			return { ok: false, text: t('search.photo.ocrNoLanguage', { language: languageName }) };
		return { ok: true, text: t('search.photo.offlineNote') };
	}
	const ai = caps.ai;
	if (!ai.available || ai.active === null) return { ok: false, text: t('search.photo.aiMissing') };
	if (!ai.active.vision) return { ok: false, text: t('search.photo.noVision', { model: ai.active.model }) };
	return { ok: true, text: t('search.photo.aiNote') };
}

/** The Vertical Japanese switch: offline in Japanese only; unavailable, with the way out, without the model. */
export function verticalChoice(
	language: string,
	engine: Engine,
	caps: ReadingCapabilities | null
): { shown: boolean; disabled: boolean; note: string } {
	if (!verticalAllowed(language, engine) || !caps?.ocr.available) return { shown: false, disabled: true, note: '' };
	if (caps.ocr.verticalReady !== true)
		return { shown: true, disabled: true, note: t('search.photo.verticalMissing') };
	return { shown: true, disabled: false, note: t('search.photo.verticalNote') };
}

/** Which engine read the text, and that it can misread. */
export function readSource(answer: Pick<RecognizeAnswer, 'engine' | 'model'>): string {
	return answer.engine === 'ai' && answer.model
		? t('search.photo.readByAi', { model: answer.model })
		: t('search.photo.readByServer');
}

/** A failed read: the server could not be reached (reading needs it), or the server's own error. */
export function readError(err: unknown): { offline: boolean; text: string } {
	// A 503 with the server's own code (busy) is an answer, not a server out of reach.
	const answered = err instanceof ApiError && err.code !== undefined;
	if (!answered && isUnreachable(err)) return { offline: true, text: t('search.photo.offlineText') };
	return { offline: false, text: errorText(err, t('search.photo.offlineText')) };
}

/** The title of a Reader text sent from a photo: its first line, at most 30 characters. */
export function readerTitle(text: string): string {
	const first = Array.from(text.split('\n')[0]?.trim() ?? '');
	return first.length > 30 ? `${first.slice(0, 30).join('')}…` : first.join('');
}
