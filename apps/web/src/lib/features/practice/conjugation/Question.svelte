<script lang="ts">
	// The conjugation drill's question: a table language's verb × tense (TableQuestion) or a Japanese word × family
	// (ConjugationQuestion). A round is one workspace's, so one language: the component it shows never changes within it.
	import type { DrillQuestionProps } from '../types';
	import ConjugationQuestion from './ConjugationQuestion.svelte';
	import TableQuestion from './TableQuestion.svelte';

	let props: DrillQuestionProps = $props();
	const table = $derived((props.item.data as { kind?: string } | undefined)?.kind === 'table');
</script>

{#if table}
	<TableQuestion {...props} />
{:else}
	<ConjugationQuestion {...props} />
{/if}
