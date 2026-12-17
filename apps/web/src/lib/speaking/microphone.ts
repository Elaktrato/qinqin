// Microphone capture for speaking practice (#213, used by #136): asks only when started, records with
// MediaRecorder, releases the microphone as soon as the take ends, and decodes the take to samples on the device.
// Nothing is uploaded: the take (blob and samples) lives in memory until the caller drops it. Every way it can fail
// is a state the screen can show (`problem`), never a thrown error at start.

import { toMono } from './resample';
import { MAX_TAKE_SECONDS } from './analyse';

/** Why the microphone cannot be used. */
export type MicrophoneProblem =
	/** The person (or the browser on their behalf) said no. */
	| 'denied'
	/** The page is not allowed to ask (a permissions policy). */
	| 'blocked'
	/** No microphone was found. */
	| 'unavailable'
	/** Another app holds it, or the hardware failed to start. */
	| 'busy'
	/** The browser has no microphone capture or no recorder. */
	| 'unsupported'
	/** Plain http: browsers only give the microphone to secure pages. */
	| 'insecure'
	/** Anything else, including a take that could not be decoded. */
	| 'failed';

export type MicrophoneState =
	| { kind: 'idle' }
	| { kind: 'asking' }
	| { kind: 'recording' }
	| { kind: 'processing' }
	| { kind: 'ready' }
	| { kind: 'problem'; problem: MicrophoneProblem };

/** The permission before asking: what a settings screen shows (design §11, "microphone status"). */
export type MicrophonePermission = 'granted' | 'prompt' | 'denied' | 'unknown' | 'unsupported' | 'insecure';

export interface Take {
	/** The recording as the browser encoded it, for playback (#136). */
	blob: Blob;
	/** Mono samples for the analysis. */
	samples: Float32Array;
	sampleRate: number;
	seconds: number;
}

/** The part of MediaRecorder used here. */
export interface MediaRecorderLike {
	readonly state: 'inactive' | 'recording' | 'paused';
	readonly mimeType: string;
	ondataavailable: ((e: { data: Blob }) => void) | null;
	onstop: (() => void) | null;
	start(): void;
	stop(): void;
}

export interface PermissionDeps {
	/** Whether the page is a secure context. */
	secure: boolean;
	getUserMedia?: (c: MediaStreamConstraints) => Promise<MediaStream>;
	permissions?: { query(d: { name: string }): Promise<{ state: string }> };
}

export interface MicrophoneDeps extends PermissionDeps {
	createRecorder?: (stream: MediaStream) => MediaRecorderLike;
	decode: (blob: Blob) => Promise<{ samples: Float32Array; sampleRate: number }>;
	/** The longest take (default MAX_TAKE_SECONDS); recording stops by itself then. */
	maxSeconds?: number;
	setTimer: (fn: () => void, ms: number) => unknown;
	clearTimer: (id: unknown) => void;
	onState?: (s: MicrophoneState) => void;
}

export interface Microphone {
	readonly state: MicrophoneState;
	/** Asks for the microphone (the browser's prompt the first time) and starts recording. Never throws. */
	start(): Promise<void>;
	/** Ends the take, releases the microphone and decodes the take. */
	stop(): Promise<Take>;
	/** Ends the take and throws it away. */
	cancel(): void;
}

/** microphoneProblem: the problem a getUserMedia or recorder error stands for. */
export function microphoneProblem(error: unknown): MicrophoneProblem {
	const name =
		error instanceof Error || (typeof error === 'object' && error !== null && 'name' in error)
			? String((error as { name: unknown }).name)
			: '';
	switch (name) {
		case 'NotAllowedError':
		case 'PermissionDeniedError':
			return 'denied';
		case 'SecurityError':
			return 'blocked';
		case 'NotFoundError':
		case 'DevicesNotFoundError':
		case 'OverconstrainedError':
			return 'unavailable';
		case 'NotReadableError':
		case 'TrackStartError':
		case 'AbortError':
			return 'busy';
		default:
			return 'failed';
	}
}

/** queryMicrophone: the permission as it stands, without asking. */
export async function queryMicrophone(deps: PermissionDeps): Promise<MicrophonePermission> {
	if (!deps.secure) return 'insecure';
	if (!deps.getUserMedia) return 'unsupported';
	if (!deps.permissions) return 'unknown';
	try {
		const { state } = await deps.permissions.query({ name: 'microphone' });
		return state === 'granted' || state === 'prompt' || state === 'denied' ? state : 'unknown';
	} catch {
		return 'unknown';
	}
}

