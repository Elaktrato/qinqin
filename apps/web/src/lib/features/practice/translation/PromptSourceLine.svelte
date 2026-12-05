<script lang="ts">
	// Where a prompt comes from (#307): a Tatoeba sentence's credit (CC BY 2.0 FR names the authors: the translation
	// the prompt is, and, once shown, the sentence it translates), the course of a course line, or the AI mark.
	import { t } from '#lib/i18n/index.ts';
	import SentenceCredit from '#lib/entry/SentenceCredit.svelte';
	import { tatoebaCredit } from './view';
	import type { ExercisePrompt } from './exercise';

	let { prompt }: { prompt: ExercisePrompt } = $props();
	const credit = $derived(prompt.credit ? tatoebaCredit(prompt.credit) : null);
</script>

<p class="source">
	{#if prompt.source === 'tatoeba' && credit}
		<SentenceCredit {credit} />
	{:else if prompt.source === 'course'}
		{t('practice.translation.source.courseLine', { course: prompt.course?.title || prompt.course?.id || '' })}
	{:else}
		{t('practice.translation.source.aiLine', { model: prompt.ai?.model ?? '' })}
	{/if}
</p>

<style>
	.source {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
</style>
