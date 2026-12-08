// The pitch analyser (#213): sends a take to the worker and turns its answer into a promise. Where workers are
// missing (or cannot start), the analysis runs in this thread instead; it is bounded by MAX_TAKE_SECONDS.

import { analyse, type Analysis } from './analyse';
import type { AnalyseRequest, AnalyseResponse } from './pitch.worker';

export interface PitchAnalyser {
	/**
	 * The analysis of a mono take. The samples' buffer is handed to the worker (it is unusable afterwards). Rejects
	 * with an Error whose message is an AnalysisError code; screens show their own text for it.
	 */
	analyse(samples: Float32Array, sampleRate: number): Promise<Analysis>;
	/** Stops the worker; pending and later requests are rejected. */
	dispose(): void;
}

export interface AnalyserDeps {
	/** Starts the worker; null (or a throw) runs the analysis in this thread. */
	makeWorker?: () => Worker | null;
}

function defaultWorker(): Worker | null {
	if (typeof Worker === 'undefined') return null;
	return new Worker(new URL('./pitch.worker.ts', import.meta.url), { type: 'module' });
}

/** createAnalyser: one worker for a run of takes. */
export function createAnalyser(deps: AnalyserDeps = {}): PitchAnalyser {
	let worker: Worker | null = null;
	try {
		worker = (deps.makeWorker ?? defaultWorker)();
	} catch {
		worker = null;
	}
	let disposed = false;
	let nextId = 1;
	const pending = new Map<number, { resolve: (a: Analysis) => void; reject: (e: Error) => void }>();
	const failAll = (message: string) => {
		for (const p of pending.values()) p.reject(new Error(message));
		pending.clear();
	};

	if (worker) {
		worker.onmessage = (event: MessageEvent<AnalyseResponse>) => {
			const m = event.data;
			const p = pending.get(m.id);
			if (!p) return;
			pending.delete(m.id);
			if ('analysis' in m) p.resolve(m.analysis);
			else p.reject(new Error(m.error));
		};
		worker.onerror = () => failAll('the pitch analysis stopped');
	}

	return {
		analyse(samples, sampleRate) {
			if (disposed) return Promise.reject(new Error('the analyser is closed'));
			if (!worker) {
				return new Promise((resolve, reject) => {
					if (!(sampleRate > 0)) reject(new Error('bad_sample_rate'));
					else resolve(analyse(samples, sampleRate));
				});
			}
			const id = nextId++;
			const w = worker;
			return new Promise((resolve, reject) => {
				pending.set(id, { resolve, reject });
				const request: AnalyseRequest = { id, samples, sampleRate };
				try {
					w.postMessage(request, [samples.buffer]);
				} catch {
					pending.delete(id);
					reject(new Error('analysis_failed'));
				}
			});
		},
		dispose() {
			disposed = true;
			worker?.terminate();
			failAll('the analyser is closed');
		}
	};
}
