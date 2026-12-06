import { describe, expect, it } from 'vitest';
import { activeStatsTab, isStatsTab, statsPanelLabel, statsTabs, tabKeyTarget } from './statsTabs';

describe('statsTabs', () => {
	it('offers Overview, Characters, Forecast and Goals for Han languages with flashcards on', () => {
		expect(statsTabs('zh', true).map((tab) => tab.id)).toEqual(['overview', 'characters', 'forecast', 'goals']);
		expect(statsTabs('ja', true).map((tab) => tab.id)).toEqual(['overview', 'characters', 'forecast', 'goals']);
		expect(statsTabs('zh-TW', true).map((tab) => tab.id)).toEqual(['overview', 'characters', 'forecast', 'goals']);
	});

	it('leaves Characters out for other languages and Forecast out with flashcards off; Goals always (#363)', () => {
		expect(statsTabs('es', true).map((tab) => tab.id)).toEqual(['overview', 'forecast', 'goals']);
		expect(statsTabs('zh', false).map((tab) => tab.id)).toEqual(['overview', 'characters', 'goals']);
		expect(statsTabs('ko', false).map((tab) => tab.id)).toEqual(['overview', 'goals']);
	});

	it('offers only Overview while no workspace is chosen', () => {
		expect(statsTabs(null, true).map((tab) => tab.id)).toEqual(['overview']);
	});

	it('links each tab to its own URL', () => {
		expect(statsTabs('zh', true)).toEqual([
			{ id: 'overview', label: 'Overview', href: '/stats' },
			{ id: 'characters', label: 'Characters', href: '/stats/characters' },
			{ id: 'forecast', label: 'Forecast', href: '/stats/forecast' },
			{ id: 'goals', label: 'Goals', href: '/stats/goals' }
		]);
	});
});

describe('activeStatsTab', () => {
	it('maps the Progress URLs to their view; your week is a page of its own', () => {
		expect(activeStatsTab('/stats')).toBe('overview');
		expect(activeStatsTab('/stats/')).toBe('overview');
		expect(activeStatsTab('/stats/characters')).toBe('characters');
		expect(activeStatsTab('/stats/characters/')).toBe('characters');
		expect(activeStatsTab('/stats/forecast')).toBe('forecast');
		expect(activeStatsTab('/stats/week')).toBe('week');
		expect(activeStatsTab('/stats/goals')).toBe('goals');
		expect(activeStatsTab('/stats/milestones')).toBe('milestones');
	});

	it('is null anywhere else', () => {
		expect(activeStatsTab('/stats/other')).toBeNull();
		expect(activeStatsTab('/statsx')).toBeNull();
		expect(activeStatsTab('/study/map')).toBeNull();
		expect(activeStatsTab('/')).toBeNull();
	});
});

describe('isStatsTab', () => {
	it('the four views are tabs; your week and milestones are not', () => {
		expect(isStatsTab('overview')).toBe(true);
		expect(isStatsTab('forecast')).toBe(true);
		expect(isStatsTab('goals')).toBe(true);
		expect(isStatsTab('week')).toBe(false);
		expect(isStatsTab('milestones')).toBe(false);
		expect(isStatsTab(null)).toBe(false);
	});
});

describe('tabKeyTarget', () => {
	it('moves right and left, wrapping round', () => {
		expect(tabKeyTarget('ArrowRight', 0, 2)).toBe(1);
		expect(tabKeyTarget('ArrowRight', 1, 2)).toBe(0);
		expect(tabKeyTarget('ArrowLeft', 1, 2)).toBe(0);
		expect(tabKeyTarget('ArrowLeft', 0, 2)).toBe(1);
	});

	it('jumps to the first and last tab', () => {
		expect(tabKeyTarget('Home', 2, 3)).toBe(0);
		expect(tabKeyTarget('End', 0, 3)).toBe(2);
	});

	it('stays on a single tab', () => {
		expect(tabKeyTarget('ArrowRight', 0, 1)).toBe(0);
		expect(tabKeyTarget('End', 0, 1)).toBe(0);
	});

	it('ignores other keys and an empty list', () => {
		expect(tabKeyTarget('ArrowDown', 0, 2)).toBeNull();
		expect(tabKeyTarget('Enter', 0, 2)).toBeNull();
		expect(tabKeyTarget('a', 0, 2)).toBeNull();
		expect(tabKeyTarget('ArrowRight', 0, 0)).toBeNull();
	});

	it('starts from the edges when no tab is selected', () => {
		expect(tabKeyTarget('ArrowRight', -1, 2)).toBe(0);
		expect(tabKeyTarget('ArrowLeft', -1, 2)).toBe(1);
	});
});

describe('your week', () => {
	it('is never a tab, and is active on /stats/week, with or without a slash', () => {
		expect(statsTabs('zh', true).map((tab) => tab.id)).not.toContain('week');
		expect(activeStatsTab('/stats/week')).toBe('week');
		expect(activeStatsTab('/stats/week/')).toBe('week');
	});

	it('names the panel', () => {
		expect(statsPanelLabel('week')).toBe('Your week');
		expect(statsPanelLabel('characters')).toBe('Characters');
		expect(statsPanelLabel('forecast')).toBe('Forecast');
		expect(statsPanelLabel('overview')).toBe('Overview');
		expect(statsPanelLabel(null)).toBe('Overview');
	});
});
