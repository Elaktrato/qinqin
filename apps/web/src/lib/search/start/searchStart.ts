// How Search was opened (#468): the Android widget's and the app shortcuts' Look up (`?start=lookup`) and Add a word
// (`?start=add`) open Search with the keyboard up; Add a word also says how a word is added (from its page).

export type StartMode = 'lookup' | 'add';

/** startModeOf: the `start` parameter when it is one of the two, else null. */
export function startModeOf(params: Pick<URLSearchParams, 'get'>): StartMode | null {
	const raw = params.get('start');
	return raw === 'lookup' || raw === 'add' ? raw : null;
}
