// A part of Home outside the widget grid that the edit mode (#493) still takes off and brings back: the start offer
// for a fresh workspace (lib/starter/startOfferSection.svelte.ts). It keeps its place above the head and its owner
// decides where the choice is kept; the edit mode only lists it (× while it shows, in the hidden list while it is off).

export interface HomeSection {
	/** A plain word with dashes, unique on Home ('start-offer'). */
	readonly id: string;
	readonly title: string;
	readonly description: string;
	/** 'shown': on Home now; 'hidden': taken off, but it would show; 'none': nothing to show either way. */
	readonly state: 'shown' | 'hidden' | 'none';
	remove(): void;
	restore(): void;
}
