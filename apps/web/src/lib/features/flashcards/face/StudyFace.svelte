<script lang="ts">
	// The study session's "open page" (#101; v0.11.0 Session board): no card box; every kind has the same parts in
	// the same places — the tags (the task in the accent, the level, the deck), the prompt centred in the free height,
	// the answer area and the answer below a hairline — between the session top and the docked actions (a 52px
	// primary, then the grade row). The card fills its regions with FacePrompt / FaceWork / FaceAnswer and registers
	// its primary action (cardFace.svelte.ts); the session provides the face and passes the grade bar. A long press on
	// the card (lib/ui longPress: touch, mouse, keyboard) and the options button in the top open the card menu
	// (`onmenu`, #359). Desktop: the same column, centred.
	//
	// API: <StudyFace kindLabel deck? level? cardLabel headingLabel progress countText done keys tags? note? grades? aux? onmenu? menuOpen? menuDisabled? bind:heading>card</StudyFace>
	import type { Snippet } from 'svelte';
	import ActionDock from './ActionDock.svelte';
	import FaceHeader from './FaceHeader.svelte';
	import SessionTop from './SessionTop.svelte';
	import { longPress } from '#lib/ui/longPress.ts';

	let {
		kindLabel,
		deck = null,
		level = null,
		cardLabel,
		headingLabel,
		progress,
		countText,
		done,
		keys,
		tags = [],
		note,
		status,
		grades,
		aux,
		onend,
		onmenu,
		menuOpen = false,
		menuDisabled = false,
		heading = $bindable(),
		children
	}: {
		kindLabel: string;
		/** The card's deck and level, each shown as a tag (#286). */
		deck?: string | null;
		level?: string | null;
		cardLabel: string;
		headingLabel: string;
		progress: { position: number; total: number };
		countText: string;
		done: boolean;
		keys: string;
		/** The session's status tags for this showing (practice, tier, re-show, new, graded), as text. */
		tags?: readonly string[];
		note?: Snippet;
		status?: Snippet;
		grades?: Snippet;
		/** The session's Back controls in the action dock (#131). */
		aux?: Snippet;
		heading?: HTMLElement;
		/** End session (the close button); without it the button is a plain link to /study. */
		onend?: () => void;
		/** Opens the card menu (#359): the long press and the top's options button; absent: neither. */
		onmenu?: () => void;
		menuOpen?: boolean;
		/** No card to open the menu for (between cards, #486): the options button stays in place, disabled. */
		menuDisabled?: boolean;
		children: Snippet;
	} = $props();
</script>

<div class="study-face">
	<SessionTop {progress} {countText} {onend} {onmenu} {menuOpen} {menuDisabled} />
	{#if status}{@render status()}{/if}
	<article
		class="fc"
		aria-label={cardLabel}
		use:longPress={{ onpress: () => onmenu?.(), disabled: onmenu === undefined || menuDisabled }}
	>
		<FaceHeader {kindLabel} {headingLabel} {deck} {level} {tags} bind:heading />
		{@render children()}
		{#if note}{@render note()}{/if}
	</article>
	<ActionDock {done} {grades} {aux} {keys} />
</div>

<style>
	.study-face {
		box-sizing: border-box;
		display: grid;
		grid-template-rows: auto 1fr auto auto;
		gap: var(--space-2);
		width: 100%;
		max-width: 34rem;
		min-height: calc(100dvh - var(--top-bar-space));
		margin: 0 auto;
		padding: 0 var(--space-4);
	}
	/* The prompt takes the free height and centres in it (the board's word in the middle of the screen). */
	.fc {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		grid-template-rows: auto;
		grid-auto-rows: auto;
		align-content: start;
		gap: var(--space-4);
		min-width: 0;
		padding: var(--space-2) calc(var(--space-1) * 1.5) var(--space-3);
		-webkit-touch-callout: none;
	}
	.fc > :global(.face-prompt) {
		padding-block: var(--space-6);
	}
</style>