/** The constraints asked for: the browser's usual voice processing, which keeps the pitch. */
const CONSTRAINTS: MediaStreamConstraints = {
	audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true }
};

/** createMicrophone: one microphone for a run of takes. */
export function createMicrophone(deps: MicrophoneDeps): Microphone {
	let state: MicrophoneState = { kind: 'idle' };
	let stream: MediaStream | null = null;
	let recorder: MediaRecorderLike | null = null;
	let chunks: Blob[] = [];
	let stopped: Promise<Blob> | null = null;
	let timer: unknown = null;

	const set = (s: MicrophoneState) => {
		state = s;
		deps.onState?.(s);
	};
	const release = () => {
		if (timer !== null) deps.clearTimer(timer);
		timer = null;
		for (const t of stream?.getTracks() ?? []) t.stop();
		stream = null;
	};
	/** Ends the recorder (once) and resolves with the whole take. */
	const end = (): Promise<Blob> => {
		if (stopped) return stopped;
		const r = recorder;
		stopped = new Promise<Blob>((resolve) => {
			if (!r || r.state === 'inactive') {
				resolve(new Blob(chunks, { type: r?.mimeType ?? '' }));
				return;
			}
			r.onstop = () => resolve(new Blob(chunks, { type: r.mimeType }));
			r.stop();
		});
		release();
		return stopped;
	};

	return {
		get state() {
			return state;
		},

		async start() {
			if (state.kind === 'asking' || state.kind === 'recording') return;
			if (!deps.secure) return set({ kind: 'problem', problem: 'insecure' });
			if (!deps.getUserMedia || !deps.createRecorder) return set({ kind: 'problem', problem: 'unsupported' });
			set({ kind: 'asking' });
			try {
				stream = await deps.getUserMedia(CONSTRAINTS);
				chunks = [];
				stopped = null;
				recorder = deps.createRecorder(stream);
				recorder.ondataavailable = (e) => {
					if (e.data.size > 0) chunks.push(e.data);
				};
				recorder.start();
			} catch (e) {
				release();
				recorder = null;
				return set({ kind: 'problem', problem: microphoneProblem(e) });
			}
			timer = deps.setTimer(() => void end(), (deps.maxSeconds ?? MAX_TAKE_SECONDS) * 1000);
			set({ kind: 'recording' });
		},

		async stop() {
			if (!recorder) throw new Error('not recording');
			set({ kind: 'processing' });
			const blob = await end();
			recorder = null;
			try {
				const { samples, sampleRate } = await deps.decode(blob);
				set({ kind: 'ready' });
				return { blob, samples, sampleRate, seconds: samples.length / sampleRate };
			} catch (e) {
				set({ kind: 'problem', problem: 'failed' });
				throw e;
			}
		},

		cancel() {
			if (recorder) {
				recorder.ondataavailable = null;
				void end();
			}
			release();
			recorder = null;
			chunks = [];
			set({ kind: 'idle' });
		}
	};
}

/** decodeTake: the browser's decoder, mixed down to mono. */
export async function decodeTake(blob: Blob): Promise<{ samples: Float32Array; sampleRate: number }> {
	const Ctx =
		globalThis.AudioContext ??
		(globalThis as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	if (!Ctx) throw new Error('no audio decoder');
	const ctx = new Ctx();
	try {
		const audio = await ctx.decodeAudioData(await blob.arrayBuffer());
		const channels = Array.from({ length: audio.numberOfChannels }, (_, i) => audio.getChannelData(i));
		return { samples: toMono(channels), sampleRate: audio.sampleRate };
	} finally {
		void ctx.close();
	}
}

/** browserMicrophone: the real microphone of this browser; a take ends by itself after maxSeconds (MAX_TAKE_SECONDS). */
export function browserMicrophone(onState?: (s: MicrophoneState) => void, maxSeconds?: number): Microphone {
	const media = globalThis.navigator?.mediaDevices;
	const Recorder = globalThis.MediaRecorder;
	return createMicrophone({
		secure: globalThis.isSecureContext === true,
		getUserMedia: media?.getUserMedia ? (c) => media.getUserMedia(c) : undefined,
		createRecorder: Recorder ? (s) => new Recorder(s) as unknown as MediaRecorderLike : undefined,
		permissions: globalThis.navigator?.permissions as PermissionDeps['permissions'],
		decode: decodeTake,
		setTimer: (fn, ms) => setTimeout(fn, ms),
		clearTimer: (id) => clearTimeout(id as ReturnType<typeof setTimeout>),
		onState,
		...(maxSeconds ? { maxSeconds } : {})
	});
}
