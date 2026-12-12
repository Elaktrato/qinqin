// The theme editor's names for colour tokens and token groups (#311): a review pair names `accent:<key>` and
// `onAccent` as well as the 13 colours.
import { t, type MessageKey } from '#lib/i18n/index.ts';
import type { ColorKey } from '#lib/theme/types.ts';

export const TOKEN_LABELS: Record<ColorKey, MessageKey> = {
	chrome: 'settings.themeEditor.token.chrome',
	panel: 'settings.themeEditor.token.panel',
	raised: 'settings.themeEditor.token.raised',
	line: 'settings.themeEditor.token.line',
	text: 'settings.themeEditor.token.text',
	muted: 'settings.themeEditor.token.muted',
	good: 'settings.themeEditor.token.good',
	warn: 'settings.themeEditor.token.warn',
	bad: 'settings.themeEditor.token.bad',
	gradeAgain: 'settings.themeEditor.token.gradeAgain',
	gradeHard: 'settings.themeEditor.token.gradeHard',
	gradeGood: 'settings.themeEditor.token.gradeGood',
	gradeEasy: 'settings.themeEditor.token.gradeEasy'
};

export const GROUP_LABELS: Record<'surfaces' | 'text' | 'states' | 'grades', MessageKey> = {
	surfaces: 'settings.themeEditor.group.surfaces',
	text: 'settings.themeEditor.group.text',
	states: 'settings.themeEditor.group.states',
	grades: 'settings.themeEditor.group.grades'
};

/** tokenLabel: the name of a colour token, `onAccent` or `accent:<key>` as the editor shows it. */
export function tokenLabel(token: string): string {
	if (token === 'onAccent') return t('settings.themeEditor.token.onAccent');
	if (token.startsWith('accent:'))
		return t('settings.themeEditor.token.accentNamed', { name: token.slice('accent:'.length) });
	const key = TOKEN_LABELS[token as ColorKey];
	return key ? t(key) : token;
}
