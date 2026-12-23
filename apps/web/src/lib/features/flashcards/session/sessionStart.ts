// The words around starting a study session without a connection.

import { t } from '#lib/i18n/index.ts';
import type { StudySessionMode } from './session';
import type { StudyCardKind } from '#lib/studycore/types.ts';

/** The note that companion cards return once the connection is back. */
export function companionNote(): string {
	return t('study.offline.companion');
}

export const COMPANION_KINDS: readonly StudyCardKind[] = [
	'sentence',
	'writing',
	'tone',
	'reverse',
	'cloze',
	'listening',
	'dictation',
	'speaking'
];

/**
 * plansOffline: a session started now plans offline (real cards only, no companions): the device is offline or the
 * study data came from the saved copy. The one rule for the session, the study setup's counts and Home's widget.
 */
export function plansOffline(offline: { online: boolean; servedFromCacheAt: string | null }): boolean {
	return !offline.online || offline.servedFromCacheAt !== null;
}

/** sessionStartError: why a session did not start, in offline terms when that is the reason. */
export function sessionStartError(opts: { offline: boolean; mode: StudySessionMode; fallback: string }): string {
	if (!opts.offline) return opts.fallback;
	return opts.mode === 'levels' ? t('study.offline.levelsNeedConnection') : t('study.offline.notReady');
}

/** showCompanionNote: offline sessions plan no companion cards; say so when some were asked for. */
export function showCompanionNote(opts: { offline: boolean; kinds: readonly StudyCardKind[] }): boolean {
	return opts.offline && opts.kinds.some((kind) => COMPANION_KINDS.includes(kind));
}
