// Playing the model, the take or both lined up (#492), with Web Audio so the two start on the same clock. The clips
// are decoded on the device (decodeAudioData) when first played and held only while the view is open; dispose()
// stops the sound, drops them and closes the audio context. Nothing is sent anywhere.

import type { PlayPlan } from './slide';

export interface PlaySources {
	model: Blob;
	take: Blob;
}

export interface Playing {
	/** The audio clock's time (seconds) at which the plan's start sounds, and that clock. */
	startsAt: number;
	now: () => number;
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

export interface SlidePlayerDeps {
	makeContext?: () => AudioContextLike | null;
}

function defaultContext(): AudioContextLike | null {
	const Ctx = globalThis.AudioContext ?? (globalThis as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	return Ctx ? new Ctx() : null;
}

/** A little lead so both sources are scheduled before the first one sounds. */
const LEAD = 0.05;

/** createSlidePlayer: one audio context for the view's life. */
export function createSlidePlayer(deps: SlidePlayerDeps = {}): SlidePlayer {
	let ctx: AudioContextLike | null = null;
	let sources: AudioBufferSourceNode[] = [];
	let decoded = new WeakMap<Blob, Promise<AudioBuffer>>();
	let run = 0;

	function context(): AudioContextLike | null {
		if (ctx) return ctx;
		try {
			ctx = (deps.makeContext ?? defaultContext)();
		} catch {
			ctx = null;
		}
		return ctx;
	}

	function buffer(c: AudioContextLike, blob: Blob): Promise<AudioBuffer> {
		let p = decoded.get(blob);
		if (!p) {
			p = blob.arrayBuffer().then((data) => c.decodeAudioData(data));
			decoded.set(blob, p);
		}
		return p;
	}

	function stop(): void {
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

	return {
		async play(plan, clips) {
			stop();
			const mine = run;
			const c = context();
			if (!c) return null;
			try {
				if (c.state === 'suspended') await c.resume?.();
				const buffers = await Promise.all(plan.parts.map((p) => buffer(c, p.track === 'model' ? clips.model : clips.take)));
				if (mine !== run) return null;
				const startsAt = c.currentTime + LEAD;
				plan.parts.forEach((part, k) => {
					const s = c.createBufferSource();
					s.buffer = buffers[k];
					s.connect(c.destination);
					s.start(startsAt + part.delay, Math.min(part.from, buffers[k].duration));
					sources.push(s);
				});
				return { startsAt, now: () => c.currentTime };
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
