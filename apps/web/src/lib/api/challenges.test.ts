import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/challenges/api.json';
import kinds from '../../../../../docs/contracts/challenges/kinds.json';
import {
	decodeChallenge,
	decodeChallenges,
	KINDS,
	type Challenge,
	type ChallengeGroup,
	type Person,
	type TotalProgress
} from './challenges';

// docs/contracts/challenges/api.json (compared with a live server by contract_challenges_test.go): every answer has
// exactly the members the client's types read.
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();
const CHALLENGE: (keyof Challenge)[] = [
	'id',
	'groupId',
	'groupName',
	'name',
	'start',
	'end',
	'total',
	'ranking',
	'mine',
	'canDelete',
	'participants',
	'me',
	'notice'
];

describe('challenges api.json', () => {
	it('decodes the list answer unchanged', () => {
		expect(decodeChallenges(fx.list.answer)).toEqual(fx.list.answer);
		for (const c of fx.list.answer.challenges) expect(keys(c)).toEqual(sorted(CHALLENGE));
		for (const g of fx.list.answer.groups)
			expect(keys(g)).toEqual(
				sorted(['id', 'name', 'groupAdmin', 'membersCreate', 'canCreate'] satisfies (keyof ChallengeGroup)[])
			);
	});
	it('decodes the detail answer unchanged', () => {
		expect(decodeChallenge(fx.detail.answer)).toEqual(fx.detail.answer);
		expect(keys(fx.detail.answer.total)).toEqual(
			sorted(['kind', 'target', 'amount', 'met'] satisfies (keyof TotalProgress)[])
		);
		for (const p of fx.detail.answer.people)
			expect(keys(p)).toEqual(
				sorted([
					'userId',
					'username',
					'me',
					'kind',
					'language',
					'target',
					'course',
					'unit',
					'amount',
					'met',
					'rank'
				] satisfies (keyof Person)[])
			);
	});
	it('the kinds are kinds.json', () => {
		expect([...KINDS]).toEqual(kinds.kinds);
	});
	it('a broken answer decodes to nothing', () => {
		expect(decodeChallenges(null)).toEqual({ groups: [], challenges: [], kinds: [] });
		expect(decodeChallenge({})).toBeNull();
	});
});
