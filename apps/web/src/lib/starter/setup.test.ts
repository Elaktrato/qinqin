// Setup (#368, Setup and Setup2–4 boards): what each step writes. The writes are the starter flow's own: a workspace
// per language (WorkspaceCreateForm), the account's interface language (Settings → Account), the levels declared
// known (Settings → Study → What you already know), the daily goal (Settings → Study → Daily goal), the reminder
// (Settings → Notifications), the study modes (Settings → Features, the General deck's card types, the Practice
// drills) and the look (Settings → Appearance).
import { describe, expect, it } from 'vitest';
import {
	PACES,
	defaultGlossChoice,
	defaultMeaning,
	meaningStep,
	endTarget,
	glossChoices,
	asksMeaning,
	meaningWrite,
	meaningOrder,
	parseSetupUrl,
	pickedFirst,
	setupHref,
	stepWrites,
	unpickedDefaults,
	type SetupState
} from './setup';

const base: SetupState = { step: 1, workspaces: [], check: [] };

describe('the setup address', () => {
	it('keeps the step, the workspaces it made and the ones to check across a reload (the app language)', () => {
		const url = setupHref({ step: 3, workspaces: [12, 13], check: [13] });
		expect(url).toBe('/setup?step=3&ws=12,13&check=13');
		expect(parseSetupUrl(new URL(`https://q.example${url}`).searchParams)).toEqual({
			step: 3,
			workspaces: [12, 13],
			check: [13]
		});
	});

	it('a bad or missing step is step 1, one past the last is the last; steps past 1 need the workspaces Setup made', () => {
		const p = (s: string) => parseSetupUrl(new URLSearchParams(s));
		expect(p('')).toEqual(base);
		expect(p('step=3&ws=1')).toEqual({ ...base, step: 3, workspaces: [1] });
		// The fourth and fifth steps of the old five open the last one.
		expect(p('step=5&ws=1')).toEqual({ ...base, step: 3, workspaces: [1] });
		expect(p('step=0&ws=1')).toEqual({ ...base, step: 1, workspaces: [1] });
		expect(p('step=2')).toEqual(base);
		expect(p('step=2&ws=a,0,-3,4')).toEqual({ step: 2, workspaces: [4], check: [] });
		// A workspace to check must be one Setup made.
		expect(p('step=3&ws=4&check=4,5')).toEqual({ step: 3, workspaces: [4], check: [4] });
	});
});

