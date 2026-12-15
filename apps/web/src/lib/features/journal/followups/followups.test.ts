import { describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { runAsk } from './api';
import { hidesRomanisation, lastAnswer, threadIsOlder, threadFor, WHOLE_REVIEW } from './followups';
import { FollowupsState, type FollowupsIo } from './followupsState.svelte';
import type { Followups } from './types';
import { textHash } from '../textHash';

const apiErr = (status: number, code: string) => new ApiError(status, JSON.stringify({ error: code, message: 'x' }));
const noSleep = { sleep: async () => {}, intervalMs: 1, timeoutMs: 3 };

function doc(threads: Followups['threads'] = [], notMistakes: string[] = []): Followups {
	return { source: 'entry', sourceId: 'e1', reviewAt: 'r', threads, notMistakes, updatedAt: 'u' };
}

function answered(annotationId: string, turnId: string, text = 'x', originalOk = false): Followups['threads'][number] {
	return {
		annotationId,
		messages: [
			{ seq: 1, role: 'learner', text: 'q', textHash: textHash(text), turnId, createdAt: 'a' },
			{
				seq: 2,
				role: 'tutor',
				text: 'answer',
				textHash: textHash(text),
				originalOk,
				model: 'm',
				provider: 'anthropic',
				turnId,
				createdAt: 'a'
			}
		]
	};
}

function io(over: Partial<FollowupsIo> = {}): FollowupsIo {
	let n = 0;
	return {
		load: async () => doc(),
		ask: async (body) => doc([answered(body.annotationId, body.turnId)]),
		mark: async (id, on) => doc([], on ? [id] : []),
		newTurnId: () => `t${++n}`,
		hideRomanisation: () => false,
		pollOptions: noSleep,
		...over
	};
}

describe('follow-ups', () => {
	it('threadFor gives an empty thread when nothing was asked, the whole review is ""', () => {
		expect(threadFor(doc(), 'a1')).toEqual({ annotationId: 'a1', messages: [] });
		expect(threadFor(doc([answered(WHOLE_REVIEW, 't')]), '').messages).toHaveLength(2);
		expect(lastAnswer(threadFor(doc([answered('a1', 't')]), 'a1'))?.text).toBe('answer');
	});

	it('a thread is older once the text changed', () => {
		const th = answered('a1', 't', 'old text');
		expect(threadIsOlder(th, 'old text')).toBe(false);
		expect(threadIsOlder(th, 'new text')).toBe(true);
	});

	it('hides romanisation when the learner hides one of the language', () => {
		expect(hidesRomanisation(['pinyin', 'bopomofo'], (t) => t !== 'pinyin')).toBe(true);
		expect(hidesRomanisation(['romaji'], () => true)).toBe(false);
		expect(hidesRomanisation([], () => false)).toBe(false);
	});

	it('runAsk resends after in_flight, and polls for THIS question after a lost answer', async () => {
		const send = vi
			.fn<() => Promise<Followups>>()
			.mockRejectedValueOnce(apiErr(409, 'in_flight'))
			.mockResolvedValueOnce(doc([answered('a1', 'q1')]));
		const r = await runAsk({ send, reload: async () => null }, 'q1', noSleep);
		expect(send).toHaveBeenCalledTimes(2);
		expect(r.doc?.threads).toHaveLength(1);

		const lost = vi.fn<() => Promise<Followups>>().mockRejectedValue(new TypeError('Failed to fetch'));
		const reload = vi
			.fn<() => Promise<Followups | null>>()
			.mockResolvedValueOnce(doc([answered('a1', 'other')]))
			.mockResolvedValue(doc([answered('a1', 'q1')]));
		const onWaiting = vi.fn();
		const late = await runAsk({ send: lost, reload }, 'q1', { ...noSleep, timeoutMs: 10, onWaiting });
		expect(onWaiting).toHaveBeenCalledOnce();
		expect(late.doc?.threads[0].messages[0].turnId).toBe('q1');
	});

	it('the state sends the draft with one turn id per question and keeps it for a retry', async () => {
		const bodies: unknown[] = [];
		let fail = true;
		const s = new FollowupsState(
			io({
				hideRomanisation: () => true,
				ask: async (body) => {
					bodies.push(body);
					if (fail) throw apiErr(503, 'busy');
					return doc([answered(body.annotationId, body.turnId)]);
				}
			}),
			'entry',
			'e1'
		);
		s.drafts.a1 = '  Why?\u0007 ';
		expect(await s.ask('a1')).toBe(false);
		expect(s.errors.a1?.text).toBeTruthy();
		expect(s.drafts.a1).toBe('  Why?\u0007 ');
		fail = false;
		expect(await s.ask('a1')).toBe(true);
		expect(bodies).toEqual([
			{ annotationId: 'a1', text: 'Why?', turnId: 't1', hideRomanisation: true },
			{ annotationId: 'a1', text: 'Why?', turnId: 't1', hideRomanisation: true }
		]);
		expect(s.drafts.a1).toBe('');
		expect(s.threadQuestions('a1')).toBe(1);
		expect(s.live).toContain('answer');
		s.drafts.a1 = 'Again?';
		await s.ask('a1');
		expect((bodies[2] as { turnId: string }).turnId).toBe('t2');
	});

	it("a refusal in the thread's words names the cap", async () => {
		const s = new FollowupsState(
			io({ ask: async () => Promise.reject(apiErr(409, 'thread_full')) }),
			'entry',
			'e1'
		);
		s.drafts.a1 = 'More?';
		await s.ask('a1');
		expect(s.errors.a1?.text).toMatch(/5 questions/);
	});

	it('marks and unmarks; a failed mark says so', async () => {
		const s = new FollowupsState(io(), 'entry', 'e1');
		expect(await s.mark('a1', true)).toBe(true);
		expect(s.isNotMistake('a1')).toBe(true);
		await s.mark('a1', false);
		expect(s.isNotMistake('a1')).toBe(false);
		const broken = new FollowupsState(io({ mark: async () => Promise.reject(new Error('x')) }), 'entry', 'e1');
		expect(await broken.mark('a1', true)).toBe(false);
		expect(broken.errors.a1?.text).toBeTruthy();
	});

	it('loads, and a failed load is an error state', async () => {
		const s = new FollowupsState(
			io({ load: async () => doc([answered('a1', 't', 'x', true)], ['a1']) }),
			'entry',
			'e1'
		);
		await s.load();
		expect(s.status).toBe('ready');
		expect(s.originalOk('a1')).toBe(true);
		const broken = new FollowupsState(io({ load: async () => Promise.reject(new Error('x')) }), 'entry', 'e1');
		await broken.load();
		expect(broken.status).toBe('error');
	});
});
