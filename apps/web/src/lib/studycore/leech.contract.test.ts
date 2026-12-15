// docs/contracts/study/leeches.json (#66): the learner's leech policy, the
// leech mark, when the rule acts, what acting writes and what a leech is.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/study/leeches.json';
import {
	DEFAULT_LEECH_POLICY,
	LEECH_ACTIONS,
	LEECH_MARK_MEMBER,
	LEECH_POLICY_KEY,
	LEECH_THRESHOLD_MAX,
	LEECH_THRESHOLD_MIN,
	isLeech,
	leechDue,
	markedLeech,
	parseLeechMark,
	parseLeechPolicy,
	writeLeechPolicy,
	type LeechPolicy
} from './leech';
import { cardOf, cardRow, type CardBody } from './rows';
import type { StudyCard } from './types';

describe('leeches contract: header', () => {
	it('names the row, the member and the limits', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('study/leeches');
		expect(fixture.key).toBe(LEECH_POLICY_KEY);
		expect(fixture.scope).toBe('user-global');
		expect(fixture.policy.default).toEqual(DEFAULT_LEECH_POLICY);
		expect(fixture.policy.threshold).toEqual({ min: LEECH_THRESHOLD_MIN, max: LEECH_THRESHOLD_MAX });
		expect(fixture.policy.actions).toEqual([...LEECH_ACTIONS]);
		expect(fixture.mark.member).toBe(`extra.${LEECH_MARK_MEMBER}`);
		// The fixture's own row reads as what it says.
		expect(parseLeechPolicy(fixture.row)).toEqual({ threshold: 6, action: 'suspend' });
	});
});

describe('leeches contract: the policy', () => {
	for (const c of fixture.policy.parse)
		it(`parse: ${c.name}`, () => expect(parseLeechPolicy(c.data)).toEqual(c.expect));
	for (const c of fixture.policy.write) {
		it(`write: ${c.name}`, () => {
			const written = writeLeechPolicy(c.base, c.policy as LeechPolicy);
			expect(written).toEqual(c.expect);
			expect(parseLeechPolicy(written)).toEqual(c.policy);
		});
	}
});

describe('leeches contract: the mark', () => {
	for (const c of fixture.mark.parse) it(`parse: ${c.name}`, () => expect(parseLeechMark(c.value)).toEqual(c.expect));
	for (const c of fixture.mark.write) {
		it(`write: ${c.name}`, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			expect(cardOf(body as CardBody)).toEqual(c.card);
		});
	}
});

describe('leeches contract: when the rule acts', () => {
	it('acts again every half threshold, rounded up', () => expect(fixture.acts.refire).toBe('ceil(threshold / 2)'));
	for (const c of fixture.acts.cases) {
		it(c.name, () =>
			expect(leechDue(c.policy as LeechPolicy, c.card as unknown as StudyCard, c.lapses)).toBe(c.expect)
		);
	}
});

describe('leeches contract: acting', () => {
	for (const c of fixture.apply) {
		it(c.name, () => {
			const card = c.card as unknown as StudyCard;
			const before = structuredClone(card);
			const after = markedLeech(c.policy as LeechPolicy, card, c.lapses, c.at);
			expect(after).toEqual(c.expect);
			expect(card).toEqual(before);
			// Once acted on, the same lapses never act again.
			expect(leechDue(c.policy as LeechPolicy, after, c.lapses)).toBe(false);
		});
	}
});

describe('leeches contract: a leech', () => {
	for (const c of fixture.isLeech) it(c.name, () => expect(isLeech(c.card as unknown as StudyCard)).toBe(c.expect));
});