describe('what each step writes', () => {
	it('step 1: a workspace per chosen language not yet a workspace, then the app language when it changes', () => {
		expect(
			stepWrites({
				step: 1,
				languages: ['zh', 'ja', 'ko'],
				existing: ['ja'],
				appLanguage: 'de',
				currentAppLanguage: ''
			})
		).toEqual([
			{ kind: 'workspace', language: 'zh' },
			{ kind: 'workspace', language: 'ko' },
			{ kind: 'appLanguage', language: 'de' }
		]);
		expect(
			stepWrites({ step: 1, languages: ['zh'], existing: [], appLanguage: '', currentAppLanguage: '' })
		).toEqual([{ kind: 'workspace', language: 'zh' }]);
		expect(
			stepWrites({ step: 1, languages: ['zh'], existing: [], appLanguage: 'en', currentAppLanguage: 'en' })
		).toEqual([{ kind: 'workspace', language: 'zh' }]);
	});

	it('step 2: "I know some" declares the levels up to the chosen one; an answer acted on is noted so Home does not ask again', () => {
		expect(
			stepWrites({
				step: 2,
				starts: [
					{ workspace: 12, choice: 'some', upTo: 2 },
					{ workspace: 13, choice: 'new', upTo: 0 },
					{ workspace: 14, choice: 'check', upTo: 0 },
					{ workspace: 15, choice: 'some', upTo: 0 },
					{ workspace: 16, choice: 'check', upTo: 0 }
				]
			})
		).toEqual([
			{ kind: 'known', workspace: 12, upTo: 2 },
			{ kind: 'startAsked', workspace: 12 },
			{ kind: 'startAsked', workspace: 13 },
			// The first check's placement test opens at the end of Setup; the second stays offered on Home.
			{ kind: 'startAsked', workspace: 14 }
		]);
	});

	it('step 3: the daily goal in minutes for every workspace Setup made, and the reminder when it is on', () => {
		expect(stepWrites({ step: 3, workspaces: [12, 13], minutes: 20, remind: true })).toEqual([
			{ kind: 'goal', workspace: 12, minutes: 20 },
			{ kind: 'goal', workspace: 13, minutes: 20 },
			{ kind: 'reminder' }
		]);
		expect(stepWrites({ step: 3, workspaces: [12], minutes: 10, remind: false })).toEqual([
			{ kind: 'goal', workspace: 12, minutes: 10 }
		]);
	});

	it('step 4: a switch for each area that changes (no row means on), then each workspace’s card types and drills', () => {
		expect(
			stepWrites({
				step: 4,
				areas: { reader: true, journal: false, scripts: false, practice: true },
				current: { reader: true, journal: true, practice: false },
				cardTypes: ['reverse'],
				workspaces: [
					{ workspace: 12, drills: { 'tone-pairs': false, translation: true } },
					{ workspace: 13, drills: {} }
				]
			})
		).toEqual([
			{ kind: 'feature', id: 'journal', enabled: false },
			{ kind: 'feature', id: 'scripts', enabled: false },
			{ kind: 'feature', id: 'practice', enabled: true },
			{ kind: 'cardTypes', workspace: 12, kinds: ['reverse'] },
			{ kind: 'drills', workspace: 12, shown: { 'tone-pairs': false, translation: true } },
			{ kind: 'cardTypes', workspace: 13, kinds: ['reverse'] }
		]);
	});

	it('step 5: the look, unless there is none to write', () => {
		const change = { mode: 'dark' as const, dark: { theme: 'nord', accent: null } };
		expect(stepWrites({ step: 5, change })).toEqual([{ kind: 'appearance', change }]);
		expect(stepWrites({ step: 5, change: null })).toEqual([]);
		expect(stepWrites({ step: 5, change: {} })).toEqual([]);
	});

	it('the three paces are 10, 20 and 40 minutes, Steady first chosen', () => {
		expect(PACES.map((p) => p.minutes)).toEqual([10, 20, 40]);
		expect(PACES.find((p) => p.default)?.minutes).toBe(20);
	});
});

describe('the end', () => {
	it('"Find my level" ends on the placement test of the first workspace to check, else Home', () => {
		expect(endTarget({ ...base, step: 5, workspaces: [12, 13], check: [] })).toEqual({
			href: '/',
			workspace: null
		});
		expect(endTarget({ ...base, step: 5, workspaces: [12, 13], check: [13] })).toEqual({
			href: '/settings?tab=known&from=setup#known',
			workspace: 13
		});
	});
});

