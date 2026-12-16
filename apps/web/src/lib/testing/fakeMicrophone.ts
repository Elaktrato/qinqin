// A microphone test double for speaking (#213): plays a prepared take, or stands for a problem, through the same
// interface as the real one (lib/speaking/microphone.ts), with the same state sequence.

import type { Microphone, MicrophoneProblem, MicrophoneState, Take } from '#lib/speaking/microphone.ts';

export type FakeTake = { samples: Float32Array; sampleRate: number } | { problem: MicrophoneProblem };

/**
 * A microphone test double that plays a prepared take (or stands for a problem) through the real interface's states.
 */
export function fakeMicrophone(take: FakeTake, onState?: (s: MicrophoneState) => void): Microphone {
	let state: MicrophoneState = { kind: 'idle' };
	const set = (s: MicrophoneState) => {
		state = s;
		onState?.(s);
	};
	return {
		get state() {
			return state;
		},
		async start() {
			set({ kind: 'asking' });
			if ('problem' in take) set({ kind: 'problem', problem: take.problem });
			else set({ kind: 'recording' });
		},
		async stop(): Promise<Take> {
			if ('problem' in take || state.kind !== 'recording') throw new Error('not recording');
			set({ kind: 'processing' });
			set({ kind: 'ready' });
			return {
				blob: new Blob([], { type: 'audio/wav' }),
				samples: take.samples.slice(),
				sampleRate: take.sampleRate,
				seconds: take.samples.length / take.sampleRate
			};
		},
		cancel() {
			set({ kind: 'idle' });
		}
	};
}
