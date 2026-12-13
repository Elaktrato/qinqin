import { describe, expect, it } from 'vitest';
import { cutClip, type CutDeps } from './cutClip';
import { CLIP_MAX_MS } from './lineClips';

/**
 * A media element, a Web Audio graph and a recorder in memory: the element plays only when the test moves its time
 * (`advance`), the recorder hands over one chunk when it stops. `log` keeps the order of what the cut did.
 */
function fakes(opts: { recorder?: boolean; context?: boolean; chunk?: number; stall?: boolean } = {}) {
	const log: string[] = [];
	let tick: (() => void) | null = null;
	const el = new EventTarget() as EventTarget & Record<string, unknown>;
	let time = 0;
	Object.assign(el, {
		readyState: 0,
		paused: true,
		muted: false,
		preload: '',
		removeAttribute: (name: string) => log.push(`removeAttribute ${name}`),
		load: () => log.push('load'),
		play: async () => {
			log.push(`play at ${time}`);
			el.paused = false;
		},
		pause: () => {
			log.push(`pause at ${Math.round(time * 1000)}`);
			el.paused = true;
		}
	});
	Object.defineProperty(el, 'src', {
		set: (v: string) => {
			log.push(`src ${v}`);
			queueMicrotask(() => {
				el.readyState = 1;
				el.dispatchEvent(new Event('loadedmetadata'));
			});
		}
	});
	Object.defineProperty(el, 'currentTime', {
		get: () => time,
		set: (v: number) => {
			time = v;
			log.push(`seek ${Math.round(v * 1000)}`);
			queueMicrotask(() => el.dispatchEvent(new Event('seeked')));
		}
	});
	const rec = new EventTarget() as EventTarget & Record<string, unknown>;
	Object.assign(rec, {
		mimeType: 'audio/webm;codecs=opus',
		state: 'inactive',
		start: () => {
			log.push('record');
			rec.state = 'recording';
		},
		stop: () => {
			log.push('stop recording');
			rec.state = 'inactive';
			queueMicrotask(() => {
				const data = new Event('dataavailable') as Event & { data: Blob };
				data.data = new Blob([new Uint8Array(opts.chunk ?? 64)]);
				rec.dispatchEvent(data);
				rec.dispatchEvent(new Event('stop'));
			});
		}
	});
	const deps: CutDeps = {
		element: () => el as unknown as HTMLMediaElement,
		context: () =>
			opts.context === false
				? null
				: ({
						state: 'suspended',
						resume: async () => void log.push('resume'),
						close: async () => void log.push('close'),
						createMediaElementSource: (m: unknown) => {
							log.push(m === el ? 'source of the element' : 'source of something else');
							return {
								connect: (to: { stream: unknown }) =>
									log.push(to.stream === 'stream' ? 'to the recorder only' : 'to somewhere else'),
								disconnect: () => log.push('disconnect')
							};
						},
						createMediaStreamDestination: () => ({ stream: 'stream' })
					} as unknown as AudioContext),
		recorder: (stream) => {
			log.push(stream === ('stream' as unknown as MediaStream) ? 'recorder on the graph' : 'recorder elsewhere');
			return opts.recorder === false ? null : (rec as unknown as MediaRecorder);
		},
		every: (fn) => {
			tick = fn;
			return () => {
				tick = null;
			};
		}
	};
	/** Plays on to `ms` and lets the cut look (one tick of its timer). */
	const advance = async (ms: number) => {
		if (!opts.stall && !el.paused) time = ms / 1000;
		tick?.();
		await new Promise((r) => setTimeout(r, 0));
	};
	return { deps, log, advance, el, waiting: () => tick !== null };
}

/** Runs the cut and plays the element on by 100 ms steps from `from` until the cut is done. */
async function run(f: ReturnType<typeof fakes>, span: { start: number; end: number }, steps = 400) {
	const out = cutClip('blob:video', span, f.deps);
	let done = false;
	void out.then(() => (done = true));
	let ms = span.start;
	for (let i = 0; i < steps && !done; i++) {
		await f.advance(ms);
		ms += 100;
	}
	return out;
}

describe('cutting a line’s sound on the device (#554 stage 3)', () => {
	it('records the line’s span at 1× through Web Audio to a recorder only, never to the speakers', async () => {
		const f = fakes();
		const blob = await run(f, { start: 1500, end: 2500 });
		expect(blob?.size).toBe(64);
		expect(blob?.type).toBe('audio/webm;codecs=opus');
		const log = f.log;
		expect(log.slice(0, 5)).toEqual([
			'src blob:video',
			'source of the element',
			'to the recorder only',
			'recorder on the graph',
			'seek 1500'
		]);
		// Recording starts after the seek and before the element plays; it stops once the line's end is reached.
		expect(log.indexOf('record')).toBeGreaterThan(log.indexOf('seek 1500'));
		expect(log.indexOf('record')).toBeLessThan(log.findIndex((l) => l.startsWith('play')));
		expect(log).toContain('resume');
		const pause = log.find((l) => l.startsWith('pause at'));
		expect(Number(pause?.split(' ').at(-1))).toBeGreaterThanOrEqual(2500);
		expect(Number(pause?.split(' ').at(-1))).toBeLessThan(2700);
		expect(log.indexOf('stop recording')).toBeGreaterThan(log.indexOf(pause!));
		// The element and the graph are let go.
		expect(log.slice(-4)).toEqual(['disconnect', 'close', 'removeAttribute src', 'load']);
		expect(f.waiting()).toBe(false);
	});

	it('cuts a long line at CLIP_MAX_MS', async () => {
		const f = fakes();
		await run(f, { start: 0, end: 60_000 });
		const pause = Number(
			f.log
				.find((l) => l.startsWith('pause at'))
				?.split(' ')
				.at(-1)
		);
		expect(pause).toBeGreaterThanOrEqual(CLIP_MAX_MS);
		expect(pause).toBeLessThan(CLIP_MAX_MS + 200);
	});

	it('gives nothing without Web Audio or a recorder, for an empty span, an empty recording or a stalled video', async () => {
		expect(await run(fakes({ context: false }), { start: 0, end: 1000 })).toBeNull();
		const noRecorder = fakes({ recorder: false });
		expect(await run(noRecorder, { start: 0, end: 1000 })).toBeNull();
		expect(noRecorder.log).toContain('close');
		expect(await run(fakes(), { start: 1000, end: 1000 })).toBeNull();
		expect(await run(fakes({ chunk: 0 }), { start: 0, end: 1000 })).toBeNull();
		const stalled = fakes({ stall: true });
		expect(await run(stalled, { start: 0, end: 1000 })).toBeNull();
		expect(stalled.log).toContain('close');
		expect(stalled.waiting()).toBe(false);
	});
});
