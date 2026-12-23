// The start offer as a part of Home the edit mode can take off and bring back (#493, widgets/edit/homeSection.ts).
// Home makes one and hands it to StartOffer (which says what it offers and does the work) and to the edit mode (which
// lists it). Taking it off is "Not now" (the same keys: per workspace, on this device); bringing it back clears them.
import { t } from '#lib/i18n/index.ts';
import { languageLabel } from '#lib/languages/index.ts';
import type { HomeSection } from '#lib/widgets/edit/homeSection.ts';

interface Actions {
	remove(): void;
	restore(): void;
}

/** The start offer as a Home section the edit mode can take off (its "Not now") and bring back (#493). */
export class StartOfferSection implements HomeSection {
	readonly id = 'start-offer';
	state = $state<HomeSection['state']>('none');
	/** The workspace's language, for the description ('' with none). */
	language = $state('');
	#actions: Actions | null = null;

	get title(): string {
		return t('app.home.start.title');
	}

	get description(): string {
		return this.language === '' ? '' : t('app.home.start.kicker', { language: languageLabel(this.language) });
	}

	/** StartOffer's actions while it is mounted; the returned function lets go of them. */
	attach(actions: Actions): () => void {
		this.#actions = actions;
		return () => {
			if (this.#actions !== actions) return;
			this.#actions = null;
			this.state = 'none';
		};
	}

	remove(): void {
		this.#actions?.remove();
	}

	restore(): void {
		this.#actions?.restore();
	}
}
