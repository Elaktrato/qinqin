import { t } from '#lib/i18n/index.ts';
import type { AiStatus } from '#lib/api/ai.ts';
// The photo import flow as a pure state machine. The component performs
// the side effects (upload, read, delete) and feeds results back as events.

import { ApiError } from '#lib/api/client.ts';
import { aiErrorView, type AiErrorView } from './aiErrors';

export type Engine = 'ai' | 'offline';

export type PhotoState =
	| { step: 'pick' }
	| { step: 'uploading' }
	| { step: 'choose'; photoId: string }
	| { step: 'reading'; photoId: string; engine: Engine }
	| { step: 'draft'; photoId: string; text: string; engine: Engine; unreadable: boolean; expired?: boolean }
	| { step: 'error'; photoId: string | null; view: AiErrorView }
	| { step: 'done' };

export type PhotoEvent =
	| { type: 'picked' }
	| { type: 'uploaded'; photoId: string }
	| { type: 'read'; engine: Engine }
	| { type: 'readDone'; text: string; unreadable: boolean }
	| { type: 'failed'; view: AiErrorView }
	| { type: 'photoExpired'; view: AiErrorView }
	| { type: 'edit'; text: string }
	| { type: 'saved' }
	| { type: 'discarded' };

export const KEEPALIVE_MS = 10 * 60 * 1000;
export const MAX_UPLOAD_BYTES = 10 * 1024 * 1024;
export const DOWNSCALE_EDGE = 3000;

/**
 * The photo import's next state for an event; an event that does not fit the current step leaves the state as it is.
 */
export function photoReducer(state: PhotoState, event: PhotoEvent): PhotoState {
	switch (event.type) {
		case 'picked':
			return state.step === 'pick' || (state.step === 'error' && state.photoId === null)
				? { step: 'uploading' }
				: state;
		case 'uploaded':
			return state.step === 'uploading' ? { step: 'choose', photoId: event.photoId } : state;
		case 'read':
			if (state.step === 'choose') return { step: 'reading', photoId: state.photoId, engine: event.engine };
			if (state.step === 'error' && state.photoId !== null) {
				return { step: 'reading', photoId: state.photoId, engine: event.engine };
			}
			return state;
		case 'readDone':
			return state.step === 'reading'
				? {
						step: 'draft',
						photoId: state.photoId,
						text: event.text,
						engine: state.engine,
						unreadable: event.unreadable
					}
				: state;
		case 'failed': {
			if (state.step === 'done' || state.step === 'error') return state;
			const photoId = 'photoId' in state ? state.photoId : null;
			return { step: 'error', photoId, view: event.view };
		}
		case 'photoExpired':
			if (state.step === 'draft') return { ...state, expired: true };
			if (state.step === 'done' || state.step === 'pick') return state;
			return { step: 'error', photoId: null, view: event.view };
		case 'edit':
			return state.step === 'draft' ? { ...state, text: event.text } : state;
		case 'saved':
			return state.step === 'draft' ? { step: 'done' } : state;
		case 'discarded':
			return state.step === 'done' ? state : { step: 'done' };
	}
}

/**
 * The photo id the keepalive timer pings, or null when there is nothing to
 * keep alive. A string, so an effect depending on it does not re-run when
 * only the draft text changes.
 */
export function keepaliveTarget(state: PhotoState): string | null {
	if (state.step === 'draft' && state.expired) return null;
	if (state.step === 'done' || !('photoId' in state)) return null;
	return state.photoId;
}

/** The photo to delete when a transition ends the draft (saved or discarded). */
export function photoToDelete(prev: PhotoState, next: PhotoState): string | null {
	if (next.step !== 'done' || prev.step === 'done') return null;
	return 'photoId' in prev ? prev.photoId : null;
}

/** Over the server's 10 MiB cap, or not a type the server takes (for example HEIC). */
export function needsDownscale(file: { size: number; type: string }): boolean {
	if (file.size > MAX_UPLOAD_BYTES) return true;
	return !['image/jpeg', 'image/png', 'image/webp'].includes(file.type);
}

/** Whether Read with AI can work: the AI is usable and the active model reads photos. */
export function aiReadable(ai: AiStatus | null): boolean {
	return ai !== null && ai.available && ai.active !== null && ai.active.vision;
}

/** "<model> can't read photos." when the AI works but the active model cannot see; else null. */
export function noVisionText(ai: AiStatus | null): string | null {
	if (!ai || !ai.available || !ai.active || ai.active.vision) return null;
	return t('journal.photo.noVision', { model: ai.active.model });
}

/** The engine offered first: the AI when it is available, else the offline one. */
export function defaultEngine(aiAvailable: boolean): Engine {
	return aiAvailable ? 'ai' : 'offline';
}

/** Why offline reading cannot be used, or null when it can. */
export function offlineBlockReason(
	ocr: { available: boolean; languageReady: boolean },
	languageName: string
): string | null {
	if (!ocr.available) return t('journal.photo.ocrMissing');
	if (!ocr.languageReady) return t('journal.photo.ocrNoLanguage', { language: languageName });
	return null;
}

/** Target size for a downscale: the long edge capped at `edge`, never enlarged. */
export function scaledSize(width: number, height: number, edge = DOWNSCALE_EDGE): { width: number; height: number } {
	const long = Math.max(width, height);
	if (long <= edge) return { width, height };
	const k = edge / long;
	return { width: Math.max(1, Math.round(width * k)), height: Math.max(1, Math.round(height * k)) };
}

/** The label of the offline button: "instead" only when the AI read just failed. */
export function offlineButtonLabel(input: { failedEngine: Engine | null; offlineInstead: boolean }): string {
	return input.failedEngine === 'ai' && input.offlineInstead
		? t('journal.photo.offlineInstead')
		: t('journal.photo.offline');
}

/** The workspace language whose offline reading has a vertical model (#152). */
export const VERTICAL_LANGUAGE = 'ja';

/**
 * The "Vertical Japanese" checkbox of the photo import (#152): shown in a Japanese workspace when the server
 * reads offline, disabled with the fallback when it has no vertical model (an older server says nothing: no model).
 */
export function verticalChoice(
	language: string,
	ocr: { available: boolean; languageReady?: boolean; verticalReady?: boolean } | null
): { shown: boolean; disabled: boolean; note: string } {
	if (language !== VERTICAL_LANGUAGE || !ocr?.available) return { shown: false, disabled: true, note: '' };
	if (ocr.verticalReady !== true) return { shown: true, disabled: true, note: t('journal.photo.verticalMissing') };
	return { shown: true, disabled: false, note: t('journal.photo.verticalNote') };
}

/** What a failed read shows; a vertical read the server has no model for names the vertical model. */
export function transcribeErrorView(err: unknown, vertical: boolean): AiErrorView {
	const view = aiErrorView(err, 'transcribe');
	if (vertical && err instanceof ApiError && err.code === 'ocr_language_missing') {
		return { ...view, text: t('journal.photo.verticalMissing') };
	}
	return view;
}
