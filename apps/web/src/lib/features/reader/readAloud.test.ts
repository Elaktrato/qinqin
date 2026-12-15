// docs/contracts/reader/read-aloud.json (#232): the utterances of a paragraph, the range read, the shadowing turn
// and the workspace-settings key readAloud.
import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/reader/read-aloud.json';
import settingsFixture from '../../../../../../docs/contracts/settings/workspace-settings.json';
import {
	DEFAULT_RATE,
	MAX_UTTERANCE,
	RATES,
	READ_ALOUD_KEY,
	SHADOW_FACTOR,
	SHADOW_MAX_MS,
	SHADOW_MIN_MS,
	planRange,
	readAloudPatch,
	readAloudSettings,
	shadowPauseMs,
	splitUtterances,
	type Place
} from './readAloud';

const textOf = (c: { text?: string; parts?: (string | number)[][] }): string =>
	c.text ?? (c.parts ?? []).map(([s, n]) => String(s).repeat(Number(n))).join('');

const slice = (text: string, start: number, end: number): string => Array.from(text).slice(start, end).join('');

describe('read aloud (contract)', () => {
	it('uses the fixture constants', () => {
		expect(fixture.rule).toBe('reader/read-aloud');
		expect(MAX_UTTERANCE).toBe(fixture.maxUtterance);
		expect([SHADOW_FACTOR, SHADOW_MIN_MS, SHADOW_MAX_MS]).toEqual([
			fixture.shadow.factor,
			fixture.shadow.minMs,
			fixture.shadow.maxMs
		]);
		expect(READ_ALOUD_KEY).toBe(fixture.settings.key);
		expect(RATES).toEqual(fixture.settings.rates);
		expect(DEFAULT_RATE).toBe(fixture.settings.defaultRate);
	});

	it('is a workspace-settings key', () => {
		expect(settingsFixture.keys.some((k) => k.key === READ_ALOUD_KEY)).toBe(true);
	});

	for (const c of fixture.split) {
		it(`split: ${c.name}`, () => {
			const text = textOf(c);
			const want = c.expect.map(([start, end, t]) => ({
				start: start as number,
				end: end as number,
				text: (t as string | null) ?? slice(text, start as number, end as number)
			}));
			expect(splitUtterances(text)).toEqual(want);
		});
	}

	for (const c of fixture.range) {
		it(`range: ${c.name}`, () => {
			const got = planRange(c.paragraphs, c.from as Place, c.to as Place | null);
			expect(got.map((u) => [u.p, u.start, u.end])).toEqual(c.expect);
			for (const u of got) expect(u.text).toBe(slice(c.paragraphs[u.p], u.start, u.end));
		});
	}

	for (const c of fixture.shadow.cases) {
		it(`shadow: ${c.spokenMs} ms`, () => expect(shadowPauseMs(c.spokenMs)).toBe(c.expect));
	}

	for (const c of fixture.settings.parse) {
		it(`settings: ${c.name}`, () =>
			expect(readAloudSettings(c.settings as Record<string, unknown> | null)).toEqual(c.expect));
	}

	for (const c of fixture.settings.patch) {
		it(`patch: ${JSON.stringify(c.change)}`, () => expect(readAloudPatch(c.change)).toEqual(c.expect));
	}
});
