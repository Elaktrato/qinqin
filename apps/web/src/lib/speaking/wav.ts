// A take as the WAV that POST /api/hearing takes (#430, docs/contracts/hearing/hearing.json "limits"): mono, 16 kHz,
// 16-bit PCM, at most 15 s (a longer take is cut there). Speech recognisers work at 16 kHz, and the format is one every
// provider reads, whatever the browser recorded (WebM, MP4, Ogg).

import { ANALYSIS_RATE, resample } from './resample';

export const HEARING_RATE = ANALYSIS_RATE;
export const HEARING_MIN_MS = 300;
export const HEARING_MAX_MS = 15_000;
/** The longest spoken reply POST /api/hearing/transcribe takes (limits.maxSpokenMillis). */
export const SPOKEN_MAX_MS = 60_000;

/**
 * wavOf: the samples (any rate, mono) as a 16 kHz 16-bit WAV, cut at maxMs (a check's 15 s unless given); null when
 * shorter than HEARING_MIN_MS.
 */
export function wavOf(
	samples: Float32Array,
	sampleRate: number,
	maxMs = HEARING_MAX_MS
): Uint8Array<ArrayBuffer> | null {
	let pcm = sampleRate === HEARING_RATE ? samples : resample(samples, sampleRate, HEARING_RATE);
	const most = (maxMs * HEARING_RATE) / 1000;
	if (pcm.length > most) pcm = pcm.subarray(0, most);
	if (pcm.length < (HEARING_MIN_MS * HEARING_RATE) / 1000) return null;
	const out = new Uint8Array(44 + pcm.length * 2);
	const v = new DataView(out.buffer);
	const text = (at: number, s: string) => {
		for (let i = 0; i < s.length; i++) out[at + i] = s.charCodeAt(i);
	};
	text(0, 'RIFF');
	v.setUint32(4, 36 + pcm.length * 2, true);
	text(8, 'WAVEfmt ');
	v.setUint32(16, 16, true);
	v.setUint16(20, 1, true); // PCM
	v.setUint16(22, 1, true); // mono
	v.setUint32(24, HEARING_RATE, true);
	v.setUint32(28, HEARING_RATE * 2, true);
	v.setUint16(32, 2, true);
	v.setUint16(34, 16, true);
	text(36, 'data');
	v.setUint32(40, pcm.length * 2, true);
	for (let i = 0; i < pcm.length; i++) {
		const s = Number.isFinite(pcm[i]) ? Math.max(-1, Math.min(1, pcm[i])) : 0;
		v.setInt16(44 + i * 2, s < 0 ? s * 0x8000 : s * 0x7fff, true);
	}
	return out;
}
