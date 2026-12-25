// The state of a Sources page block that shows only while a pack of its kind is installed (OptionalPackSection): the
// packs a list route answers, its load error, and the block's view. Create it while the page is initialised; load()
// (re)reads the list.
import { errorText } from '#lib/api/apiErrors.ts';
import type { PackTable } from './sections';

export interface OptionalPacks {
	readonly view: { show: boolean; table: PackTable };
	readonly error: string;
	load(): Promise<void>;
}

/** optionalPacks keeps one block's packs: list reads them, section draws them, errorMessage names a failed load. */
export function optionalPacks<T>(
	list: () => Promise<T[]>,
	section: (packs: T[], error: string) => { show: boolean; table: PackTable },
	errorMessage: () => string
): OptionalPacks {
	let packs = $state<T[]>([]);
	let error = $state('');
	const view = $derived(section(packs, error));
	return {
		get view() {
			return view;
		},
		get error() {
			return error;
		},
		async load() {
			error = '';
			try {
				packs = await list();
			} catch (err) {
				packs = [];
				error = errorText(err, errorMessage());
			}
		}
	};
}
