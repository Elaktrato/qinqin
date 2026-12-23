// The stress marks of Russian sentences as a component reads them (#719): `marks(language, text, given)` is [] until
// the session's sentenceMarks (./sentenceStress.ts) has them, then the marks; reading it starts the load once. Outside
// a signed-in session, offline, or in a language without stress, no marks.

import { existingApp } from '#lib/context/context.ts';
import { hasInWordReadings } from './profiles';
import { sentenceMarks } from './sentenceStress';
import type { StressMark } from './stress';

/** SentenceStressView: the stress marks of sentences, loaded once per text from the session's cache. */
export class SentenceStressView {
	readonly #cache: () => Map<string, Promise<StressMark[]>> | null;
	#marks = $state.raw(new Map<string, readonly StressMark[]>());

	constructor(cache: () => Map<string, Promise<StressMark[]>> | null) {
		this.#cache = cache;
	}

	/** The marks of `text` (code-point indices); `given` a stressed spelling the sentence carries (its reading). */
	marks(language: string, text: string, given?: string | null): readonly StressMark[] {
		if (text === '' || !hasInWordReadings(language)) return [];
		const key = `${language}\u0000${text}\u0000${given ?? ''}`;
		const known = this.#marks.get(key);
		if (known) return known;
		const cache = this.#cache();
		if (cache === null) return [];
		void sentenceMarks(cache, language, text, given).then((marks) => {
			if (this.#marks.get(key) === marks) return;
			this.#marks = new Map(this.#marks).set(key, marks);
		});
		return [];
	}
}

/** useSentenceStress: the view over the signed-in session's cache; call it while the component is initialised. */
export function useSentenceStress(): SentenceStressView {
	const app = existingApp();
	return new SentenceStressView(() => (app?.session && app.auth.token ? app.session.caches.sentenceStress : null));
}
