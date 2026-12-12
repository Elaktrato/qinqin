<script lang="ts">
	// The "Notes" block under a pack table: each pack's notice, and where it shares paragraphs with an earlier note.
	import { t } from '#lib/i18n/index.ts';
	import NoticeParagraphs from '#lib/sources/NoticeParagraphs.svelte';
	import type { PackTable } from '#lib/sources/sections.ts';

	let { table }: { table: PackTable } = $props();
</script>

<!-- The visible "Notes" heading names the list: a dl has no role that
     aria-labelledby could reliably name. -->
{#if table.notes.length > 0}
	<h3 class="notes-heading">{t('sources.notes')}</h3>
	<dl class="notes">
		{#each table.notes as note (note.id)}
			<dt id={note.id} tabindex="-1">{note.name}</dt>
			<dd>
				<NoticeParagraphs list={note.paragraphs} lang={note.lang} sharedWith={note.sharedWith} />
			</dd>
		{/each}
	</dl>
{/if}

<style>
	.notes-heading {
		margin: 1.2rem 0 0.4rem;
		font-size: 1rem;
	}

	.notes {
		margin: 0;
		font-size: 0.9rem;
	}

	.notes dt {
		font-weight: 600;
		margin-top: 0.8rem;
		scroll-margin-top: 4rem;
	}

	.notes dt:first-child {
		margin-top: 0;
	}

	.notes dt:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.notes dd {
		margin: 0.2rem 0 0;
		padding-inline-start: var(--space-3);
		border-inline-start: 1px solid var(--hair);
	}

	@media (forced-colors: active) {
		.notes dt:focus-visible {
			outline-color: Highlight;
		}
	}
</style>
