// Runs the pitch analysis off the main thread (#213). Protocol in: {id, samples, sampleRate} (the samples'
// buffer transferred); out: {id, analysis} or {id, error}. Nothing leaves the device.

import { analyse, type Analysis } from './analyse';

export interface AnalyseRequest {
	id: number;
	samples: Float32Array;
	sampleRate: number;
}

export type AnalyseResponse = { id: number; analysis: Analysis } | { id: number; error: string };

/** handleMessage: the answer to one request. */
export function handleMessage(m: AnalyseRequest): AnalyseResponse {
	if (!(m.sampleRate > 0)) return { id: m.id, error: 'bad sample rate' };
	try {
		return { id: m.id, analysis: analyse(m.samples, m.sampleRate) };
	} catch (e) {
		return { id: m.id, error: e instanceof Error ? e.message : String(e) };
	}
}

const scope = globalThis as unknown as {
	WorkerGlobalScope?: unknown;
	onmessage: ((e: MessageEvent<AnalyseRequest>) => void) | null;
	postMessage: (m: AnalyseResponse) => void;
};
if (typeof scope.WorkerGlobalScope === 'function') {
	scope.onmessage = (event) => scope.postMessage(handleMessage(event.data));
}
