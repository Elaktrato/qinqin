import { describe, expect, it } from 'vitest';
import {
	captureAppearance,
	captureStudy,
	fieldsSet,
	withDeck,
	withFeature,
	withWorkspace,
	withoutWorkspace
} from './editor';
import { parseProfile, type Profile } from './profile';

// The default profile editor's pure steps (#314): every step keeps the profile valid (parseProfile accepts it).

const valid = (p: Profile) => expect(parseProfile(p)).toEqual({ ok: true, profile: p });

describe('the editor steps', () => {
	it('set and clear a feature switch; an empty map goes', () => {
		const on = withFeature({ version: 1 }, 'journal', false);
		expect(on).toEqual({ version: 1, features: { journal: false } });
		valid(on);
		expect(withFeature(on, 'journal', null)).toEqual({ version: 1 });
	});

	it('adds a workspace once, removes it, toggles its decks', () => {
		let p = withWorkspace({ version: 1 }, 'zh', '  Class ');
		expect(p.workspaces).toEqual([{ language: 'zh', name: 'Class' }]);
		expect(withWorkspace(p, 'zh', 'Class')).toBe(p);
		p = withDeck(p, 0, { type: 'starter' }, true);
		p = withDeck(p, 0, { type: 'level', packId: 'hsk-words', level: 'HSK 1' }, true);
		p = withDeck(p, 0, { type: 'starter' }, true);
		expect(p.workspaces?.[0].decks).toEqual([
			{ type: 'starter' },
			{ type: 'level', packId: 'hsk-words', level: 'HSK 1' }
		]);
		valid(p);
		p = withDeck(p, 0, { type: 'starter' }, false);
		p = withDeck(p, 0, { type: 'level', packId: 'hsk-words', level: 'HSK 1' }, false);
		expect(p.workspaces?.[0]).toEqual({ language: 'zh', name: 'Class' });
		expect(withoutWorkspace(p, 0)).toEqual({ version: 1 });
	});

	it('lists the fields a profile sets, in the contract order', () => {
		const p: Profile = {
			version: 1,
			interfaceLanguage: 'de',
			workspaces: [
				{
					language: 'zh',
					name: '',
					goal: { metric: 'flashcards:new', target: 5 },
					decks: [{ type: 'starter' }]
				}
			]
		};
		expect(fieldsSet(p)).toEqual(['interfaceLanguage', 'workspaces', 'goal', 'decks']);
		expect(fieldsSet({ version: 1 })).toEqual([]);
	});
});

describe('capturing my own settings', () => {
	it('keeps the appearance but never a personal theme', () => {
		expect(captureAppearance(null)).toBeNull();
		expect(captureAppearance({ mode: 'dark' })).toBeNull();
		const row = {
			version: 1,
			mode: 'dark',
			light: { theme: 'own-sunrise', accent: null },
			dark: { theme: 'qinqin-night', accent: 'cyan' },
			uiSize: 115
		};
		expect(captureAppearance(row)).toEqual({
			appearance: { version: 1, mode: 'dark', dark: { theme: 'qinqin-night', accent: 'cyan' }, uiSize: 115 },
			droppedOwn: true
		});
	});

	it('takes the study keys of a workspace, its setup for every deck, and the goal in effect', () => {
		const got = captureStudy(
			{ romanisation: { pinyin: 'never' }, reader: { size: 2 }, interfaceLanguage: 'de', hints: { a: 1 } },
			{ version: 1, decks: ['d-mine'], newLimit: 12 },
			{
				version: 1,
				history: [
					{ from: '2026-11-01', metric: 'flashcards:new', target: 10 },
					{ from: '2026-11-20', metric: 'activity:read', target: 20 }
				]
			}
		);
		expect(got).toEqual({
			settings: { hints: { a: 1 }, romanisation: { pinyin: 'never' } },
			studySetup: { version: 1, decks: 'all', newLimit: 12 },
			goal: { metric: 'activity:read', target: 20 }
		});
	});

	it('takes no goal when none is in effect, and nothing that is not there', () => {
		expect(
			captureStudy({}, null, { version: 1, history: [{ from: '2026-11-01', metric: null, target: null }] })
		).toEqual({});
		expect(captureStudy({}, { decks: 'all' }, 'x')).toEqual({});
	});
});
