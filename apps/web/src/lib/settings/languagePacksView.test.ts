import { describe, expect, it } from 'vitest';
import type { LanguagePackRow } from '#lib/api/adminSetup.ts';
import {
	anyInstalled,
	installState,
	installWanted,
	meaningsInstalled,
	removeWarning,
	usageLine
} from './languagePacksView';

function row(over: Partial<LanguagePackRow> = {}): LanguagePackRow {
	return {
		code: 'ja',
		packs: 3,
		installed: 0,
		bytes: 2048,
		meanings: [{ code: 'de', packs: 1, installed: 0, bytes: 10 }],
		workspaces: 0,
		cards: 0,
		...over
	};
}

describe('language packs view', () => {
	it('says how much of a language is installed', () => {
		expect(installState(0, 3, 2048)).toBe('Not installed · 2 KiB');
		expect(installState(3, 3, 2048)).toBe('Installed · 2 KiB');
		expect(installState(1, 3, 2048)).toBe('1 of 3 packs installed · 2 KiB');
	});

	it('counts the workspaces and cards that use a language', () => {
		expect(usageLine(row())).toBe('');
		expect(usageLine(row({ workspaces: 1, cards: 1 }))).toBe('1 workspace · 1 card');
		expect(usageLine(row({ workspaces: 2, cards: 1240 }))).toBe('2 workspaces · 1,240 cards');
	});

	it('offers an install only when something is missing', () => {
		expect(installWanted(row(), [])).toBe(true);
		expect(installWanted(row({ installed: 3 }), [])).toBe(false);
		expect(installWanted(row({ installed: 3 }), ['de'])).toBe(true);
		const all = row({ installed: 3, meanings: [{ code: 'de', packs: 1, installed: 1, bytes: 10 }] });
		expect(installWanted(all, ['de'])).toBe(false);
		expect(meaningsInstalled(all)).toEqual(['de']);
	});

	it('knows when anything can be removed', () => {
		expect(anyInstalled(row())).toBe(false);
		expect(anyInstalled(row({ meanings: [{ code: 'de', packs: 1, installed: 1, bytes: 1 }] }))).toBe(true);
		expect(anyInstalled(row({ installed: 1 }))).toBe(true);
	});

	it('warns that learners keep their cards but lose the meanings', () => {
		expect(removeWarning(row(), 'Japanese')).toMatch(/install it again/);
		const text = removeWarning(row({ workspaces: 2, cards: 30 }), 'Japanese');
		expect(text).toContain('Japanese is studied in 2 workspaces, with 30 cards');
		expect(text).toContain('keep their cards and progress');
	});
});
