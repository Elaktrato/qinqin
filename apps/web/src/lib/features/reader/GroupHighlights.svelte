<script lang="ts">
	// Group highlights in the reader's Highlights tab (#322, docs/contracts/library-sharing/): on a shared book whose
	// sharer allows them in one of the reader's groups, the highlights and notes others there chose to show, by
	// author, and the reader's own switch to show theirs (off by default). Nothing at all when the sharer has not
	// allowed them, when the book is not shared, or when the session may not share texts (#319 shareTexts).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadGroupHighlights, showMyHighlights, type AuthoredHighlight, type GroupHighlights } from '#lib/api/libraryShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { chapterTitle } from './position';

	let {
		bookId,
		lang,
		titles,
		onjump
	}: {
		bookId: number;
		/** The lang attribute of the book text. */
		lang: string;
		/** Chapter titles known so far. */
		titles: Record<number, string>;
		onjump: (h: AuthoredHighlight) => void;
	} = $props();
	const uid = $props.id();

	let view = $state<GroupHighlights | null>(null);
	let busy = $state(false);
	let error = $state('');

	onMount(() => {
		loadGroupHighlights(bookId)
			.then((v) => (view = v))
			.catch(() => {
				// Not shared, or no longer readable: the tab shows nothing of it.
				view = null;
			});
	});

	async function toggle(show: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			view = await showMyHighlights(bookId, show);
		} catch (err) {
			error = errorText(err, t('reader.shared.errorAction'));
		} finally {
			busy = false;
		}
	}
</script>

{#if view?.enabled}
	<section class="group-highlights" aria-labelledby="{uid}-title">
		<h3 id="{uid}-title">{t('reader.groupHighlights.title')}</h3>
		<label class="check"
			><input type="checkbox" checked={view.show} disabled={busy} onchange={(e) => void toggle(e.currentTarget.checked)} />
			<span>{t('reader.groupHighlights.show')}</span></label
		>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if view.highlights.length === 0}
			<p class="hint">{t('reader.groupHighlights.none')}</p>
		{:else}
			<ul>
				{#each view.highlights as h, i (i)}
					<li>
						<span class="where">{h.author.username} · {chapterTitle(titles[h.chapter] ?? '', h.chapter)}</span>
						<button type="button" class="text" {lang} aria-label={t('reader.groupHighlights.jump', { name: h.author.username })} onclick={() => onjump(h)}
							>{h.text}</button
						>
						{#if h.note}<p class="note">{h.note}</p>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

<style>
	.group-highlights {
		margin-top: var(--space-4);
		padding-top: var(--space-3);
		border-top: 1px solid var(--hair);
	}

	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
	}

	ul {
		list-style: none;
		padding: 0;
		margin: var(--space-2) 0 0;
		display: grid;
		gap: var(--space-2);
	}

	li {
		padding-inline-start: var(--space-2);
		border-inline-start: 1px solid var(--hair);
		overflow-wrap: anywhere;
	}

	.where,
	.hint {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.where {
		display: block;
	}

	.text {
		all: unset;
		cursor: pointer;
		text-decoration: underline;
	}

	.text:focus-visible {
		outline: 2px solid currentColor;
	}

	.note {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-s);
		white-space: pre-wrap;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
