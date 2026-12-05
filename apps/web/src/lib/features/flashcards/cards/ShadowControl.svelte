<script lang="ts">
	// Say it (#136, shadowing) on the answer of a listening or a dictation card: a text button in the card's
	// `.listen-controls` row that opens the recorder under the answer. Free practice: it changes no grade, keeps no
	// take (even with Keep my recordings on, which is a speaking card's) and counts in no statistic. The microphone is
	// asked for only when Record is pressed in the opened panel.
	import SpeakPanel from '#lib/speaking/SpeakPanel.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { Entry } from '#lib/api/types.ts';
	import type { ListeningSound } from './listening';

	let {
		entry,
		sound,
		onPlayModel,
		loadModel
	}: {
		entry: Pick<Entry, 'written' | 'language' | 'readings'>;
		sound: ListeningSound;
		onPlayModel: () => void;
		loadModel?: () => Promise<Blob | null>;
	} = $props();

	const uid = $props.id();
	let open = $state(false);
</script>

<div class="listen-controls">
	<Button variant="plain" icon="mic" aria-expanded={open} aria-controls="{uid}-panel" onclick={() => (open = !open)} data-testid="shadow-say-it">
		{t('flashcards.listening.sayIt')}
	</Button>
</div>
{#if open}
	<div id="{uid}-panel" class="shadow">
		<SpeakPanel
			written={entry.written}
			language={entry.language}
			readings={entry.readings}
			model={sound}
			{onPlayModel}
			loadModel={sound === 'clip' ? loadModel : undefined}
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
	.shadow {
		width: 100%;
	}
</style>
