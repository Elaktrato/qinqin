<script lang="ts">
	// Say it (#136, shadowing): a text button that opens the recorder (SpeakPanel) under it. On the answer of a
	// listening or a dictation card it sits in the card's `.listen-controls` row; elsewhere SayIt wraps it (the entry
	// page, the vocab answer, the reader selection, grammar examples). Free practice: it changes no grade, keeps no
	// take (even with Keep my recordings on, which is a speaking card's) and counts in no statistic. The microphone is
	// asked for only when Record is pressed in the opened panel.
	import SpeakPanel from './SpeakPanel.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { Entry } from '#lib/api/types.ts';
	import type { ListeningSound } from '#lib/features/flashcards/cards/listening.ts';
	import type { PitchAccentPattern } from './japanese';
	import type { ModelAudio } from './modelSource';

	let {
		entry,
		sound,
		onPlayModel,
		loadModel,
		accents = [],
		align = 'center',
		practice = false,
		describedBy,
		pending = false,
		compact = false,
		onOpen
	}: {
		/** What is said: a word (with readings: tones and downstep are judged) or a sentence (no readings: the line only). */
		entry: Pick<Entry, 'written' | 'language' | 'readings'>;
		sound: ListeningSound;
		onPlayModel: () => void;
		loadModel?: () => Promise<ModelAudio | null>;
		accents?: readonly PitchAccentPattern[];
		/** The row's alignment: centred on a card, at the start on a page. */
		align?: 'center' | 'start';
		/** Outside a card: the privacy line says the take is gone when this closes. */
		practice?: boolean;
		/** The id of what is said (a sentence in a list), so "Say it" is told apart by a screen reader. */
		describedBy?: string;
		/** The model is still being found (SayIt): the button says so (aria-busy) and the panel waits. */
		pending?: boolean;
		/** In a 2rem row (the reader popup's line): the 44 px target overlaps the row's edges instead of growing it. */
		compact?: boolean;
		/** The panel opened (SayIt resolves its model then). */
		onOpen?: () => void;
	} = $props();

	const uid = $props.id();
	let open = $state(false);

	function toggle(): void {
		open = !open;
		if (open) onOpen?.();
	}
</script>

<div class="listen-controls" class:start={align === 'start'} class:compact>
	<Button
		variant="plain"
		icon="mic"
		aria-expanded={open}
		aria-controls="{uid}-panel"
		aria-describedby={describedBy}
		aria-busy={open && pending}
		onclick={toggle}
		data-testid="shadow-say-it"
	>
		{t('flashcards.listening.sayIt')}
	</Button>
</div>
{#if open && !pending}
	<div id="{uid}-panel" class="shadow">
		<SpeakPanel
			written={entry.written}
			language={entry.language}
			readings={entry.readings}
			model={sound}
			{onPlayModel}
			{accents}
			{practice}
			loadModel={sound === 'none' ? undefined : loadModel}
		/>
	</div>
{/if}

<style>
	.listen-controls {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
	}
	.listen-controls.start {
		justify-content: flex-start;
	}
	.listen-controls.compact {
		margin-block: calc((2rem - var(--hit)) / 2);
	}
	.shadow {
		width: 100%;
	}
</style>
