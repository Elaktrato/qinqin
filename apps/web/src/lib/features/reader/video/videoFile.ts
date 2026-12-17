// The video file on the device (#470): its length, read by the browser opening it (no byte of it is sent anywhere),
// and the SHA-256 of a subtitle file (the import's sourceId, to find the video text made from it before).

/** How long the browser may take to read a file's length before it counts as one it cannot play. */
const PROBE_MS = 15_000;

/**
 * probeDuration: the video's length in seconds as the browser reads it from the file (`loadedmetadata`); NaN when
 * the browser cannot open it (an `error`, or no answer within PROBE_MS). The object URL is let go either way.
 */
export function probeDuration(file: Blob): Promise<number> {
	return new Promise((resolve) => {
		const url = URL.createObjectURL(file);
		const el = document.createElement('video');
		let timer: ReturnType<typeof setTimeout> | undefined = undefined;
		const done = (seconds: number): void => {
			clearTimeout(timer);
			el.removeAttribute('src');
			el.load();
			URL.revokeObjectURL(url);
			resolve(seconds);
		};
		el.preload = 'metadata';
		el.muted = true;
		el.addEventListener('loadedmetadata', () => done(el.duration), { once: true });
		el.addEventListener('error', () => done(Number.NaN), { once: true });
		timer = setTimeout(() => done(Number.NaN), PROBE_MS);
		el.src = url;
	});
}

/**
 * sha256Hex: the file's SHA-256 as lowercase hex; null where the browser has no crypto.subtle (a plain-http address
 * on a home network), so the caller says the text exists instead of finding it.
 */
export async function sha256Hex(file: Blob): Promise<string | null> {
	const subtle = globalThis.crypto?.subtle;
	if (!subtle) return null;
	const sum = new Uint8Array(await subtle.digest('SHA-256', await file.arrayBuffer()));
	return Array.from(sum, (b) => b.toString(16).padStart(2, '0')).join('');
}

/** File name endings of audio files (a podcast episode, a recording): the player then has no picture to show. */
const AUDIO_NAME = /\.(mp3|m4a|m4b|aac|oga|ogg|opus|wav|flac|weba|amr|mka)$/i;

/** isAudioName: a file named as an audio file (the library row of a saved text has only the name). */
export function isAudioName(name: string): boolean {
	return AUDIO_NAME.test(name);
}

/** isAudioFile: an audio file by its type, else by its name. */
export function isAudioFile(file: { name: string; type: string }): boolean {
	return file.type ? file.type.startsWith('audio/') : isAudioName(file.name);
}
