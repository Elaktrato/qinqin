<script lang="ts">
	// Group highlights in the reader's Highlights tab (#322, docs/contracts/library-sharing/): on a shared book whose
	// sharer allows them in one of the reader's groups, the highlights and notes others there chose to show, by
	// author, and the reader's own switch to show theirs (off by default). Nothing at all when the sharer has not
	// allowed them, when the book is not shared, or when the session may not share texts (#319 shareTexts).
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		loadGroupHighlights,
		showMyHighlights,
		type AuthoredHighlight,
		type GroupHighlights
	} from '#lib/api/libraryShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Face, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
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

<!-- #362 part 2 (GroupHighlights board): the section heading, the reader's own switch, each highlight with its
     author's face, the quoted text (a button that jumps there) and "author · chapter" with the note. -->
{#if view?.enabled}
	{@const shown = view}
	<section class="group-highlights" aria-labelledby="{uid}-title">
		<SectionHeading id="{uid}-title" text={t('reader.groupHighlights.title')} level={3} />
		<SwitchRow
			label={t('reader.groupHighlights.show')}
			checked={shown.show}
			disabled={busy}
			onchange={(on) => void toggle(on)}
		/>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if shown.highlights.length === 0}
			<p class="hint">{t('reader.groupHighlights.none')}</p>
		{:else}
			<ul>
				{#each shown.highlights as h, i (i)}
					<li>
						<Face name={h.author.username} size="s" />
						<span class="body">
							<button
								type="button"
								class="text"
								{lang}
								aria-label={t('reader.groupHighlights.jump', { name: h.author.username })}
								onclick={() => onjump(h)}
							>
								“{h.text}”
							</button>
							<span class="where">
								{h.author.username} · {chapterTitle(titles[h.chapter] ?? '', h.chapter)}
							</span>
							{#if h.note}<span class="note">{h.note}</span>{/if}
						</span>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

<style>
	.group-highlights {
		margin-top: var(--space-5);
	}

	ul {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	li {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
		overflow-wrap: anywhere;
	}

	.body {
		display: grid;
		gap: var(--space-1);
		min-width: 0;
	}

	.where,
	.hint {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.text {
		all: unset;
		min-height: var(--hit);
		font-size: var(--font-size-m);
		cursor: pointer;
	}

	.text:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.note {
		font-size: var(--font-size-s);
		white-space: pre-wrap;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
