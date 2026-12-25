import { describe, expect, it } from 'vitest';
import type { ListenItem } from './playlist';
import {
	GAP_MS,
	ListenRunner,
	SHORT_GAP_MS,
	type ListenDeps,
	type ListenOptions,
	type PreparedWord
} from './runner.svelte';

const item = (entryId: number): ListenItem => ({ entryId, due: true });

function word(entryId: number, extra: Partial<PreparedWord> = {}): PreparedWord {
	return {
		item: item(entryId),
		written: `w${entryId}`,
		word: { text: `w${entryId}`, lang: 'zh', clips: [] },
		meaning: { text: `m${entryId}`, lang: 'en' },
		sentence: null,
		...extra
	};
}

/** A fake voice: each say waits until the test lets it end (or ends at once with `instant`). */
function fakeDeps(words: Record<number, PreparedWord | null>, instant = true) {
	const log: string[] = [];
	const pending: (() => void)[] = [];
	let silenced = 0;
	const deps: ListenDeps = {
		prepare: async (i) => words[i.entryId] ?? null,
		say: (r) => {
			log.push(`say ${r.lang}:${r.text}`);
			if (instant) return Promise.resolve();
			return new Promise<void>((resolve) => pending.push(resolve));
		},
		silence: () => {
			silenced += 1;
			pending.splice(0).forEach((end) => end());
		},
		sleep: (ms, signal) => {
			log.push(`wait ${ms}`);
			return signal.aborted ? Promise.resolve() : Promise.resolve();
		}
	};
	return {
		deps,
		log,
		endSay: () => pending.shift()?.(),
		get silenced() {
			return silenced;
		}
	};
}

/** Lets every queued promise settle. */
async function settle(): Promise<void> {
	for (let i = 0; i < 50; i++) await Promise.resolve();
}

const options =
	(o: Partial<ListenOptions> = {}): (() => ListenOptions) =>
	() => ({
		pause: 3,
		repeatWord: false,
		sentences: false,
		...o
	});

