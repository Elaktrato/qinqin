// The compiled-in fallback themes (design §7, "Before anything loads"):
// qinqin Day and qinqin Night, painted before GET /api/themes answers on a
// first visit, offline without stored tokens, or when a slot's theme is gone.
// Copied from server/internal/themes/builtin/qinqin/themes.json;
// fallback.test.ts compares the two so they never drift. The qinqin palettes
// are CC BY-SA 4.0 (static/QINQIN-LICENSE.TXT, credited on the Sources page).

import type { Theme } from './types';

const themes: Theme[] = [
	{
		id: 'qinqin-day',
		name: 'qinqin Day',
		family: 'qinqin',
		scheme: 'light',
		colors: {
			chrome: '#ffffff',
			panel: '#ffffff',
			raised: '#eef9fd',
			line: '#c6e2ee',
			text: '#201533',
			muted: '#4b4d73',
			good: '#0b8457',
			warn: '#946500',
			bad: '#d2294f',
			gradeAgain: '#c8556a',
			gradeHard: '#b5762a',
			gradeGood: '#2e8b6f',
			gradeEasy: '#2a7ab8'
		},
		accents: {
			azure: '#0077b3',
			blue: '#1e579c',
			navy: '#203562',
			teal: '#00808a',
			violet: '#6b3fd6',
			pink: '#c4237a'
		},
		defaultAccent: 'azure'
	},
	{
		id: 'qinqin-night',
		name: 'qinqin Night',
		family: 'qinqin',
		scheme: 'dark',
		colors: {
			chrome: '#201533',
			panel: '#201533',
			raised: '#252446',
			line: '#1e579c',
			text: '#ffffff',
			muted: '#aebbdb',
			good: '#5fe39a',
			warn: '#ffc857',
			bad: '#ff6b8b',
			gradeAgain: '#f08aa0',
			gradeHard: '#f0b878',
			gradeGood: '#7fd8b0',
			gradeEasy: '#7ab8ff'
		},
		accents: {
			cyan: '#0ce6f2',
			azure: '#0098db',
			sky: '#7ab8ff',
			violet: '#b69cff',
			pink: '#ff7ab8',
			gold: '#ffd166'
		},
		defaultAccent: 'cyan'
	}
];

export const FALLBACK_THEMES: readonly Theme[] = Object.freeze(themes);

/** fallbackTheme: the compiled-in default theme of a slot. */
export function fallbackTheme(slot: 'light' | 'dark'): Theme {
	return FALLBACK_THEMES[slot === 'light' ? 0 : 1];
}
