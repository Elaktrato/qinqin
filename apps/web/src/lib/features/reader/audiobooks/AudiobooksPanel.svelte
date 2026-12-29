<script lang="ts">
	// The Audiobooks tab of the Sources page (docs/contracts/audiobooks/README.md): the LibriVox books of the
	// workspace language, each with its level, author, length, readers and chapters, and Listen (add to the library and
	// open: read aloud then plays the recording) or Open. The add itself is the Sources page's (onread).
	import { t } from '#lib/i18n/index.ts';
	import { audiobooks } from '#lib/api/library.ts';
	import type { Audiobook, Book } from '#lib/api/types.ts';
	import { Button, StateNote, Tag } from '#lib/ui/index.ts';
	import { apiErrorMessage } from '../errors';
	import { bookHref } from '../route';
	import { savedChapter } from '../position';
	import { minutesOf } from './shelf';

	let {
		language,
		books,
		busy,
		onread
	}: {
		/** The workspace language ('' when no workspace is chosen). */
		language: string;
		/** The workspace's books by shelf id: the book, or null when the server said it is there (409). */
		books: Record<string, Book | null>;
		/** The id of the book being added, or null. */
		busy: string | null;
		onread: (book: Audiobook) => void;
	} = $props();

	let shelf = $state<Audiobook[]>([]);
	let loading = $state(true);
	let error = $state('');
	let attempt = $state(0);

	$effect(() => {
		const lang = language;
		void attempt;
		shelf = [];
		error = '';
		if (!lang) {
			loading = false;
			return;
		}
		loading = true;
		let stale = false;
		audiobooks(lang).then(
			(found) => {
				if (stale) return;
				shelf = found;
				loading = false;
			},
			(err) => {
				if (stale) return;
				error = apiErrorMessage(err, 'list');
				loading = false;
			}
		);
		return () => {
			stale = true;
		};
	});
</script>

<section class="audiobooks" aria-labelledby="audiobooks-heading">
	<h2 id="audiobooks-heading" class="visually-hidden">{t('reader.audiobooks.title')}</h2>
	<p class="hint">{t('reader.audiobooks.intro')}</p>
	{#if !language}
		<p class="hint">{t('reader.sources.chooseWorkspace')}</p>
	{:else if loading}
		<p role="status" aria-live="polite">{t('reader.audiobooks.loading')}</p>
	{:else if error}
		<StateNote
			kind="error"
			layout="inline"
			text={error}
			action={{ label: t('reader.sources.retry'), onclick: () => attempt++ }}
		/>
	{:else if shelf.length === 0}
		<p class="hint">{t('reader.audiobooks.none')}</p>
	{:else}
		<ul class="books" data-testid="audiobooks">
			{#each shelf as item (item.id)}
				{@const book = books[item.id]}
				<li>
					<div class="info">
						<span class="title-line">
							<strong lang={item.language}>{item.title}</strong>
							<Tag>{item.level}</Tag>
						</span>
						<span class="meta">
							{item.author} · {t('reader.audiobooks.minutes', { count: minutesOf(item.durationMs) })} · {t(
								'reader.graded.chapters',
								{ count: item.chapters.length }
							)}
						</span>
						<span class="meta">{t('reader.audiobooks.readBy', { names: item.readers.join(', ') })}</span>
						<details>
							<summary>{t('reader.audiobooks.contents')}</summary>
							<ol class="chapters">
								{#each item.chapters as chapter, i (i)}
									<li>
										<span lang={item.language}>{chapter.title}</span>
										<span class="meta">
											{t('reader.audiobooks.minutes', { count: minutesOf(chapter.durationMs) })}
										</span>
									</li>
								{/each}
							</ol>
						</details>
					</div>
					{#if item.id in books}
						<span class="in-library">
							<span class="meta">{t('reader.sources.inLibrary')}</span>
							{#if book}<a href={bookHref(book.id, savedChapter(book.position, book.chapterCount))}>
									{t('reader.sources.open')}
								</a>{/if}
						</span>
					{:else}
						<Button variant="plain" disabled={busy !== null} onclick={() => onread(item)}>
							{busy === item.id ? t('reader.graded.adding') : t('reader.audiobooks.listen')}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
		<p class="hint credits">{t('reader.audiobooks.credits')}</p>
	{/if}
</section>

<style>
	.hint,
	.meta {
		color: var(--readable-muted);
	}

	.hint {
		margin: var(--space-2) 0;
		font-size: var(--font-size-label);
	}

	.books {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
	}

	.books > li {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-3);
		min-height: 3.875rem;
		padding-block: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.title-line {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
	}

	.title-line strong {
		font-size: var(--font-size-m);
		overflow-wrap: anywhere;
	}

	.meta {
		font-size: var(--font-size-xs);
	}

	summary {
		min-height: var(--hit);
		display: flex;
		align-items: center;
		font-size: var(--font-size-xs);
		color: var(--reading-accent);
		cursor: pointer;
	}

	.chapters {
		margin: 0 0 var(--space-2);
		padding-inline-start: var(--space-4);
	}

	.chapters li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-2);
		font-size: var(--font-size-label);
	}

	.in-library {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-end;
		gap: var(--space-1);
		flex: none;
	}

	.in-library a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}
</style>
