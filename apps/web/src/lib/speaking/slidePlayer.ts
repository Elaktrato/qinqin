// Playing the model, the take or both lined up (#492), with Web Audio so the two start on the same clock. The clips
// are decoded on the device (decodeAudioData) when first played and held only while the view is open; dispose()
// stops the sound, drops them and closes the audio context. Nothing is sent anywhere.

import type { PlayPlan } from './slide';

export interface PlaySources {
	/** The model clip; null where the model is a voice (nothing to decode): only the take plays then. */
	model: Blob | null;
	take: Blob;
}

export interface Playing {
	/** The audio clock's time (seconds) at which the plan's start sounds, and that clock. */
	startsAt: number;
	now: () => number;
	/** False once stopped (or replaced by another play): a play head stops then. */
	active: () => boolean;
}

export interface SlidePlayer {
	/** Stops what plays and plays `plan`; null when there is no audio here. */
	play(plan: PlayPlan, sources: PlaySources): Promise<Playing | null>;
	stop(): void;
	dispose(): void;
}

/** The part of AudioContext used here. */
export interface AudioContextLike {
	readonly currentTime: number;
	readonly destination: AudioNode;
	state?: string;
	resume?(): Promise<void>;
	close(): Promise<void>;
	decodeAudioData(data: ArrayBuffer): Promise<AudioBuffer>;
	createBufferSource(): AudioBufferSourceNode;
}

/** Safari's navigator.audioSession (iOS 17+): its type decides whether the silent switch mutes Web Audio. */
export interface AudioSessionLike {
	type: string;
}

export interface SlidePlayerDeps {
	makeContext?: () => AudioContextLike | null;
	/** The audio session, where there is one (default: navigator.audioSession). */
	audioSession?: () => AudioSessionLike | null | undefined;
}

function defaultContext(): AudioContextLike | null {
	const Ctx =
		globalThis.AudioContext ??
		(globalThis as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	return Ctx ? new Ctx() : null;
}

function defaultSession(): AudioSessionLike | null | undefined {
	return (globalThis.navigator as unknown as { audioSession?: AudioSessionLike } | undefined)?.audioSession;
}

/** A little lead so both sources are scheduled before the first one sounds. */
const LEAD = 0.05;

/** createSlidePlayer: one audio context for the view's life. */
export function createSlidePlayer(deps: SlidePlayerDeps = {}): SlidePlayer {
	let ctx: AudioContextLike | null = null;
	let sources: AudioBufferSourceNode[] = [];
	let decoded = new WeakMap<Blob, Promise<AudioBuffer>>();
	let run = 0;
	/** The session type before playback set it, to give back on stop (recording needs its own type on iOS). */
	let priorSession: string | null = null;

	function context(): AudioContextLike | null {
		if (ctx) return ctx;
		try {
			ctx = (deps.makeContext ?? defaultContext)();
		} catch {
			ctx = null;
		}
		return ctx;
	}

	function session(): AudioSessionLike | null {
		try {
			const s = (deps.audioSession ?? defaultSession)();
			return s && typeof s.type === 'string' ? s : null;
		} catch {
			return null;
		}
	}

	// On iOS the silent switch mutes Web Audio unless the session is for playback (the panel's <audio> buttons are
	// not muted, so the side-by-side view would be silent beside them). Elsewhere there is no audioSession: nothing.
	function claimSession(): void {
		const s = session();
		if (!s || s.type === 'playback') return;
		try {
			priorSession ??= s.type;
			s.type = 'playback';
		} catch {
			priorSession = null;
		}
	}

	function releaseSession(): void {
		if (priorSession === null) return;
		const s = session();
		try {
			if (s) s.type = priorSession;
		} catch {
			// Left as it is.
		}
		priorSession = null;
	}

	function buffer(c: AudioContextLike, blob: Blob): Promise<AudioBuffer> {
		let p = decoded.get(blob);
		if (!p) {
			p = blob.arrayBuffer().then((data) => c.decodeAudioData(data));
			decoded.set(blob, p);
		}
		return p;
	}

	function silence(): void {
		run++;
		for (const s of sources) {
			try {
				s.stop();
			} catch {
				// Never started or already ended.
			}
			s.disconnect();
		}
		sources = [];
	}

	function stop(): void {
		silence();
		releaseSession();
	}

	return {
		async play(plan, clips) {
			silence();
			const mine = run;
			const c = context();
			if (!c) return null;
			const blobs = plan.parts.map((p) => (p.track === 'model' ? clips.model : clips.take));
			if (blobs.some((b) => b === null)) return null;
			try {
				claimSession();
				// Suspended, or "interrupted" on iOS (a call, another app's audio): the clock stands still until resumed.
				if (c.state !== undefined && c.state !== 'running') await c.resume?.();
				const buffers = await Promise.all(blobs.map((b) => buffer(c, b as Blob)));
				if (mine !== run) return null;
				const startsAt = c.currentTime + LEAD;
				plan.parts.forEach((part, k) => {
					const s = c.createBufferSource();
					s.buffer = buffers[k];
					s.connect(c.destination);
					const from = Math.min(part.from, buffers[k].duration);
					s.start(startsAt + part.delay, from, Math.max(0, part.length));
					sources.push(s);
				});
				return { startsAt, now: () => c.currentTime, active: () => mine === run };
			} catch {
				return null;
			}
		},
		stop,
		dispose() {
			stop();
			decoded = new WeakMap();
			void ctx?.close().catch(() => undefined);
			ctx = null;
		}
	};
}