describe('the meaning language (step 2)', () => {
	// JMdict (English, no glossLanguage), JMdict Spanish, JMdict German, CC-CEDICT and HanDeDict.
	const dicts = [
		{ id: 1, language: 'ja' },
		{ id: 2, language: 'ja', glossLanguage: 'es' },
		{ id: 3, language: 'ja', glossLanguage: 'de' },
		{ id: 4, language: 'zh', glossLanguage: 'en' },
		{ id: 5, language: 'zh', glossLanguage: 'de' },
		{ id: 6, language: 'ko', glossLanguage: 'en' }
	];

	it("offers the gloss languages of the study language's dictionaries; one alone asks nothing", () => {
		expect(glossChoices(dicts, 'ja')).toEqual(['en', 'es', 'de']);
		expect(glossChoices(dicts, 'zh')).toEqual(['en', 'de']);
		expect(glossChoices(dicts, 'ko')).toEqual(['en']);
		expect(glossChoices(dicts, 'fr')).toEqual([]);
	});

	it('defaults to the interface language when offered, else English', () => {
		expect(defaultGlossChoice(['en', 'es', 'de'], 'es')).toBe('es');
		expect(defaultGlossChoice(['en', 'es', 'de'], 'de-AT')).toBe('de');
		expect(defaultGlossChoice(['en', 'de'], 'ja')).toBe('en');
		expect(defaultGlossChoice(['de', 'es'], 'ja')).toBe('de');
	});

	it('writes the dictionaries of the chosen language first, the others after them', () => {
		expect(meaningOrder(dicts, 'ja', 'de')).toEqual([3, 1, 2]);
		expect(meaningOrder(dicts, 'ja', 'en')).toEqual([1, 2, 3]);
		expect(meaningOrder(dicts, 'zh', 'de')).toEqual([5, 4]);
		expect(
			stepWrites({
				step: 2,
				starts: [{ workspace: 12, choice: 'new', upTo: 0 }],
				meanings: [
					{ workspace: 12, order: [3, 1, 2] },
					{ workspace: 13, order: [] }
				]
			})
		).toEqual([
			{ kind: 'startAsked', workspace: 12 },
			{ kind: 'dictionaryOrder', workspace: 12, order: [3, 1, 2] }
		]);
	});

	it('asks only a workspace without a dictionary order of its own, whose dictionaries offer more than one language', () => {
		expect(asksMeaning(dicts, { language: 'ja', storedOrder: [] })).toBe(true);
		expect(asksMeaning(dicts, { language: 'ja', storedOrder: [2, 1] })).toBe(false);
		expect(asksMeaning(dicts, { language: 'ko', storedOrder: [] })).toBe(false);
	});

	it('default kept: no write, the order keeps following the interface language', () => {
		const ja = { language: 'ja', storedOrder: [] };
		// A Spanish interface offers Spanish first: keeping it writes nothing.
		expect(meaningWrite(dicts, ja, defaultGlossChoice(glossChoices(dicts, 'ja'), 'es'), 'es')).toBeNull();
		// A Japanese interface defaults to English, the order shown anyway: nothing either.
		expect(meaningWrite(dicts, ja, defaultGlossChoice(glossChoices(dicts, 'ja'), 'ja'), 'ja')).toBeNull();
		// A changed choice is written.
		expect(meaningWrite(dicts, ja, 'de', 'es')).toEqual([3, 1, 2]);
		expect(meaningWrite(dicts, ja, 'en', 'es')).toEqual([1, 2, 3]);
	});

	it('keeping the preselected English writes nothing when the server lists another language first', () => {
		// The Spanish JMdict installed before the English one: a Japanese interface shows English first anyway.
		const esFirst = [
			{ id: 2, language: 'ja', glossLanguage: 'es' },
			{ id: 1, language: 'ja' }
		];
		const ja = { language: 'ja', storedOrder: [] };
		const choice = defaultGlossChoice(glossChoices(esFirst, 'ja'), 'ja');
		expect(choice).toBe('en');
		expect(meaningWrite(esFirst, ja, choice, 'ja')).toBeNull();
		expect(meaningWrite(esFirst, ja, 'es', 'ja')).toEqual([2, 1]);
	});

	it('ranks English second when the server lists another language before it', () => {
		// Spanish, German and English JMdicts installed in that order.
		const three = [
			{ id: 1, language: 'ja', glossLanguage: 'es' },
			{ id: 2, language: 'ja', glossLanguage: 'de' },
			{ id: 3, language: 'ja', glossLanguage: 'en' }
		];
		const ja = { language: 'ja', storedOrder: [] };
		const choice = defaultGlossChoice(glossChoices(three, 'ja'), 'es');
		expect(choice).toBe('es');
		// The default order of a Spanish interface is Spanish, English, German: keeping it writes nothing.
		expect(meaningOrder(three, 'ja', choice)).toEqual([1, 3, 2]);
		expect(meaningWrite(three, ja, choice, 'es')).toBeNull();
		// German chosen: German, then English, then Spanish.
		expect(meaningWrite(three, ja, 'de', 'es')).toEqual([2, 3, 1]);
	});

	it('keeping the default writes nothing when neither the interface language nor English is offered', () => {
		// German and Spanish dictionaries installed alternately for Chinese, a Japanese interface.
		const alternating = [
			{ id: 1, language: 'zh', glossLanguage: 'de' },
			{ id: 2, language: 'zh', glossLanguage: 'es' },
			{ id: 3, language: 'zh', glossLanguage: 'de' }
		];
		const zh = { language: 'zh', storedOrder: [] };
		const choice = defaultGlossChoice(glossChoices(alternating, 'zh'), 'ja');
		expect(choice).toBe('de');
		// The German order is not the one shown (the server's), yet keeping the default writes nothing.
		expect(meaningOrder(alternating, 'zh', choice)).toEqual([1, 3, 2]);
		expect(meaningWrite(alternating, zh, choice, 'ja')).toBeNull();
		// Spanish chosen: written.
		expect(meaningWrite(alternating, zh, 'es', 'ja')).toEqual([2, 1, 3]);
	});

	it('going back: a choice is made again from the order the workspace had before Setup wrote it', () => {
		const ja = { language: 'ja', storedOrder: [3, 1, 2] }; // Setup wrote German first earlier in this run.
		// Spanish now: from the order before (none), not from Setup's own.
		expect(meaningStep(dicts, ja, [], 'es', 'en')).toEqual([2, 1, 3]);
		// The default again: back to the order it had (none of its own).
		expect(meaningStep(dicts, ja, [], 'en', 'en')).toEqual([]);
		// The same choice again writes nothing.
		expect(meaningStep(dicts, ja, [], 'de', 'en')).toBeNull();
		// A workspace Setup has not written: as meaningWrite.
		expect(meaningStep(dicts, { language: 'ja', storedOrder: [] }, undefined, 'en', 'en')).toBeNull();
		expect(meaningStep(dicts, { language: 'ja', storedOrder: [] }, undefined, 'de', 'en')).toEqual([3, 1, 2]);
		// A stored order of other ids before Setup: kept after the chosen ones, and restored.
		expect(meaningStep(dicts, { language: 'ja', storedOrder: [3, 1, 2, 9] }, [9], 'en', 'en')).toEqual([
			1, 2, 3, 9
		]);
	});

	it('an empty order is written only as a reset', () => {
		expect(
			stepWrites({
				step: 2,
				starts: [],
				meanings: [
					{ workspace: 13, order: [] },
					{ workspace: 14, order: [], reset: true }
				]
			})
		).toEqual([{ kind: 'dictionaryOrder', workspace: 14, order: [] }]);
	});

	it('merges into a stored order: the ids of other dictionaries stay after the chosen ones', () => {
		expect(meaningWrite(dicts, { language: 'ja', storedOrder: [9, 2] }, 'de', 'es')).toEqual([3, 1, 2, 9]);
		expect(meaningWrite(dicts, { language: 'ja', storedOrder: [3, 1, 2, 9] }, 'de', 'es')).toBeNull();
	});
});

