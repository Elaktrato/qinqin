// The video player's study tools as this viewer left them (#554): the speed, pause after each line and whether the
// second subtitle is always shown, remembered in this browser's localStorage only (a convenience: every access is
// guarded, and the player works without it). The second subtitle starts hidden.
import type { PrefsStorage } from '../prefs';
import { isSpeed, type Speed } from './studyTools';

export interface VideoPrefs {
	speed: Speed;
	pauseAfter: boolean;
	/** The second subtitle is shown for every line, not only when asked for. */
	showSecond: boolean;
}

const KEY = 'qinqin.video.prefs';

export const DEFAULT_VIDEO_PREFS: VideoPrefs = { speed: 1, pauseAfter: false, showSecond: false };

function stored(storage: PrefsStorage | null): Record<string, unknown> {
	const raw: unknown = JSON.parse(storage?.getItem(KEY) ?? 'null');
	return typeof raw === 'object' && raw !== null && !Array.isArray(raw) ? (raw as Record<string, unknown>) : {};
}

/** The video player's stored preferences; the defaults for anything missing, malformed or unreadable. */
export function loadVideoPrefs(storage: PrefsStorage | null): VideoPrefs {
	try {
		const { speed, pauseAfter, showSecond } = stored(storage);
		return {
			speed: isSpeed(speed) ? speed : DEFAULT_VIDEO_PREFS.speed,
			pauseAfter: typeof pauseAfter === 'boolean' ? pauseAfter : DEFAULT_VIDEO_PREFS.pauseAfter,
			showSecond: typeof showSecond === 'boolean' ? showSecond : DEFAULT_VIDEO_PREFS.showSecond
		};
	} catch {
		return { ...DEFAULT_VIDEO_PREFS };
	}
}

/** Stores a change to the video player's preferences over what is stored; a storage failure is ignored. */
export function saveVideoPrefs(storage: PrefsStorage | null, change: Partial<VideoPrefs>): void {
	try {
		let base: Record<string, unknown> = {};
		try {
			base = stored(storage);
		} catch {
			// Corrupt data: start over.
		}
		storage?.setItem(KEY, JSON.stringify({ ...base, ...change }));
	} catch {
		// Storage is a convenience; the tools still work for this visit.
	}
}
