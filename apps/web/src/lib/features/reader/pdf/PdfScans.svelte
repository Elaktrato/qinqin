<script lang="ts">
	// The scanned pages of a PDF as they were read (#469): each page's picture beside its text, which the person
	// checks against the picture and can correct before the PDF is added. On a phone the picture is above its text.
	import { t } from '#lib/i18n/index.ts';
	import { Field } from '#lib/ui/index.ts';
	import type { PdfImportFlow } from './pdfImportFlow.svelte';

	let { flow }: { flow: PdfImportFlow } = $props();

	// One object URL per picture, made once and revoked when the list goes.
	const urls = new Map<Blob, string>();
	function urlOf(image: Blob): string {
		let url = urls.get(image);
		if (!url) urls.set(image, (url = URL.createObjectURL(image)));
		return url;
	}
	$effect(() => () => {
		for (const url of urls.values()) URL.revokeObjectURL(url);
		urls.clear();
	});

	const source = $derived.by(() => {
		const last = flow.scans.at(-1);
		if (!last) return '';
		return last.engine === 'ai' && last.model
			? t('reader.pdf.readByAi', { model: last.model })
			: t('reader.pdf.readByServer');
	});
</script>

{#if flow.scans.length > 0}
	<p class="source" role="note">{source}</p>
	<ol class="scans" aria-label={t('reader.pdf.scansLabel')}>
		{#each flow.scans as scan (scan.page)}
			<li>
				<img src={urlOf(scan.image)} alt={t('reader.pdf.pageAlt', { page: scan.page })} />
				<Field
					label={t('reader.pdf.pageText', { page: scan.page })}
					multiline
					bind:value={scan.text}
					disabled={flow.recognising}
				/>
			</li>
		{/each}
	</ol>
{/if}

<style>
	.source {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.scans {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-5);
	}

	li {
		display: grid;
		gap: var(--space-3);
		align-items: start;
		min-width: 0;
	}

	img {
		display: block;
		max-width: 100%;
		max-height: 50vh;
		border-radius: var(--radius);
		border: 1px solid var(--hair);
	}

	@media (min-width: 720px) {
		li {
			grid-template-columns: minmax(10rem, 18rem) minmax(0, 1fr);
		}
	}
</style>
