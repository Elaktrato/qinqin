<script lang="ts">
	// A reading text (or the texts of a comparison, each under its label): paragraphs and tables in the study font on
	// the raised inset (the one box: Panel). A text's numbered blanks show as the stem draws them.
	import { Panel } from '#lib/ui/index.ts';
	import ExamStem from './ExamStem.svelte';
	import { textBlocks } from './stem';
	import type { ExamText } from './pack';

	let { texts, lang }: { texts: readonly ExamText[]; lang: string } = $props();
</script>

<Panel raised class="exam-passage">
	<div class="body" {lang}>
		{#each texts as text, i (i)}
			{#if text.label}<p class="label"><ExamStem text={text.label} {lang} size="inline" /></p>{/if}
			{#each textBlocks(text.text) as block, j (j)}
				{#if block.kind === 'paragraph'}
					<p>
						{#each block.lines as line, k (k)}{#if k > 0}<br />{/if}<ExamStem
								text={line}
								{lang}
								size="inline"
							/>{/each}
					</p>
				{:else}
					<table>
						<thead>
							<tr>
								{#each block.head as cell, k (k)}<th>
										<ExamStem text={cell} {lang} size="inline" />
									</th>{/each}
							</tr>
						</thead>
						<tbody>
							{#each block.rows as row, k (k)}
								<tr>
									{#each row as cell, m (m)}<td>
											<ExamStem text={cell} {lang} size="inline" />
										</td>{/each}
								</tr>
							{/each}
						</tbody>
					</table>
				{/if}
			{/each}
		{/each}
	</div>
</Panel>

<style>
	.body {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
		line-height: 2;
		text-align: start;
	}
	p {
		margin: 0 0 var(--space-3);
	}
	p:last-child {
		margin-bottom: 0;
	}
	.label {
		font-family: var(--font-ui);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
		margin-top: var(--space-4);
	}
	.label:first-child {
		margin-top: 0;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: var(--font-size-s);
		line-height: 1.6;
		margin-bottom: var(--space-3);
	}
	th,
	td {
		padding: var(--space-2);
		border-bottom: 1px solid var(--hair);
		text-align: start;
		vertical-align: top;
	}
	th {
		font-weight: var(--weight-bold);
		border-bottom-color: var(--line);
	}
	:global(.exam-passage) {
		border-radius: var(--radius-large);
	}
</style>