describe('ListenRunner', () => {
	it('says each word, waits the answer pause, says the meaning, then goes on after a gap', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) });
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		expect(f.log).toEqual([
			'say zh:w1',
			'wait 3000',
			'say en:m1',
			`wait ${GAP_MS}`,
			'say zh:w2',
			'wait 3000',
			'say en:m2'
		]);
		expect(r.status).toBe('done');
		expect(r.heard).toBe(2);
	});

	it('says the word again and the sentence with its translation when asked', async () => {
		const f = fakeDeps({ 1: word(1, { sentence: { text: 's1', translation: 't1', translationLang: 'hr' } }) });
		const r = new ListenRunner([item(1)], f.deps, options({ pause: 5, repeatWord: true, sentences: true }));
		r.play();
		await settle();
		expect(f.log).toEqual([
			'say zh:w1',
			'wait 5000',
			'say en:m1',
			`wait ${SHORT_GAP_MS}`,
			'say zh:w1',
			`wait ${SHORT_GAP_MS}`,
			'say zh:s1',
			`wait ${SHORT_GAP_MS}`,
			'say hr:t1'
		]);
	});

	it('reads the translation in its own language, also for a word without a meaning', async () => {
		const sentence = { text: 's1', translation: 't1', translationLang: 'en' };
		const f = fakeDeps({ 1: word(1, { meaning: null, sentence }) });
		const r = new ListenRunner([item(1)], f.deps, options({ sentences: true }));
		r.play();
		await settle();
		expect(f.log).toEqual([
			'say zh:w1',
			'wait 3000',
			`wait ${SHORT_GAP_MS}`,
			'say zh:s1',
			`wait ${SHORT_GAP_MS}`,
			'say en:t1'
		]);
	});

	it('starts the next word at its first step when moved while paused', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) }, false);
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		f.endSay();
		await settle();
		expect(r.phase).toBe('meaning');
		r.pause();
		r.next();
		await settle();
		expect(r.current?.written).toBe('w2');
		expect(r.phase).toBe('word');
	});

	it('asks again for a word that could not be made ready', async () => {
		let calls = 0;
		const f = fakeDeps({});
		f.deps.prepare = async (i) => {
			calls += 1;
			if (calls === 1) throw new Error('offline');
			return word(i.entryId);
		};
		const r = new ListenRunner([item(1)], f.deps, options());
		r.play();
		await settle();
		expect(r.status).toBe('done');
		expect(r.heard).toBe(0);
		r.play();
		await settle();
		expect(r.heard).toBe(1);
	});

	it('skips a word that cannot be made ready', async () => {
		const f = fakeDeps({ 2: word(2) });
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		expect(f.log[0]).toBe('say zh:w2');
		expect(r.heard).toBe(1);
	});

	it('pauses in the middle of a word and starts that word again on play', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) }, false);
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		expect(r.status).toBe('playing');
		expect(r.phase).toBe('word');
		r.pause();
		await settle();
		expect(r.status).toBe('paused');
		expect(r.index).toBe(0);
		expect(f.log).toEqual(['say zh:w1']);
		r.play();
		await settle();
		expect(f.log).toEqual(['say zh:w1', 'say zh:w1']);
		f.endSay();
		await settle();
		expect(r.phase).toBe('meaning');
	});

	it('moves to the next and previous word, and ends after the last', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) }, false);
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		r.next();
		await settle();
		expect(r.index).toBe(1);
		expect(r.current?.written).toBe('w2');
		expect(f.log.at(-1)).toBe('say zh:w2');
		r.previous();
		await settle();
		expect(r.index).toBe(0);
		expect(f.log.at(-1)).toBe('say zh:w1');
		r.next();
		r.next();
		await settle();
		expect(r.status).toBe('done');
		expect(r.heard).toBe(0);
	});

	it('moves while paused without playing, showing the new word', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) }, false);
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.next();
		await settle();
		expect(r.status).toBe('paused');
		expect(r.index).toBe(1);
		expect(r.current?.written).toBe('w2');
		expect(f.log).toEqual([]);
	});

	it('plays the session again from the start once done', async () => {
		const f = fakeDeps({ 1: word(1) });
		const r = new ListenRunner([item(1)], f.deps, options());
		r.play();
		await settle();
		expect(r.status).toBe('done');
		r.play();
		await settle();
		expect(f.log.filter((l) => l === 'say zh:w1')).toHaveLength(2);
		expect(r.heard).toBe(1);
	});

	it('resumes on the next word after a pause in the gap, the finished word counted', async () => {
		let paused = false;
		const f = fakeDeps({ 1: word(1), 2: word(2) });
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		const sleep = f.deps.sleep;
		f.deps.sleep = (ms, signal) => {
			if (ms === GAP_MS && !paused) {
				paused = true;
				r.pause();
			}
			return sleep(ms, signal);
		};
		r.play();
		await settle();
		expect(r.status).toBe('paused');
		expect(r.index).toBe(0);
		expect(r.heard).toBe(1);
		r.play();
		await settle();
		expect(f.log.filter((l) => l === 'say zh:w1')).toHaveLength(1);
		expect(r.status).toBe('done');
		expect(r.heard).toBe(2);
	});

	it('shows the word once ready when paused while it loads', async () => {
		let release: () => void = () => {};
		const f = fakeDeps({}, false);
		f.deps.prepare = (i) => new Promise((resolve) => (release = () => resolve(word(i.entryId))));
		const r = new ListenRunner([item(1)], f.deps, options());
		r.play();
		await settle();
		expect(r.status).toBe('loading');
		r.pause();
		release();
		await settle();
		expect(r.status).toBe('paused');
		expect(r.current?.written).toBe('w1');
		expect(f.log).toEqual([]);
	});

	it('keeps the step label through the short pauses inside a word', async () => {
		const phases: string[] = [];
		const f = fakeDeps({ 1: word(1), 2: word(2) });
		const sleep = f.deps.sleep;
		const r = new ListenRunner([item(1), item(2)], f.deps, options({ repeatWord: true }));
		f.deps.sleep = (ms, signal) => {
			phases.push(`${r.phase}@${ms}`);
			return sleep(ms, signal);
		};
		r.play();
		await settle();
		expect(phases.slice(0, 3)).toEqual(['answer@3000', `meaning@${SHORT_GAP_MS}`, `gap@${GAP_MS}`]);
	});

	it('ignores next and previous once done (a headset button)', async () => {
		const f = fakeDeps({ 1: word(1), 2: word(2) });
		const r = new ListenRunner([item(1), item(2)], f.deps, options());
		r.play();
		await settle();
		expect(r.status).toBe('done');
		r.previous();
		r.next();
		await settle();
		expect(r.status).toBe('done');
		expect(r.heard).toBe(2);
	});

	it('ignores play while already playing (a headset button)', async () => {
		const f = fakeDeps({ 1: word(1) }, false);
		const r = new ListenRunner([item(1)], f.deps, options());
		r.play();
		await settle();
		r.play();
		await settle();
		expect(f.log).toEqual(['say zh:w1']);
	});

	it('stop silences the voice', async () => {
		const f = fakeDeps({ 1: word(1) }, false);
		const r = new ListenRunner([item(1)], f.deps, options());
		r.play();
		await settle();
		r.stop();
		expect(f.silenced).toBeGreaterThan(0);
		expect(r.status).toBe('paused');
	});
});

describe('a new word', () => {
	const fresh = {
		entryId: 7,
		written: 'w7',
		deck: { id: 'd', name: 'D', source: 'course' as const }
	};

	it('is introduced without an answer pause, said twice, and told to the page as heard', async () => {
		const intro: ListenItem = { entryId: 7, due: false, fresh: { word: fresh, step: 'intro' } };
		const f = fakeDeps({ 7: { ...word(7), item: intro } });
		const heard: ListenItem[] = [];
		const r = new ListenRunner([intro], { ...f.deps, heard: (i) => heard.push(i) }, () => ({
			pause: 5,
			repeatWord: false,
			sentences: false
		}));
		r.play();
		await settle();
		expect(f.log).toEqual([`say zh:w7`, `wait ${SHORT_GAP_MS}`, `say en:m7`, `wait ${SHORT_GAP_MS}`, `say zh:w7`]);
		expect(heard).toEqual([intro]);
		expect(r.status).toBe('done');
	});

	it('counts once when introduced and heard again', async () => {
		const intro: ListenItem = { entryId: 7, due: false, fresh: { word: fresh, step: 'intro' } };
		const recall: ListenItem = { entryId: 7, due: false, fresh: { word: fresh, step: 'recall' } };
		const f = fakeDeps({ 7: word(7) });
		f.deps.prepare = async (i) => ({ ...word(7), item: i });
		const r = new ListenRunner([intro, recall], f.deps, () => ({ pause: 3, repeatWord: false, sentences: false }));
		r.play();
		await settle();
		// The second hearing has the answer pause, like a reviewed word.
		expect(f.log).toContain('wait 3000');
		expect(r.heard).toBe(1);
	});
});
