import { describe, expect, it, vi } from 'vitest';
import type { SpeakEnd, VoiceCheck, VoiceSource } from '#lib/audio/voice.ts';
import { planRange, type PlannedUtterance } from './readAloud';
import { ReadAloudPlayer, type AloudDeps } from './readAloudPlayer.svelte';

// A voice whose utterances the test ends by hand, a clock the test moves, timers the test fires.
function setup(opts: { check?: VoiceCheck; chapterEnd?: boolean; settingsScreen?: boolean } = {}) {
	const said: { text: string; rate: number; end: (how: SpeakEnd) => void }[] = [];
	const voice: VoiceSource = {
		id: 'fake',
		canOpenSettings: opts.settingsScreen ?? false,
		openSettings: async () => undefined,
		check: vi.fn(async () => opts.check ?? 'ok'),
		speak: (text, _lang, rate) => new Promise<SpeakEnd>((resolve) => said.push({ text, rate, end: resolve })),
		stop: vi.fn()
	};
	let clock = 0;
	const timers: { fn: () => void; ms: number; live: boolean }[] = [];
	const shown: (string | null)[] = [];
	let holds = 0;
	const onChapterEnd = vi.fn(() => opts.chapterEnd ?? false);
	const deps: AloudDeps = {
		voice: () => voice,
		now: () => clock,
		setTimer: (fn, ms) => {
			const t = { fn, ms, live: true };
			timers.push(t);
			return t;
		},
		clearTimer: (h) => void ((h as { live: boolean }).live = false),
		keepAwake: () => {
			holds++;
			return () => void holds--;
		},
		onSentence: (u) => shown.push(u?.text ?? null),
		onChapterEnd
	};
	const player = new ReadAloudPlayer(deps);
	const flush = () => new Promise((r) => setTimeout(r, 0));
	return {
		player,
		voice,
		said,
		shown,
		timers,
		onChapterEnd,
		flush,
		holds: () => holds,
		advance: (ms: number) => void (clock += ms),
		/** Ends the latest utterance and lets the player react. */
		async end(how: SpeakEnd = 'ended') {
			said.at(-1)!.end(how);
			await flush();
		},
		async fire() {
			const t = timers.filter((x) => x.live).at(-1)!;
			t.live = false;
			t.fn();
			await flush();
		}
	};
}

const plan: PlannedUtterance[] = planRange(['一。二。', '三。'], { p: 0, offset: 0 }, null);
const texts = (s: { said: { text: string }[] }) => s.said.map((x) => x.text);

