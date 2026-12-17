<script lang="ts">
	// The book's credits (#418, from BookView): its attribution, licence note and source.
	import { t } from '#lib/i18n/index.ts';
	import type { Book } from '#lib/api/types.ts';

	let { book, sourceUrl }: { book: Book; sourceUrl: string } = $props();
</script>

<footer class="credits">
	<!-- A story from due words (docs/contracts/story/): the attribution is the words it was written around. -->
	{#if book.source === 'story'}<p>{t('reader.story.credits')}</p>{/if}
	{#if book.attribution}<p class="attribution">{book.attribution}</p>{/if}
	{#if book.licenseNote}<p>{book.licenseNote}</p>{/if}
	{#if sourceUrl}
		<p>
			{t('reader.book.source')}
			<a href={sourceUrl} target="_blank" rel="noopener noreferrer">{book.source || sourceUrl}</a>
		</p>
	{:else if book.source && book.source !== 'story'}
		<p>{t('reader.book.sourceNamed', { source: book.source })}</p>
	{/if}
</footer>

<style>
	.credits {
		margin-top: var(--space-6);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.credits p {
		margin: var(--space-1) 0;
	}

	/* Aozora attributions are several lines (底本, 入力, 校正...). */
	.attribution {
		white-space: pre-line;
	}
</style>
