import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/friends/api.json';
import {
	decodeFriends,
	GOAL_MINUTES,
	NUDGE_KINDS,
	type Candidate,
	type Friend,
	type Incoming,
	type Nudge,
	type Outgoing,
	type Sharing
} from './friends';

// docs/contracts/friends/api.json (compared with a live server by contract_friends_test.go): every answer has exactly
// the members the client's types read.
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();
const FRIEND: (keyof Friend)[] = ['userId', 'username', 'muted', 'since', 'shared', 'goal'];

describe('friends api.json', () => {
	it('decodes the list answer unchanged', () => {
		const view = decodeFriends(fx.friends.answer);
		expect(view).toEqual(fx.friends.answer);
		for (const f of fx.friends.answer.friends) expect(keys(f)).toEqual(sorted(FRIEND));
		expect(keys(fx.friends.answer.sharing)).toEqual(
			sorted(['streak', 'goal', 'week', 'course'] satisfies (keyof Sharing)[])
		);
		for (const r of fx.friends.answer.incoming)
			expect(keys(r)).toEqual(sorted(['id', 'userId', 'username', 'createdAt'] satisfies (keyof Incoming)[]));
		for (const r of fx.friends.answer.outgoing)
			expect(keys(r)).toEqual(sorted(['id', 'label', 'createdAt'] satisfies (keyof Outgoing)[]));
	});
	it('the other answers and the limits', () => {
		for (const c of fx.candidates.answer.candidates)
			expect(keys(c)).toEqual(sorted(['userId', 'username'] satisfies (keyof Candidate)[]));
		for (const n of fx.nudges.answer.nudges)
			expect(keys(n)).toEqual(
				sorted(['id', 'userId', 'username', 'kind', 'createdAt'] satisfies (keyof Nudge)[])
			);
		expect(fx.request.answer).toEqual({});
		expect([...NUDGE_KINDS]).toEqual(fx.limits.nudgeKinds);
		expect([GOAL_MINUTES.min, GOAL_MINUTES.max]).toEqual(fx.limits.goalMinutes);
	});
	it('a broken answer decodes to nothing shared', () => {
		expect(decodeFriends(null)).toEqual({
			sharing: { streak: false, goal: false, week: false, course: false },
			friends: [],
			incoming: [],
			outgoing: []
		});
	});
});
