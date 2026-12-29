import { describe, expect, it } from 'vitest';
import { GRACE_MS, LEAD_MS, TAIL_MS, recordingVoice, spanOf, type RecordingElement } from './recordingVoice';

type W = [number, number, number, number, number];
// Two sentences in paragraph 0 ("Ab cd. Ef gh.") and one in paragraph 1 ("Ij.").
const words: W[] = [
	[0, 0, 2, 1000, 1300],
	[0, 3, 5, 1350, 1700],
	[0, 7, 9, 2500, 2800],
	[0, 10, 12, 2850, 3200],
	[1, 0, 2, 4000, 4400]
];

describe('spanOf', () => {
	it('plays a sentence from its first word to its last, with a little before and after', () => {
		expect(spanOf(words, { p: 0, start: 0, end: 6 })).toEqual({ startMs: 1000 - LEAD_MS, endMs: 1700 + TAIL_MS });
		expect(spanOf(words, { p: 0, start: 7, end: 13 })).toEqual({ startMs: 2500 - LEAD_MS, endMs: 3200 + TAIL_MS });
	});

	it('never reaches into the words around it', () => {
		const tight: W[] = [
			[0, 0, 2, 1000, 1300],
			[0, 3, 5, 1350, 1700]
		];
		expect(spanOf(tight, { p: 0, start: 3, end: 5 })).toEqual({ startMs: 1300, endMs: 1700 + TAIL_MS });
		expect(spanOf(tight, { p: 0, start: 0, end: 2 })).toEqual({ startMs: 1000 - LEAD_MS, endMs: 1350 });
	});

	it('finds nothing for a place without timed words', () => {
		expect(spanOf(words, { p: 2, start: 0, end: 4 })).toBeNull();
		expect(spanOf(words, { p: 0, start: 5, end: 7 })).toBeNull();
		expect(spanOf([], { p: 0, start: 0, end: 4 })).toBeNull();
	});
});

class FakeAudio implements RecordingElement {
	src = '';
	currentTime = 0;
	playbackRate = 1;
	paused = true;
	log: string[] = [];
	play(): Promise<void> {
		this.paused = false;
		this.log.push(`play ${this.src} @${this.currentTime}`);
		return Promise.resolve();
	}
	pause(): void {
		this.paused = true;
		this.log.push('pause');
	}
	addEventListener(): void {}
	removeEventListener(): void {}
}

function harness() {
	const el = new FakeAudio();
	const timers: { fn: () => void; at: number; id: number }[] = [];
	let now = 0;
	let next = 1;
	const voice = recordingVoice({
		timing: () => ({ durationMs: 5000, words }),
		audio: () => Promise.resolve('blob:chapter'),
		element: () => el,
		setTimer: (fn, ms) => {
			const id = next++;
			timers.push({ fn, at: now + ms, id });
			return id;
		},
		clearTimer: (h) => {
			const i = timers.findIndex((t) => t.id === h);
			if (i >= 0) timers.splice(i, 1);
		}
	});
	/** run moves the clock to `ms` (the recording plays along) and fires the timers due. */
	const run = async (ms: number): Promise<void> => {
		while (timers.length > 0) {
			timers.sort((a, b) => a.at - b.at);
			if (timers[0].at > ms) break;
			const t = timers.shift()!;
			if (!el.paused) el.currentTime += (t.at - now) / 1000;
			now = t.at;
			t.fn();
			await Promise.resolve();
		}
		if (!el.paused) el.currentTime += (ms - now) / 1000;
		now = ms;
	};
	return { el, voice, run };
}

const flush = () => new Promise((r) => setTimeout(r, 0));

describe('recordingVoice', () => {
	it('plays a sentence from its start and ends at its end', async () => {
		const { el, voice, run } = harness();
		expect(await voice.check('de')).toBe('ok');
		const end = voice.speak('Ab cd.', 'de', 1, { p: 0, start: 0, end: 6 });
		await flush();
		expect(el.log).toEqual([`play blob:chapter @${(1000 - LEAD_MS) / 1000}`]);
		await run(2000);
		expect(await end).toBe('ended');
	});

	it('goes on into the next sentence without a seek, and pauses when none follows', async () => {
		const { el, voice, run } = harness();
		const first = voice.speak('Ab cd.', 'de', 1, { p: 0, start: 0, end: 6 });
		await flush();
		await run(1100);
		expect(await first).toBe('ended');
		const at = el.currentTime;
		const second = voice.speak('Ef gh.', 'de', 1, { p: 0, start: 7, end: 13 });
		await flush();
		// Close enough to the next sentence: the recording plays on from where it is.
		expect(el.currentTime).toBe(at);
		await run(3000);
		expect(await second).toBe('ended');
		await run(3000 + GRACE_MS + 10);
		expect(el.paused).toBe(true);
	});

	it('is interrupted by stop and fails a place without timing', async () => {
		const { el, voice } = harness();
		const playing = voice.speak('Ab cd.', 'de', 1, { p: 0, start: 0, end: 6 });
		await flush();
		voice.stop();
		expect(await playing).toBe('interrupted');
		expect(el.paused).toBe(true);
		expect(await voice.speak('?', 'de', 1, { p: 5, start: 0, end: 1 })).toBe('failed');
		expect(await voice.speak('no place', 'de', 1)).toBe('failed');
	});

	it('has no voice without timings or when the recording cannot be had', async () => {
		const none = recordingVoice({ timing: () => null, audio: () => Promise.resolve('blob:x') });
		expect(await none.check('de')).toBe('missing');
		const broken = recordingVoice({
			timing: () => ({ durationMs: 1, words }),
			audio: () => Promise.reject(new Error('502'))
		});
		expect(await broken.check('de')).toBe('missing');
	});
});
