<script lang="ts">
	// A text of the Sources page in its language: each CJK run gets its own lang, so it is shown with the right
	// glyphs (scriptRuns, notice.ts).
	import { scriptRuns } from '#lib/sources/notice.ts';

	let { value, lang }: { value: string; lang: string } = $props();
</script>

{#each scriptRuns(value, lang) as run, i (i)}{#if run.lang}<span lang={run.lang}>
			{run.text}
		</span>{:else}{run.text}{/if}{/each}
