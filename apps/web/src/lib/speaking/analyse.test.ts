import { describe, expect, it } from 'vitest';
import { analyse, MAX_TAKE_SECONDS } from './analyse';
import { handleMessage } from './pitch.worker';
import { createAnalyser } from './worker';
import { concat, silence, tone } from '#lib/testing/speechSignals.ts';

const take = (rate: number) =>
	concat(silence(rate, 0.1), tone({ sampleRate: rate, seconds: 0.4, f0: 180 }), silence(rate, 0.1));

describe('analyse', () => {
	it('resamples, tracks and builds the contour of a 48 kHz take', () => {
		const a = analyse(take(48000), 48000);
		expect(a.seconds).toBeCloseTo(0.6, 2);
		expect(a.truncated).toBe(false);
		expect(a.contour.medianHz).toBeCloseTo(180, -0.5);
		expect(a.contour.start).toBeGreaterThan(0.08);
	});

	it('caps a take at the longest length, so the work is bounded', () => {
		const rate = 8000;
		const long = new Float32Array(rate * (MAX_TAKE_SECONDS + 5));
		const a = analyse(long, rate);
		expect(a.truncated).toBe(true);
		expect(a.seconds).toBe(MAX_TAKE_SECONDS);
		expect(a.contour.points).toEqual([]);
	});

	it('takes an empty take', () => {
		expect(analyse(new Float32Array(0), 16000)).toEqual({
			contour: { points: [], medianHz: null, start: 0, end: 0 },
			seconds: 0,
			truncated: false,
			waveform: { rate: 200, min: new Float32Array(0), max: new Float32Array(0), peak: 0, seconds: 0 }
		});
	});
});

describe('the worker', () => {
	it('answers a request with the analysis, keyed by id', () => {
		const out = handleMessage({ id: 7, samples: take(16000), sampleRate: 16000 });
		expect(out.id).toBe(7);
		expect('analysis' in out && out.analysis.contour.medianHz).toBeCloseTo(180, -0.5);
	});

	it('answers a bad request with an error', () => {
		const out = handleMessage({ id: 3, samples: new Float32Array(10), sampleRate: 0 });
		expect(out).toEqual({ id: 3, error: 'bad_sample_rate' });
	});
});

/** A worker double that runs the handler in this thread, asynchronously like a real one. */
class LoopbackWorker {
	onmessage: ((e: MessageEvent) => void) | null = null;
	onerror: ((e: unknown) => void) | null = null;
	posted: unknown[] = [];
	transfers: unknown[][] = [];
	terminated = false;
	postMessage(data: Parameters<typeof handleMessage>[0], transfer: Transferable[] = []) {
		this.posted.push(data);
		this.transfers.push(transfer);
		queueMicrotask(() => this.onmessage?.({ data: handleMessage(data) } as MessageEvent));
	}
	terminate() {
		this.terminated = true;
	}
}

describe('createAnalyser', () => {
	it('sends the samples to the worker (transferred, not copied) and resolves with its answer', async () => {
		const w = new LoopbackWorker();
		const analyser = createAnalyser({ makeWorker: () => w as unknown as Worker });
		const samples = take(16000);
		const a = await analyser.analyse(samples, 16000);
		expect(a.contour.medianHz).toBeCloseTo(180, -0.5);
		expect(w.transfers[0]).toEqual([samples.buffer]);
		analyser.dispose();
		expect(w.terminated).toBe(true);
	});

	it('keeps concurrent requests apart', async () => {
		const w = new LoopbackWorker();
		const analyser = createAnalyser({ makeWorker: () => w as unknown as Worker });
		const [a, b] = await Promise.all([
			analyser.analyse(tone({ sampleRate: 16000, seconds: 0.4, f0: 150 }), 16000),
			analyser.analyse(tone({ sampleRate: 16000, seconds: 0.4, f0: 300 }), 16000)
		]);
		expect(a.contour.medianHz).toBeCloseTo(150, -0.5);
		expect(b.contour.medianHz).toBeCloseTo(300, -0.5);
	});

	it('rejects when the worker reports an error', async () => {
		const analyser = createAnalyser({ makeWorker: () => new LoopbackWorker() as unknown as Worker });
		await expect(analyser.analyse(new Float32Array(10), 0)).rejects.toThrow('bad_sample_rate');
	});

	it('rejects pending requests when the worker fails or is disposed', async () => {
		const w = new LoopbackWorker();
		w.postMessage = () => {};
		const analyser = createAnalyser({ makeWorker: () => w as unknown as Worker });
		const pending = analyser.analyse(take(16000), 16000);
		w.onerror?.(new Event('error'));
		await expect(pending).rejects.toThrow();
		const later = analyser.analyse(take(16000), 16000);
		analyser.dispose();
		await expect(later).rejects.toThrow();
	});

	it('runs in this thread where there is no worker', async () => {
		const analyser = createAnalyser({ makeWorker: () => null });
		const a = await analyser.analyse(take(16000), 16000);
		expect(a.contour.medianHz).toBeCloseTo(180, -0.5);
	});
});
