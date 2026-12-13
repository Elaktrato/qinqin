// A video's second subtitle (#554): a subtitle file in any language (a translation, say), read by the server's
// import (lines=1: the same reader as the video text's subtitles, which stores nothing) and kept in this browser's
// IndexedDB beside the video text, so the player shows it again next time on this device. Never stored on the
// server, synced or backed up; it goes with its text from this device's library and on sign-out (deviceFiles.ts).
import { readSubtitleLines } from '#lib/api/library.ts';
import { deviceFileStore, forgetDeviceFiles, type DeviceFileKind } from '../deviceFiles';
import { parseSecond, type SecondLine } from './studyTools';

/** At most this many second subtitles per person on a device; the oldest go first. */
export const SECOND_SUBTITLES_MAX = 50;

const SECOND: DeviceFileKind = {
	dbName: 'qinqin-video-subtitles',
	store: 'subtitles',
	max: SECOND_SUBTITLES_MAX,
	type: 'application/json'
};

/** A second subtitle: its file's name (shown in the study tools) and its lines. */
export interface SecondSubtitle {
	name: string;
	lines: SecondLine[];
}

export interface SecondSubtitleStore {
	/** The video text's second subtitle, or null (none, or not readable). Never rejects. */
	get(bookId: number): Promise<SecondSubtitle | null>;
	put(bookId: number, second: SecondSubtitle, at: Date): Promise<void>;
	delete(bookId: number): Promise<void>;
}

/** secondSubtitleStore: one person's second subtitles in this browser. Without IndexedDB it keeps nothing. */
export function secondSubtitleStore(deps: { indexedDB: IDBFactory | null; user: number }): SecondSubtitleStore {
	const files = deviceFileStore(SECOND, deps);
	return {
		async get(bookId) {
			const blob = await files.get(bookId);
			if (!blob) return null;
			try {
				const raw: unknown = JSON.parse(await blob.text());
				const name = (raw as { name?: unknown }).name;
				const lines = parseSecond(raw);
				return typeof name === 'string' && lines ? { name, lines } : null;
			} catch {
				return null;
			}
		},
		put: (bookId, second, at) => files.put(bookId, new Blob([JSON.stringify(second)], { type: SECOND.type }), at),
		delete: (bookId) => files.delete(bookId)
	};
}

/** forgetSecondSubtitles: every second subtitle of `user` in this browser goes (an explicit sign-out). */
export function forgetSecondSubtitles(factory: IDBFactory | null, user: number): Promise<void> {
	return forgetDeviceFiles(SECOND, factory, user);
}

/** readSecondSubtitle: the server reads the file into lines (storing nothing); an answer without lines rejects. */
export async function readSecondSubtitle(workspaceId: number, file: File): Promise<SecondSubtitle> {
	const lines = parseSecond(await readSubtitleLines(workspaceId, file));
	if (!lines) throw new Error('second subtitle: no lines');
	return { name: file.name, lines };
}
