<script lang="ts">
	// The one Hint control of every card kind (#215): a small button and the H key (Alt+H inside a text
	// field). Each press reveals the next hint in the fixed order; nothing is shown when no hint is left or
	// the card is answered. The grade rule is applied by the session (lib/features/flashcards/face/hints.ts).
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import Button from '#lib/ui/Button.svelte';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import { useCardHints } from './cardHints.svelte';
	import type { HintKind } from './hints';
	import type { MessageKey } from '#lib/i18n/index.ts';

	const hints = useCardHints();
	// The hint key from the shortcut registry (#306, `study.hint`: H, or Alt+H in a text field).
	const shortcuts = useShortcuts();
	const hintKeys = $derived(shortcuts.keysOf('study.hint'));
	// aria-keyshortcuts values (the written form is the ARIA key syntax, not interface text).
	const KEYS_IN_FIELD = $derived(hintKeys.map((k) => (k.startsWith('Alt+') ? k : `Alt+${k}`)).join(' '));
	const KEYS = $derived(
		[...hintKeys, KEYS_IN_FIELD].filter((k, i, all) => k !== '' && all.indexOf(k) === i).join(' ')
	);
	let announcement = $state('');
	let note = $state<HTMLElement | null>(null);
	// Focus is in a text field: there H is a letter, only Alt+H asks.
	let inTextField = $state(false);
	const FIELD = 'input, textarea, select, [contenteditable="true"], [data-card-input]';

	// What the live region says after each hint kind (a new kind adds its line here).
	const SHOWN = {
		reading: 'flashcards.hint.shownReading',
		picture: 'flashcards.hint.shownPicture',
		written: 'flashcards.hint.shownWritten',
		romanisation: 'flashcards.hint.shownRomanisation'
	} as const satisfies Record<HintKind, MessageKey>;

	function ask(): void {
		const button =
			document.activeElement instanceof HTMLElement && document.activeElement.dataset.testid === 'hint-button';
		const kind = hints.reveal();
		if (kind === null) return;
		announcement = t(SHOWN[kind]);
		// The button goes away with the last hint: a focused button would drop focus to the page, so the
		// announcement (which says what was shown) takes it.
		if (button && !hints.canReveal) void tick().then(() => note?.focus());
	}

	function onKeydown(event: KeyboardEvent): void {
		if (event.defaultPrevented || !hints.canReveal) return;
		const target = event.target instanceof HTMLElement ? event.target : null;
		const inField = target?.closest(FIELD) != null;
		if (isImeKey(event) || !shortcuts.matches('study.hint', event, inField)) return;
		event.preventDefault();
		ask();
	}
</script>

<svelte:window
	onkeydown={onKeydown}
	onfocusin={(e) => (inTextField = e.target instanceof HTMLElement && e.target.closest(FIELD) !== null)}
/>

{#if hints.canReveal}
	<Button
		variant="plain"
		onclick={ask}
		aria-keyshortcuts={(inTextField ? KEYS_IN_FIELD : KEYS) || undefined}
		data-testid="hint-button"
	>
		{t('flashcards.hint.button')}
	</Button>
{/if}
<span class="sr-only" aria-live="polite" tabindex="-1" bind:this={note} data-testid="hint-note">{announcement}</span>
