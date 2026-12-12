import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/profiles/api.json';
import aud from '../../../../../docs/contracts/profiles/audience.json';
import { decodeMine, decodePerson, type Audience, type Relation } from '#lib/api/profiles.ts';
import {
	audienceLabel,
	displayName,
	faceInitial,
	handleLine,
	languagesLine,
	personAction,
	profileLines,
	profileStats,
	visible
} from './view.ts';

describe('the audience rule (audience.json)', () => {
	for (const c of aud.cases) {
		it(c.name, () => {
			expect(visible(c.audience as Audience, c.relation as Relation)).toBe(c.visible);
		});
	}
	it('every audience has a label', () => {
		expect(aud.audiences.map((a) => audienceLabel(a as Audience))).toEqual([
			'Only me',
			'Friends',
			'Friends and groups',
			'Everyone'
		]);
	});
});

describe('profile view', () => {
	const mine = decodeMine(fx.mine.answer).profile;
	const mei = decodePerson(fx.person.answer);
	const lena = decodePerson(fx.requester.answer);

	it('the name falls back to the user name, and the face takes its first letter', () => {
		expect(displayName(mine)).toBe('Elak');
		expect(displayName(mei)).toBe('mei');
		expect(faceInitial(mei)).toBe('M');
		expect(faceInitial({ ...mei, name: '𠮷田' })).toBe('𠮷');
	});
	it('the handle line: joined for yourself, friends since for a friend, nothing else for others', () => {
		expect(handleLine(mine, 'en-GB')).toBe('@elak · joined June 2026');
		expect(handleLine(mei, 'en-GB')).toBe('@mei · friends since March 2026');
		expect(handleLine(lena, 'en-GB')).toBe('@lena · joined September 2026');
		expect(handleLine({ ...lena, joined: '' }, 'en-GB')).toBe('@lena');
	});
	it('languages as one line', () => {
		expect(languagesLine(mine, 'en')).toBe('Chinese and Japanese');
		expect(languagesLine(mei, 'en')).toBe('');
	});
	it('the big numbers: streak and this week, only what is shared', () => {
		expect(profileStats(mine.shared)).toEqual([
			{ value: '23', label: 'day streak' },
			{ value: '6 of 7', label: 'days this week' }
		]);
		expect(profileStats(mei.shared)).toEqual([{ value: '41', label: 'day streak' }]);
		expect(profileStats(lena.shared)).toEqual([]);
	});
	it('the lines: today’s goal and the course', () => {
		expect(profileLines(mine.shared)).toEqual([
			'Chinese: 15 of 15 minutes, reached',
			'Chinese from zero · First steps (level 1)'
		]);
		expect(profileLines(mei.shared)).toEqual([]);
	});
	it('what you can do on a person’s page', () => {
		expect(personAction(mine)).toBe('self');
		expect(personAction(mei)).toBe('friend');
		expect(personAction(lena)).toBe('accept');
		expect(personAction({ ...lena, request: { id: 3, incoming: false } })).toBe('sent');
		expect(personAction({ ...lena, relation: 'group', request: null })).toBe('add');
	});
});
