// Automatic subtitles, the decoding (docs/contracts/hearing/README.md "Automatic subtitles"): the sound of an audio or
// video file on this device as 16 kHz mono samples, in parts, for PieceCutter. An MP3 (most podcasts) is read and
// decoded a few minutes at a time, cut between its frames, so a long episode never sits decoded in memory whole; its
// frames say where each part starts. Any other file the browser plays is decoded whole, so it has a lower limit.
// The browser's own decoder does the work (an OfflineAudioContext at 16 kHz resamples as it decodes).
import { PIECE_RATE } from './autoPieces';

/**
 * The longest MP3 that gets automatic subtitles, and the longest other file, in ms. Another file is decoded whole, at
 * its own rate before the resampling (half an hour of 48 kHz stereo is about 700 MB of samples), so its limit is lower.
 */
export const AUTO_MAX_MS_MP3 = 2 * 60 * 60 * 1000;
export const AUTO_MAX_MS_OTHER = 30 * 60 * 1000;
/** The largest other file (read whole into memory). */
export const AUTO_MAX_BYTES_OTHER = 250 * 1024 * 1024;
/** How much of an MP3 is read and decoded at once. */
const MP3_PART_BYTES = 4 * 1024 * 1024;

/** The file is longer or larger than automatic subtitles take (found only once its MP3 frames were not there). */
export class TooLongError extends Error {
	constructor() {
		super('automatic subtitles: file too long');
		this.name = 'TooLongError';
	}
}

/** A decoded part: 16 kHz mono samples and the sample of the file it starts at. */
export interface SoundPart {
	samples: Float32Array;
	at: number;
}

/** Decodes a whole encoded file (or part of an MP3) to its channels at 16 kHz. */
export type Decode = (bytes: ArrayBuffer) => Promise<Float32Array[]>;

/**
 * untilAborted: the promise, or its rejection with the signal's reason as soon as the signal aborts (the browser's
 * decoder cannot be stopped, but Stop need not wait for it).
 */
export function untilAborted<T>(work: Promise<T>, signal?: AbortSignal): Promise<T> {
	if (!signal) return work;
	if (signal.aborted) return Promise.reject(signal.reason);
	return new Promise<T>((resolve, reject) => {
		const abort = (): void => reject(signal.reason);
		signal.addEventListener('abort', abort, { once: true });
		work.then(resolve, reject).finally(() => signal.removeEventListener('abort', abort));
	});
}

/** isMp3Name: an MP3 by its type or name (its frames are checked when it is read). */
export function isMp3Name(file: { name: string; type: string }): boolean {
	return /^audio\/(mpeg|mp3)$/i.test(file.type) || /\.mp3$/i.test(file.name);
}

/** autoTooLong: whether automatic subtitles refuse a file of this length (an MP3 up to 2 h, others up to 30 min and 250 MB). */
export function autoTooLong(file: { name: string; type: string; size: number }, durationMs: number): boolean {
	if (isMp3Name(file)) return durationMs > AUTO_MAX_MS_MP3;
	return durationMs > AUTO_MAX_MS_OTHER || file.size > AUTO_MAX_BYTES_OTHER;
}

// MPEG audio frame headers (Layer III): bit rates in kbit/s by version (MPEG-1; MPEG-2 and 2.5) and sample rates.
const RATES_V1 = [0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320];
const RATES_V2 = [0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160];
const SAMPLE_RATES: Record<number, number[]> = {
	3: [44100, 48000, 32000],
	2: [22050, 24000, 16000],
	0: [11025, 12000, 8000]
};

/** An MP3 frame: its length in bytes, its samples per channel and its sample rate. */
export interface Mp3Frame {
	length: number;
	samples: number;
	rate: number;
}

/** mp3FrameAt: the Layer III frame whose header is at `i`, or null. */
export function mp3FrameAt(b: Uint8Array, i: number): Mp3Frame | null {
	if (i + 4 > b.length || b[i] !== 0xff || (b[i + 1] & 0xe0) !== 0xe0) return null;
	const version = (b[i + 1] >> 3) & 3; // 3: MPEG-1, 2: MPEG-2, 0: MPEG-2.5, 1: reserved
	const layer = (b[i + 1] >> 1) & 3; // 1: Layer III
	const bitIndex = b[i + 2] >> 4;
	const rateIndex = (b[i + 2] >> 2) & 3;
	if (version === 1 || layer !== 1 || bitIndex === 0 || bitIndex === 15 || rateIndex === 3) return null;
	const rate = SAMPLE_RATES[version][rateIndex];
	const pad = (b[i + 2] >> 1) & 1;
	const kbps = (version === 3 ? RATES_V1 : RATES_V2)[bitIndex];
	const samples = version === 3 ? 1152 : 576;
	const length = Math.floor(((samples / 8) * kbps * 1000) / rate) + pad;
	return { length, samples, rate };
}

