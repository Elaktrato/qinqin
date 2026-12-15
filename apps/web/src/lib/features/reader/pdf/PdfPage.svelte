<script lang="ts">
	// The page of a PDF a chapter was read from (#469): a book added from a PDF on this device keeps the PDF here
	// (bookPdfs), and each of its chapters can show its page, drawn on the device, behind a quiet toggle: the layout,
	// the figures, or the scan a page's text was read from. On another device, or once the PDF is gone, nothing shows.
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Skeleton } from '#lib/ui/index.ts';
	import { deviceIndexedDB } from '../deviceFiles';
	import { bookPdfStore } from './bookPdfs';
	import { SHOW_PAGE_EDGE, openPdf, renderPage } from './pdfjs';

	let { bookId, page }: { bookId: number; page: number } = $props();

	const session = useSession();
	let pdf = $state.raw<Blob | null>(null);
	let open = $state(false);
	let url = $state<string | null>(null);
	let failed = $state(false);

	$effect(() => {
		const id = bookId;
		const user = session.user;
		let live = true;
		pdf = null;
		if (user !== null)
			void bookPdfStore({ indexedDB: deviceIndexedDB(), user })
				.get(id)
				.then((found) => live && (pdf = found));
		return () => (live = false);
	});

	// The page is drawn when it is first shown, and again when the chapter's page changes.
	$effect(() => {
		const file = pdf;
		const n = page;
		if (!open || !file) return;
		let live = true;
		let made: string | null = null;
		url = null;
		failed = false;
		void (async () => {
			try {
				const doc = await openPdf(new Uint8Array(await file.arrayBuffer()));
				try {
					const image = await renderPage(doc, n, SHOW_PAGE_EDGE);
					if (!live) return;
					made = URL.createObjectURL(image);
					url = made;
				} finally {
					await doc.close();
				}
			} catch {
				if (live) failed = true;
			}
		})();
		return () => {
			live = false;
			if (made) URL.revokeObjectURL(made);
		};
	});
</script>

{#if pdf}
	<div class="pdf-page">
		<Button variant="plain" aria-expanded={open} onclick={() => (open = !open)}>
			{open ? t('reader.pdf.hidePage') : t('reader.pdf.showPage')}
		</Button>
		{#if open}
			{#if url}
				<img src={url} alt={t('reader.pdf.pageAlt', { page })} />
				<p class="note">{t('reader.pdf.pageNote')}</p>
			{:else if failed}
				<p class="note" role="alert">{t('reader.pdf.pageFailed')}</p>
			{:else}
				<Skeleton count={3} label={t('reader.pdf.drawing')} />
			{/if}
		{/if}
	</div>
{/if}

<style>
	.pdf-page {
		display: grid;
		justify-items: start;
		gap: var(--space-2);
		margin: 0 0 var(--space-4);
		min-width: 0;
	}

	img {
		display: block;
		max-width: 100%;
		max-height: 80vh;
		border-radius: var(--radius);
		border: 1px solid var(--hair);
	}

	.note {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
</style>
