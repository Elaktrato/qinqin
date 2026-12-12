<script lang="ts">
	// The photo a Reader text was read from (#467): a text sent from Search's photo lookup keeps its photo on this
	// device only (bookPhotos.ts). Shown on the first chapter behind a quiet toggle; nothing when there is none here.
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { bookPhotoStore, deviceIndexedDB } from './bookPhotos';

	let { bookId }: { bookId: number } = $props();

	const session = useSession();
	let url = $state<string | null>(null);
	let open = $state(false);

	$effect(() => {
		const id = bookId;
		const user = session.user;
		let live = true;
		let made: string | null = null;
		url = null;
		open = false;
		if (user !== null) {
			void bookPhotoStore({ indexedDB: deviceIndexedDB(), user })
				.get(id)
				.then((photo) => {
					if (!live || !photo) return;
					made = URL.createObjectURL(photo);
					url = made;
				});
		}
		return () => {
			live = false;
			if (made) URL.revokeObjectURL(made);
		};
	});
</script>

{#if url}
	<div class="book-photo">
		<Button variant="plain" aria-expanded={open} onclick={() => (open = !open)}>
			{open ? t('reader.book.photo.hide') : t('reader.book.photo.show')}
		</Button>
		{#if open}
			<img src={url} alt={t('reader.book.photo.alt')} />
			<p class="note">{t('reader.book.photo.note')}</p>
		{/if}
	</div>
{/if}

<style>
	.book-photo {
		display: grid;
		justify-items: start;
		gap: var(--space-2);
		margin: 0 0 var(--space-4);
	}

	img {
		display: block;
		max-width: 100%;
		max-height: 60vh;
		border-radius: var(--radius);
	}

	.note {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
</style>
