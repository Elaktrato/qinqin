import { describe, expect, it, vi } from 'vitest';
import {
	AUTO_MAX_BYTES_OTHER,
	AUTO_MAX_MS_OTHER,
	TooLongError,
	autoTooLong,
	id3End,
	isMp3Name,
	mp3FrameAt,
	mp3Frames,
	soundOf,
	syncFrom,
	type Decode
} from './autoDecode';

/** `n` MPEG-1 Layer III frames, 128 kbit/s at 44.1 kHz (417 bytes each, no padding). */
function frames(n: number): Uint8Array {
	const out = new Uint8Array(n * 417);
	for (let k = 0; k < n; k++) out.set([0xff, 0xfb, 0x90, 0x00], k * 417);
	return out;
}

function join(...parts: Uint8Array[]): Uint8Array {
	const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
	let at = 0;
	for (const p of parts) {
		out.set(p, at);
		at += p.length;
	}
	return out;
}

/** An ID3v2 tag of `size` bytes after its 10-byte header. */
function id3(size: number): Uint8Array {
	const out = new Uint8Array(10 + size);
	out.set([0x49, 0x44, 0x33, 4, 0, 0, (size >> 21) & 0x7f, (size >> 14) & 0x7f, (size >> 7) & 0x7f, size & 0x7f]);
	return out;
}

describe('MP3 frames', () => {
	it('reads a Layer III header', () => {
		expect(mp3FrameAt(frames(1), 0)).toEqual({ length: 417, samples: 1152, rate: 44100 });
		// MPEG-2, 64 kbit/s at 22.05 kHz, padded: 576 samples.
		expect(mp3FrameAt(new Uint8Array([0xff, 0xf3, 0x82, 0, 0]), 0)).toEqual({
			length: 209,
			samples: 576,
			rate: 22050
		});
		expect(mp3FrameAt(new Uint8Array([0xff, 0xfd, 0x90, 0]), 0)).toBeNull(); // Layer II
		expect(mp3FrameAt(new Uint8Array([0xff, 0xfb, 0xf0, 0]), 0)).toBeNull(); // bad bit rate
	});

	it('skips an ID3v2 tag and finds the first frame that another follows', () => {
		const b = join(id3(100), new Uint8Array([0xff, 0xfb, 0x90, 0x00, 1, 2]), frames(3));
		expect(id3End(b)).toBe(110);
		expect(syncFrom(b, id3End(b))).toBe(116);
		expect(id3End(frames(1))).toBe(0);
		expect(syncFrom(new Uint8Array(500), 0)).toBe(-1);
	});

	it('counts the whole frames of a read and leaves a cut one for the next', () => {
		const b = frames(5).subarray(0, 4 * 417 + 100);
		expect(mp3Frames(b, 0, false)).toEqual({ end: 4 * 417, samples: 4 * 1152, rate: 44100 });
		expect(mp3Frames(b, 0, true)).toEqual({ end: b.length, samples: 5 * 1152, rate: 44100 });
	});
});

describe('soundOf', () => {
	it('decodes a long MP3 a few MB at a time, each part at its place in the file', async () => {
		const n = 12_000; // 5 MB: two reads
		const file = new File([join(id3(50), frames(n)) as Uint8Array<ArrayBuffer>], 'episode.mp3', {
			type: 'audio/mpeg'
		});
		const decode = vi.fn<Decode>(async (bytes) => [new Float32Array((bytes.byteLength / 417) * 418)]);
		const parts = [];
		for await (const p of soundOf(file, decode)) parts.push(p);
		expect(parts.length).toBe(2);
		expect(parts[0].at).toBe(0);
		const framesFirst = parts[0].samples.length / 418;
		expect(parts[1].at).toBe(Math.round((framesFirst * 1152 * 16000) / 44100));
		expect(framesFirst + parts[1].samples.length / 418).toBe(n);
	});

	it('decodes anything else whole, as mono', async () => {
		const file = new File([new Uint8Array(1000)], 'talk.m4a', { type: 'audio/mp4' });
		const decode = vi.fn<Decode>(async () => [new Float32Array([1, 1]), new Float32Array([0, -1])]);
		const parts = [];
		for await (const p of soundOf(file, decode)) parts.push(p);
		expect(parts).toEqual([{ samples: new Float32Array([0.5, 0]), at: 0 }]);
	});

	it('decodes a file named .mp3 without frames whole, within the limits of a file decoded whole', async () => {
		const file = new File([new Uint8Array(1000)], 'odd.mp3');
		const decode = vi.fn<Decode>(async () => [new Float32Array(3)]);
		const parts = [];
		for await (const p of soundOf(file, decode, undefined, AUTO_MAX_MS_OTHER)) parts.push(p);
		expect(parts).toHaveLength(1);
		expect(decode).toHaveBeenCalledTimes(1);
		const long = soundOf(file, decode, undefined, AUTO_MAX_MS_OTHER + 1);
		await expect(long.next()).rejects.toBeInstanceOf(TooLongError);
		expect(decode).toHaveBeenCalledTimes(1);
	});

	it('skips an ID3 tag larger than one read (cover art) without decoding it', async () => {
		const big = 5 * 1024 * 1024;
		const file = new File([join(id3(big), frames(100)) as Uint8Array<ArrayBuffer>], 'art.mp3', {
			type: 'audio/mpeg'
		});
		const decoded: number[] = [];
		const decode = vi.fn<Decode>(async (bytes) => {
			decoded.push(bytes.byteLength);
			return [new Float32Array(10)];
		});
		const parts = [];
		for await (const p of soundOf(file, decode)) parts.push(p);
		expect(decoded).toEqual([100 * 417]);
		expect(parts.map((p) => p.at)).toEqual([0]);
	});

	it('stops when aborted', async () => {
		const ctl = new AbortController();
		ctl.abort(new DOMException('stop', 'AbortError'));
		const file = new File([frames(10) as Uint8Array<ArrayBuffer>], 'a.mp3');
		const it = soundOf(file, async () => [new Float32Array(1)], ctl.signal);
		await expect(it.next()).rejects.toThrow('stop');
	});
});

describe('the limits of automatic subtitles', () => {
	it('takes an MP3 up to 2 hours and anything else up to half an hour and 250 MB', () => {
		expect(isMp3Name({ name: 'A.MP3', type: '' })).toBe(true);
		expect(isMp3Name({ name: 'a', type: 'audio/mpeg' })).toBe(true);
		const mp3 = { name: 'a.mp3', type: 'audio/mpeg', size: 1e9 };
		expect(autoTooLong(mp3, 2 * 3600_000)).toBe(false);
		expect(autoTooLong(mp3, 2 * 3600_000 + 1)).toBe(true);
		const m4a = { name: 'a.m4a', type: 'audio/mp4', size: 1000 };
		expect(autoTooLong(m4a, 30 * 60_000)).toBe(false);
		expect(autoTooLong(m4a, 30 * 60_000 + 1)).toBe(true);
		expect(autoTooLong({ ...m4a, size: AUTO_MAX_BYTES_OTHER + 1 }, 1000)).toBe(true);
	});
});
