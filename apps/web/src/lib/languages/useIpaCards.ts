// The Show IPA on cards mode of the current workspace (#745, ./ipaCards.ts), for the card faces: `back` outside an app
// context, signed out or while the workspace list is loading (the default). Call it while the component is
// initialised (it reads the context); `mode` is reactive.

import { existingApp } from '#lib/context/context.ts';
import { cardReadings, readIpaCards, type IpaCardsMode } from './ipaCards';

export interface IpaCardsView {
	readonly mode: IpaCardsMode;
	/** The readings a card shows on `side` (ipaCards.ts `cardReadings`). */
	on<T extends { type: string }>(readings: readonly T[], language: string, side: 'front' | 'back'): T[];
}

/** useIpaCards: the current workspace's Show IPA on cards mode and the readings a card side shows by it. */
export function useIpaCards(): IpaCardsView {
	const app = existingApp();
	const mode = (): IpaCardsMode => readIpaCards(app?.session?.workspaces.current?.settings);
	return {
		get mode() {
			return mode();
		},
		on: (readings, language, side) => cardReadings(readings, language, mode(), side)
	};
}