describe('pickedFirst', () => {
	it('puts the languages picked first, the others after them as they were', () => {
		expect(pickedFirst([1, 2, 3, 4], [2])).toEqual([2, 1, 3, 4]);
		expect(pickedFirst([1, 2, 3, 4], [3, 1])).toEqual([3, 1, 2, 4]);
	});

	it('changes nothing when the order already starts with them', () => {
		expect(pickedFirst([2, 1, 3], [2])).toBeNull();
		expect(pickedFirst([1, 2], [])).toBeNull();
	});
});

describe('the languages not picked (step 1)', () => {
	const list = [
		{ id: 1, language: 'zh', name: '', settings: {} },
		{ id: 2, language: 'ja', name: '', settings: {} },
		{ id: 3, language: 'de', name: 'Travel', settings: {} },
		{ id: 4, language: 'ru', name: '', settings: { dictionaryOrder: [1] } },
		{ id: 5, language: 'pt', name: '' },
		{ id: 6, language: 'ZH', name: '', settings: {} }
	];

	it('offers the unnamed default workspaces of other languages, without settings of their own', () => {
		expect(unpickedDefaults(list, [1]).map((w) => w.id)).toEqual([2, 5]);
	});

	it('takes nothing away while nothing is picked', () => {
		expect(unpickedDefaults(list, [])).toEqual([]);
	});
});

describe("Setup's meaning choice with the administrator's default order", () => {
	// zh: 1 CC-CEDICT (English), 2 HanDeDict (German); the administrator put HanDeDict first.
	const dicts = [
		{ id: 1, language: 'zh' },
		{ id: 2, language: 'zh', glossLanguage: 'de', defaultRank: 1 }
	];
	const ws = { language: 'zh', storedOrder: [] };

	it("starts on the meaning language of the administrator's first dictionary", () => {
		expect(defaultMeaning(dicts, 'zh', 'en')).toBe('de');
		expect(
			defaultMeaning(
				dicts.map(({ id, language }) => ({ id, language })),
				'zh',
				'en'
			)
		).toBe('en');
	});

	it('keeping it writes nothing; another choice writes its order', () => {
		expect(meaningWrite(dicts, ws, 'de', 'en')).toBeNull();
		expect(meaningWrite(dicts, ws, 'en', 'en')).toEqual([1, 2]);
	});
});
