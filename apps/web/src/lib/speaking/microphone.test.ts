import { describe, expect, it, vi } from 'vitest';
import {
	createMicrophone,
	microphoneProblem,
	queryMicrophone,
	type MediaRecorderLike,
	type MicrophoneDeps,
	type MicrophoneState
} from './microphone';
import { fakeMicrophone } from '#lib/testing/fakeMicrophone.ts';

function domError(name: string): Error {
	const e = new Error(name);
	e.name = name;
	return e;
}

class FakeTrack {
	stopped = false;
	stop() {
		this.stopped = true;
	}
}

class FakeRecorder implements MediaRecorderLike {
	state: 'inactive' | 'recording' = 'inactive';
	mimeType = 'audio/webm';
	ondataavailable: ((e: { data: Blob }) => void) | null = null;
	onstop: (() => void) | null = null;
	start() {
		this.state = 'recording';
	}
	stop() {
		this.state = 'inactive';
		this.ondataavailable?.({ data: new Blob(['abc'], { type: this.mimeType }) });
		this.onstop?.();
	}
}

function setup(over: Partial<MicrophoneDeps> = {}) {
	const tracks = [new FakeTrack()];
	const stream = { getTracks: () => tracks } as unknown as MediaStream;
	const recorder = new FakeRecorder();
	const states: MicrophoneState[] = [];
	const timers: (() => void)[] = [];
	const deps: MicrophoneDeps = {
		secure: true,
		getUserMedia: vi.fn(async () => stream),
		createRecorder: () => recorder,
		decode: vi.fn(async () => ({ samples: new Float32Array(16000), sampleRate: 16000 })),
		setTimer: (fn) => {
			timers.push(fn);
			return timers.length;
		},
		clearTimer: () => {},
		onState: (s) => states.push(s),
		...over
	};
	return { mic: createMicrophone(deps), deps, tracks, recorder, states, timers };
}

describe('microphoneProblem', () => {
	it('names what went wrong so the screen can say it', () => {
		expect(microphoneProblem(domError('NotAllowedError'))).toBe('denied');
		expect(microphoneProblem(domError('PermissionDeniedError'))).toBe('denied');
		expect(microphoneProblem(domError('SecurityError'))).toBe('blocked');
		expect(microphoneProblem(domError('NotFoundError'))).toBe('unavailable');
		expect(microphoneProblem(domError('OverconstrainedError'))).toBe('unavailable');
		expect(microphoneProblem(domError('NotReadableError'))).toBe('busy');
		expect(microphoneProblem(new Error('boom'))).toBe('failed');
	});
});

describe('queryMicrophone', () => {
	it('reads the permission without asking', async () => {
		const query = vi.fn(async () => ({ state: 'denied' }));
		expect(
			await queryMicrophone({
				secure: true,
				getUserMedia: async () => ({}) as MediaStream,
				permissions: { query }
			})
		).toBe('denied');
		expect(query).toHaveBeenCalledWith({ name: 'microphone' });
	});

	it('is unknown where the browser cannot say, and says when it cannot work at all', async () => {
		const g = async () => ({}) as MediaStream;
		expect(await queryMicrophone({ secure: true, getUserMedia: g })).toBe('unknown');
		expect(
			await queryMicrophone({
				secure: true,
				getUserMedia: g,
				permissions: { query: async () => Promise.reject(new TypeError()) }
			})
		).toBe('unknown');
		expect(await queryMicrophone({ secure: false, getUserMedia: g })).toBe('insecure');
		expect(await queryMicrophone({ secure: true })).toBe('unsupported');
	});
});

describe('createMicrophone', () => {
	it('asks, records, and on stop releases the microphone and gives the take', async () => {
		const { mic, deps, tracks, states } = setup();
		expect(mic.state).toEqual({ kind: 'idle' });
		await mic.start();
		expect(deps.getUserMedia).toHaveBeenCalledWith({
			audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true }
		});
		expect(mic.state.kind).toBe('recording');
		const take = await mic.stop();
		expect(take.sampleRate).toBe(16000);
		expect(take.seconds).toBe(1);
		expect(take.blob.type).toBe('audio/webm');
		expect(tracks.every((t) => t.stopped)).toBe(true);
		expect(states.map((s) => s.kind)).toEqual(['asking', 'recording', 'processing', 'ready']);
	});

	it('is denied, and holds no microphone, when the person says no', async () => {
		const { mic } = setup({ getUserMedia: async () => Promise.reject(domError('NotAllowedError')) });
		await mic.start();
		expect(mic.state).toEqual({ kind: 'problem', problem: 'denied' });
		await expect(mic.stop()).rejects.toThrow();
	});

	it('is unavailable without a microphone, unsupported without the APIs, insecure on plain http', async () => {
		const none = setup({ getUserMedia: async () => Promise.reject(domError('NotFoundError')) });
		await none.mic.start();
		expect(none.mic.state).toEqual({ kind: 'problem', problem: 'unavailable' });

		const old = setup({ getUserMedia: undefined });
		await old.mic.start();
		expect(old.mic.state).toEqual({ kind: 'problem', problem: 'unsupported' });

		const noRecorder = setup({ createRecorder: undefined });
		await noRecorder.mic.start();
		expect(noRecorder.mic.state).toEqual({ kind: 'problem', problem: 'unsupported' });

		const http = setup({ secure: false });
		await http.mic.start();
		expect(http.mic.state).toEqual({ kind: 'problem', problem: 'insecure' });
		expect(http.deps.getUserMedia).not.toHaveBeenCalled();
	});

	it('stops by itself at the longest take', async () => {
		const { mic, recorder, timers, tracks } = setup({ maxSeconds: 20 });
		await mic.start();
		expect(timers.length).toBe(1);
		timers[0]();
		expect(recorder.state).toBe('inactive');
		expect(tracks[0].stopped).toBe(true);
		const take = await mic.stop();
		expect(take.seconds).toBe(1);
	});

	it('cancel throws the take away and releases the microphone', async () => {
		const { mic, deps, tracks } = setup();
		await mic.start();
		mic.cancel();
		expect(tracks[0].stopped).toBe(true);
		expect(mic.state).toEqual({ kind: 'idle' });
		expect(deps.decode).not.toHaveBeenCalled();
	});

	it('reports a take that cannot be decoded', async () => {
		const { mic } = setup({ decode: async () => Promise.reject(new Error('bad audio')) });
		await mic.start();
		await expect(mic.stop()).rejects.toThrow('bad audio');
		expect(mic.state).toEqual({ kind: 'problem', problem: 'failed' });
	});
});

describe('fakeMicrophone (the test double)', () => {
	it('plays a prepared take through the same interface', async () => {
		const states: string[] = [];
		const mic = fakeMicrophone({ samples: new Float32Array(8000), sampleRate: 8000 }, (s) => states.push(s.kind));
		await mic.start();
		const take = await mic.stop();
		expect(take.seconds).toBe(1);
		expect(states).toEqual(['asking', 'recording', 'processing', 'ready']);
	});

	it('can stand for a refusal', async () => {
		const mic = fakeMicrophone({ problem: 'denied' });
		await mic.start();
		expect(mic.state).toEqual({ kind: 'problem', problem: 'denied' });
	});
});
