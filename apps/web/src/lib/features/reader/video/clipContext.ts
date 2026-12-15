// How a card made in the video page's lookup reaches the page's clip maker (#554 stage 3): the player provides a
// function for its subtree (the lookup popups and sheets), and the popup's study actions call it with the sentence's
// place once the card is made. Outside the video page there is none, and nothing is cut.
import { getContext, setContext } from 'svelte';
import type { BookPlace } from '../useLookup.svelte';

/** Called with a saved sentence's place in the video text. */
export type WantClip = (place: BookPlace) => void;

const KEY = Symbol('qinqin.video.clips');

/** provideClipMaker: the calling component's subtree hands its new cards' places to `want`. */
export function provideClipMaker(want: WantClip): void {
	setContext(KEY, want);
}

/** useClipMaker: the video page's clip maker, or null elsewhere. */
export function useClipMaker(): WantClip | null {
	return getContext<WantClip | undefined>(KEY) ?? null;
}

/** clipMakerContext: the context map entry a component test renders with to see `want`. */
export function clipMakerContext(want: WantClip): Map<unknown, unknown> {
	return new Map<unknown, unknown>([[KEY, want]]);
}
