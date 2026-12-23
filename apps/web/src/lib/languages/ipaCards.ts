// Show IPA on cards (#745, Portuguese plan P8; docs/contracts/settings/ipa-cards.json): a language whose profile has
// `ipa` (Portuguese, Spanish #207) shows its words' IPA readings on a card with the answer only, by default, or never, per workspace
// (the workspace-settings key `ipaCards`). On a card's front an IPA reading is never shown and never a hint, whatever the
// mode; the word page and the lookup popup always show it. A language without `ipa` (German) keeps its IPA as a plain
// reading, on both sides.

import { profileOf } from './profiles';

export const IPA_CARDS_KEY = 'ipaCards';
export const IPA_CARDS_MODES = ['back', 'never'] as const;
export type IpaCardsMode = (typeof IPA_CARDS_MODES)[number];
export const IPA_CARDS_DEFAULT: IpaCardsMode = 'back';

/** readIpaCards reads `settings.ipaCards`: an absent or unknown value is `back`. */
export function readIpaCards(settings: Record<string, unknown> | null | undefined): IpaCardsMode {
	const stored = settings?.[IPA_CARDS_KEY];
	return (IPA_CARDS_MODES as readonly unknown[]).includes(stored) ? (stored as IpaCardsMode) : IPA_CARDS_DEFAULT;
}

const isIpa = (type: string): boolean => type.trim().toLowerCase() === 'ipa';

/**
 * cardReadings: the readings a card shows on `side` in `language`: an IPA reading of a language whose profile has `ipa`
 * is left out on the front, and on the back when the mode is `never`; every other reading stays, in its order.
 */
export function cardReadings<T extends { type: string }>(
	readings: readonly T[],
	language: string | null | undefined,
	mode: IpaCardsMode,
	side: 'front' | 'back'
): T[] {
	if (!profileOf(language ?? '').ipa || (side === 'back' && mode === 'back')) return [...readings];
	return readings.filter((r) => !isIpa(r.type));
}

/** ipaCardsPatch: the merge patch (settings contract) that sets the mode. */
export function ipaCardsPatch(mode: IpaCardsMode): Record<string, unknown> {
	return { [IPA_CARDS_KEY]: mode };
}
