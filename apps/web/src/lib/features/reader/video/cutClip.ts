// Cutting a line's sound out of the video on this device (#554 stage 3). The video file never leaves the device, and
// neither does the clip: a second media element (never in the page) plays the line once at 1× into a Web Audio
// graph whose only way out is a MediaRecorder, so nothing is heard while the person watches on. The recording is the
// clip. Web Audio and MediaRecorder are in Chrome, Firefox, Safari and the Android WebView alike; a browser without
// them, or a video that does not play, gives no clip, and the card plays as it did before (plan §7, 2026-12-13).
import { CLIP_MAX_MS } from './lineClips';

/** How often the cut looks at the element's time while it plays. */
const TICK_MS = 20;
/** How long loading the video or a seek may take. */
const WAIT_MS = 10_000;
/** How much longer than the line the playing may take (a slow start, a stall) before the cut gives up. */
const SLACK_MS = 5_000;

/** What the cut uses: the browser's (browserCutDeps), or fakes in tests. */
export interface CutDeps {
	/** A new media element for the cut, never in the page (`new Audio()`: it plays a video file's sound). */
	element(): HTMLMediaElement;
	/** A new Web Audio context, or null where there is none. */
	context(): AudioContext | null;
	/** A recorder of the stream, or null where there is none. */
	recorder(stream: MediaStream): MediaRecorder | null;
	/** Calls `fn` every `ms` until the returned function is called. */
	every(fn: () => void, ms: number): () => void;
}

/** The recorder's types, the first one the browser records is used (Opus where it can, AAC in Safari). */
const TYPES = ['audio/webm;codecs=opus', 'audio/ogg;codecs=opus', 'audio/mp4'];

/** browserCutDeps: the page's own Audio, AudioContext, MediaRecorder and interval timer. */
export function browserCutDeps(): CutDeps {
	return {
		element: () => new Audio(),
		context: () => (typeof AudioContext === 'undefined' ? null : new AudioContext()),
		recorder: (stream) => {
			if (typeof MediaRecorder === 'undefined') return null;
			const mimeType = TYPES.find((t) => MediaRecorder.isTypeSupported(t));
			return new MediaRecorder(stream, { ...(mimeType ? { mimeType } : {}), audioBitsPerSecond: 48_000 });
		},
		every: (fn, ms) => {
			const id = setInterval(fn, ms);
			return () => clearInterval(id);
		}
	};
}

/** until: resolves true once `check` holds (looked at every tick), false after `limitMs`. */
function until(deps: CutDeps, check: () => boolean, limitMs: number): Promise<boolean> {
	if (check()) return Promise.resolve(true);
	return new Promise((resolve) => {
		let ticks = 0;
		const stop = deps.every(() => {
			ticks++;
			if (check()) {
				stop();
				resolve(true);
			} else if (ticks * TICK_MS >= limitMs) {
				stop();
				resolve(false);
			}
		}, TICK_MS);
	});
}

/**
 * cutClip: the sound of `src` (the video's object URL) from `span.start` to `span.end` (milliseconds; at most
 * CLIP_MAX_MS), recorded at 1×; null when it cannot be cut. Never rejects.
 */
export async function cutClip(src: string, span: { start: number; end: number }, deps: CutDeps): Promise<Blob | null> {
	const end = Math.min(span.end, span.start + CLIP_MAX_MS);
	if (!(end > span.start)) return null;
	const ctx = deps.context();
	if (!ctx) return null;
	const el = deps.element();
	let source: MediaElementAudioSourceNode | null = null;
	try {
		el.preload = 'auto';
		el.src = src;
		source = ctx.createMediaElementSource(el);
		const out = ctx.createMediaStreamDestination();
		// The element's sound goes to the recorder only: the graph is never connected to the speakers.
		source.connect(out);
		const rec = deps.recorder(out.stream);
		if (!rec) return null;
		if (!(await until(deps, () => el.readyState >= 1, WAIT_MS))) return null;
		let seeked = false;
		el.addEventListener('seeked', () => (seeked = true), { once: true });
		el.currentTime = span.start / 1000;
		if (!(await until(deps, () => seeked, WAIT_MS))) return null;
		if (ctx.state === 'suspended') await ctx.resume();

		const chunks: Blob[] = [];
		rec.addEventListener('dataavailable', (e) => {
			const data = (e as BlobEvent).data;
			if (data && data.size > 0) chunks.push(data);
		});
		let stopped = false;
		rec.addEventListener('stop', () => (stopped = true), { once: true });
		let ended = false;
		el.addEventListener('ended', () => (ended = true), { once: true });
		rec.start();
		await el.play();
		const reached = await until(deps, () => ended || el.currentTime * 1000 >= end, end - span.start + SLACK_MS);
		el.pause();
		rec.stop();
		await until(deps, () => stopped, WAIT_MS);
		if (!reached || chunks.length === 0) return null;
		const clip = new Blob(chunks, { type: rec.mimeType || chunks[0].type || 'audio/webm' });
		return clip.size > 0 ? clip : null;
	} catch {
		return null;
	} finally {
		source?.disconnect();
		await ctx.close().catch(() => {});
		el.removeAttribute('src');
		el.load();
	}
}
