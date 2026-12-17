<script lang="ts">
	// One hear-the-tones question (contract 211): the tone-pair question with no text until it is answered.
	import TonePairQuestion from '../tonePairs/TonePairQuestion.svelte';
	import type { DrillQuestionProps } from '../types';

	let props: DrillQuestionProps = $props();
</script>

<TonePairQuestion {...props} listen />