describe('ReadAloudPlayer', () => {
	it('reads the plan sentence by sentence, shows each, keeps the screen on, and ends at the book end', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		expect(s.player.state).toBe('speaking');
		expect(s.holds()).toBe(1);
		await s.end();
		await s.end();
		await s.end();
		expect(texts(s)).toEqual(['一。', '二。', '三。']);
		expect(s.shown).toEqual([null, '一。', '二。', '三。', null]);
		expect(s.onChapterEnd).toHaveBeenCalledTimes(1);
		expect(s.player.state).toBe('idle');
		expect(s.player.ended).toBe('book');
		expect(s.holds()).toBe(0);
	});

	it('a selection ends as a selection, without turning the chapter', async () => {
		const s = setup({ chapterEnd: true });
		await s.player.start(plan.slice(0, 1), { lang: 'ja', openEnded: false });
		await s.end();
		expect(s.onChapterEnd).not.toHaveBeenCalled();
		expect(s.player.ended).toBe('selection');
	});

	it('goes on into the next chapter when the reader turns it', async () => {
		const s = setup({ chapterEnd: true });
		await s.player.start(plan.slice(2), { lang: 'ja', openEnded: true });
		await s.end();
		expect(s.player.state).toBe('turning');
		expect(s.holds()).toBe(1);
		s.player.continueWith(planRange(['四。'], { p: 0, offset: 0 }, null));
		expect(s.player.state).toBe('speaking');
		expect(texts(s)).toEqual(['三。', '四。']);
	});

	it('a pause while the next chapter loads waits there, paused at its first sentence', async () => {
		const s = setup({ chapterEnd: true });
		await s.player.start(plan.slice(2), { lang: 'ja', openEnded: true });
		await s.end();
		s.player.hidden();
		s.player.continueWith(planRange(['四。'], { p: 0, offset: 0 }, null));
		expect(s.player.state).toBe('paused');
		expect(s.player.current?.text).toBe('四。');
		expect(texts(s)).toEqual(['三。']);
	});

	it('pause stops the voice; resume says the sentence again from its start', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.pause();
		expect(s.voice.stop).toHaveBeenCalled();
		expect(s.player.state).toBe('paused');
		expect(s.holds()).toBe(0);
		await s.end('interrupted'); // the stopped utterance reports late: ignored
		expect(s.player.state).toBe('paused');
		s.player.resume();
		expect(texts(s)).toEqual(['一。', '一。']);
		expect(s.player.state).toBe('speaking');
	});

	it('toggle pauses and resumes', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.toggle();
		expect(s.player.state).toBe('paused');
		s.player.toggle();
		expect(s.player.state).toBe('speaking');
	});

	it('another sound interrupting the voice pauses at that sentence', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		await s.end('interrupted');
		expect(s.player.state).toBe('paused');
		expect(s.player.current?.text).toBe('一。');
	});

	it('a failing voice is a problem; trying again checks and starts over', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		await s.end('failed');
		expect(s.player.state).toBe('problem');
		expect(s.player.problem).toBe('failed');
		expect(s.holds()).toBe(0);
		s.player.toggle();
		await s.flush();
		expect(s.player.state).toBe('speaking');
		expect(s.voice.check).toHaveBeenCalledTimes(2);
	});

	it('no voice, no speech and nothing to read are problems; the settings screen is offered where it exists', async () => {
		const missing = setup({ check: 'missing', settingsScreen: true });
		await missing.player.start(plan, { lang: 'zh', openEnded: true });
		expect([missing.player.state, missing.player.problem, missing.player.canOpenSettings]).toEqual([
			'problem',
			'missing',
			true
		]);
		expect(missing.said).toEqual([]);
		const none = setup({ check: 'unsupported' });
		await none.player.start(plan, { lang: 'zh', openEnded: true });
		expect(none.player.problem).toBe('unsupported');
		const empty = setup();
		await empty.player.start([], { lang: 'zh', openEnded: true });
		expect(empty.player.problem).toBe('nothing');
	});

	it('shadowing: the learner gets 1.5 times the sentence, then the next one is read', async () => {
		const s = setup();
		s.player.setShadowing(true);
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.advance(2000);
		await s.end();
		expect(s.player.state).toBe('turn');
		expect(s.player.turnMs).toBe(3000);
		expect(s.timers.at(-1)!.ms).toBe(3000);
		expect(s.player.current?.text).toBe('一。'); // the sentence to repeat stays highlighted
		expect(s.holds()).toBe(1);
		await s.fire();
		expect(texts(s)).toEqual(['一。', '二。']);
		expect(s.player.state).toBe('speaking');
	});

	it('a pause in the learner’s turn resumes with the next sentence', async () => {
		const s = setup();
		s.player.setShadowing(true);
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		await s.end();
		s.player.pause();
		expect(s.player.state).toBe('paused');
		expect(s.timers.at(-1)!.live).toBe(false);
		expect(s.player.current?.text).toBe('二。');
		s.player.resume();
		expect(texts(s)).toEqual(['一。', '二。']);
	});

	it('switching shadowing off in the learner’s turn goes on at once', async () => {
		const s = setup();
		s.player.setShadowing(true);
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		await s.end();
		s.player.setShadowing(false);
		expect(texts(s)).toEqual(['一。', '二。']);
		await s.end();
		expect(s.player.state).toBe('speaking'); // no turn any more
	});

	it('next and previous move by sentence across paragraphs; while paused they only move', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.next();
		s.player.next();
		expect(texts(s)).toEqual(['一。', '二。', '三。']);
		s.player.previous();
		expect(texts(s).at(-1)).toBe('二。');
		s.player.pause();
		s.player.previous();
		s.player.previous();
		expect(s.player.state).toBe('paused');
		expect(s.player.current?.text).toBe('一。');
		expect(texts(s)).toHaveLength(4);
	});

	it('next on the last sentence ends the plan', async () => {
		const s = setup();
		await s.player.start(plan.slice(2), { lang: 'ja', openEnded: false });
		s.player.next();
		expect(s.player.state).toBe('idle');
		expect(s.player.ended).toBe('selection');
	});

	it('a new speed restarts the sentence being spoken at that speed', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.setRate(1.25);
		expect(s.said.map((x) => [x.text, x.rate])).toEqual([
			['一。', 0.9],
			['一。', 1.25]
		]);
	});

	it('stop ends with "stopped", releases the screen and clears the highlight; close leaves no message', async () => {
		const s = setup();
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.stop();
		expect([s.player.state, s.player.ended, s.holds(), s.shown.at(-1)]).toEqual(['idle', 'stopped', 0, null]);
		await s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.close();
		expect([s.player.state, s.player.ended]).toEqual(['idle', null]);
	});

	it('a stop while the voice is being checked wins', async () => {
		const s = setup();
		const started = s.player.start(plan, { lang: 'ja', openEnded: true });
		s.player.stop();
		await started;
		expect(s.player.state).toBe('idle');
		expect(s.said).toEqual([]);
	});
});
