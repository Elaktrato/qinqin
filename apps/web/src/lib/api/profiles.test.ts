import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/profiles/api.json';
import aud from '../../../../../docs/contracts/profiles/audience.json';
import {
	AUDIENCES,
	decodeMine,
	decodePerson,
	DEFAULT_PRIVACY,
	PROFILE_LIMITS,
	PROFILE_PARTS,
	type Privacy,
	type ProfileView
} from './profiles.ts';

// docs/contracts/profiles/api.json (compared with the server by profiles/contract_test.go): every answer has exactly
// the members the client's types read, and decodes unchanged.
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();
const VIEW: (keyof ProfileView)[] = [
	'userId',
	'username',
	'name',
	'about',
	'languages',
	'tint',
	'avatarUrl',
	'joined',
	'relation',
	'friendsSince',
	'request',
	'shared',
	'sharedItems',
	'groups'
];
const PRIVACY: (keyof Privacy)[] = ['about', 'streak', 'goal', 'week', 'course', 'shared', 'groupRequests'];

describe('profiles api.json', () => {
	it('decodes your own profile unchanged', () => {
		expect(decodeMine(fx.mine.answer)).toEqual(fx.mine.answer);
		expect(keys(fx.mine.answer.profile)).toEqual(sorted(VIEW));
		expect(keys(fx.mine.answer.privacy)).toEqual(sorted(PRIVACY));
	});
	it('decodes another person unchanged', () => {
		for (const a of [fx.person.answer, fx.requester.answer]) {
			expect(decodePerson(a)).toEqual(a.profile);
			expect(keys(a.profile)).toEqual(sorted(VIEW));
		}
	});
	it('the limits, audiences, parts and defaults', () => {
		expect(PROFILE_LIMITS).toEqual(fx.limits);
		expect([...AUDIENCES]).toEqual(aud.audiences);
		expect([...PROFILE_PARTS]).toEqual(aud.parts);
		expect(DEFAULT_PRIVACY).toEqual(aud.defaults);
		expect(keys(fx.privacy.put)).toEqual(sorted(PRIVACY));
		expect(keys(fx.save.put)).toEqual(sorted(['name', 'about', 'tint', 'languages']));
	});
	it('a broken answer decodes to the private defaults', () => {
		const mine = decodeMine(null);
		expect(mine.privacy).toEqual(DEFAULT_PRIVACY);
		expect(mine.profile.relation).toBe('self');
		expect(mine.profile.shared).toEqual({ streak: null, goal: null, week: null, course: null });
		const p = decodePerson({ profile: { userId: 2, username: 'x', relation: 'bogus', shared: { streak: 'no' } } });
		expect(p.relation).toBe('none');
		expect(p.languages).toEqual([]);
		expect(p.groups).toEqual([]);
		expect(decodeMine({ privacy: { about: 'all', streak: 'friends' } }).privacy).toEqual({
			...DEFAULT_PRIVACY,
			streak: 'friends'
		});
	});
	it('the Shared part: null while hidden, broken items left out (#364 part 2)', () => {
		expect(decodeMine(null).profile.sharedItems).toBeNull();
		const p = decodePerson({
			profile: {
				sharedItems: {
					decks: [
						{ id: 1, name: 'A', language: 'zh', words: 3, ratingAverage: 4, ratingCount: 1 },
						{ id: 'x' }
					],
					notes: [{ id: 2, entryId: 9, headword: '好', votes: 1 }, null],
					noteCount: 'many'
				}
			}
		});
		expect(p.sharedItems).toEqual({
			decks: [{ id: 1, name: 'A', language: 'zh', words: 3, ratingAverage: 4, ratingCount: 1 }],
			notes: [{ id: 2, entryId: 9, headword: '好', votes: 1 }],
			noteCount: 1
		});
		expect(keys(fx.privacy.putWithoutShared)).toEqual(sorted(PRIVACY.filter((k) => k !== 'shared')));
	});
});
