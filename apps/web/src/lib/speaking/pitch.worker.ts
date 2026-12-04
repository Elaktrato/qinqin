// Runs the pitch analysis off the main thread (#213). Protocol in: {id, samples, sampleRate} (the samples'
// buffer transferred); out: {id, analysis} or {id, error} with an error code (never shown as text). Nothing leaves
// the device.

import { analyse, type Analysis } from './analyse';

export interface AnalyseRequest {
	id: number;
	samples: Float32Array;
	sampleRate: number;
}

/** Why an analysis failed: a request without a usable sample rate, or anything else. */
export type AnalysisError = 'bad_sample_rate' | 'analysis_failed';

export type AnalyseResponse = { id: number; analysis: Analysis } | { id: number; error: AnalysisError };

/** handleMessage: the answer to one request. */
export function handleMessage(m: AnalyseRequest): AnalyseResponse {
	if (!(m.sampleRate > 0)) return { id: m.id, error: 'bad_sample_rate' };
	try {
		return { id: m.id, analysis: analyse(m.samples, m.sampleRate) };
	} catch {
		return { id: m.id, error: 'analysis_failed' };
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