/** id3End: where the audio starts after an ID3v2 tag at the start of the file (0 without one). */
export function id3End(b: Uint8Array): number {
	if (b.length < 10 || b[0] !== 0x49 || b[1] !== 0x44 || b[2] !== 0x33) return 0;
	const size = ((b[6] & 0x7f) << 21) | ((b[7] & 0x7f) << 14) | ((b[8] & 0x7f) << 7) | (b[9] & 0x7f);
	return 10 + size + (b[5] & 0x10 ? 10 : 0);
}

/** syncFrom: the first offset from `i` where a frame starts and the next one follows it (or the bytes end). */
export function syncFrom(b: Uint8Array, i: number): number {
	for (let k = i; k + 4 <= b.length; k++) {
		const f = mp3FrameAt(b, k);
		if (f && (k + f.length + 4 > b.length || mp3FrameAt(b, k + f.length))) return k;
	}
	return -1;
}

/**
 * mp3Frames: the whole frames in `b` from `from`: where they end (the rest belongs to the next read) and their
 * samples per channel at the stream's rate. A lost sync is found again.
 */
export function mp3Frames(b: Uint8Array, from: number, last: boolean): { end: number; samples: number; rate: number } {
	let i = from;
	let samples = 0;
	let rate = 0;
	while (i + 4 <= b.length) {
		let f = mp3FrameAt(b, i);
		if (!f) {
			const next = syncFrom(b, i + 1);
			if (next < 0) break;
			i = next;
			f = mp3FrameAt(b, i)!;
		}
		if (i + f.length > b.length && !last) break;
		samples += f.samples;
		rate = f.rate;
		i = Math.min(b.length, i + f.length);
	}
	return { end: last ? b.length : i, samples, rate };
}

/** mono: the channels' average. */
function mono(channels: Float32Array[]): Float32Array {
	if (channels.length === 1) return channels[0];
	const n = Math.min(...channels.map((c) => c.length));
	const out = new Float32Array(n);
	for (const c of channels) for (let i = 0; i < n; i++) out[i] += c[i] / channels.length;
	return out;
}

/**
 * soundOf: the file's sound as 16 kHz mono parts, in order. An MP3 whose first read holds frames goes a few MB at a
 * time; anything else is decoded whole, and only within the limits of a file decoded whole (its `lengthMs`, when
 * known, and its size; TooLongError otherwise: a file named .mp3 that has no MP3 frames is no exception). Stops when
 * `signal` is aborted (the generator then throws its reason).
 */
export async function* soundOf(
	file: Blob & { name: string },
	decode: Decode,
	signal?: AbortSignal,
	lengthMs = 0
): AsyncGenerator<SoundPart> {
	if (isMp3Name(file)) {
		let done = false;
		for await (const part of mp3Parts(file, decode, signal)) {
			done = true;
			yield part;
		}
		if (done) return;
	}
	signal?.throwIfAborted();
	if (file.size > AUTO_MAX_BYTES_OTHER || lengthMs > AUTO_MAX_MS_OTHER) throw new TooLongError();
	const channels = await untilAborted(
		file.arrayBuffer().then((bytes) => decode(bytes)),
		signal
	);
	signal?.throwIfAborted();
	yield { samples: mono(channels), at: 0 };
}

async function* mp3Parts(file: Blob, decode: Decode, signal?: AbortSignal): AsyncGenerator<SoundPart> {
	let pos = 0;
	let carry = new Uint8Array(0);
	let first = true;
	let at = 0; // samples of the file at 16 kHz before this part
	while (pos < file.size || carry.length > 0) {
		signal?.throwIfAborted();
		const read = new Uint8Array(await file.slice(pos, pos + MP3_PART_BYTES).arrayBuffer());
		pos += read.length;
		const b = new Uint8Array(carry.length + read.length);
		b.set(carry, 0);
		b.set(read, carry.length);
		let start = 0;
		if (first) {
			const tagEnd = id3End(b);
			if (tagEnd > b.length) {
				// A tag larger than a read (cover art): skip it unread.
				pos = tagEnd;
				carry = new Uint8Array(0);
				continue;
			}
			start = syncFrom(b, tagEnd);
			if (start < 0) return; // no MP3 frames: soundOf decodes the file whole
			first = false;
		}
		const last = pos >= file.size;
		const { end, samples, rate } = mp3Frames(b, start, last);
		carry = b.slice(end);
		if (samples === 0 || end <= start) {
			if (last) break;
			continue;
		}
		const channels = await untilAborted(decode(b.slice(start, end).buffer), signal);
		signal?.throwIfAborted();
		yield { samples: mono(channels), at };
		at += Math.round((samples * PIECE_RATE) / rate);
		if (last) break;
	}
}

/** browserDecode: decodes with an OfflineAudioContext at 16 kHz (the browser resamples). */
export const browserDecode: Decode = async (bytes) => {
	const ctx = new OfflineAudioContext(1, 1, PIECE_RATE);
	const buffer = await ctx.decodeAudioData(bytes);
	return Array.from({ length: buffer.numberOfChannels }, (_, c) => buffer.getChannelData(c));
};
