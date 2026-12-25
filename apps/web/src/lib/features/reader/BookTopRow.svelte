<script lang="ts">
	// The reader's top row (#418, from BookView): back to Read, the book's title, then the bookmark of the place at
	// the top of the screen, read aloud, listen first, and on a phone the contents (bookmarks, highlights, words) and display sheets.
	import { t } from '#lib/i18n/index.ts';
	import { IconButton } from '#lib/ui/index.ts';
	import { LIBRARY_HREF } from './route';
	import type { BookReader } from './bookReader.svelte';

	let { reader }: { reader: BookReader } = $props();
</script>

<!-- The one button for the rail below 1000px: in the row above the text. -->
{#snippet railButton(bind: (el: HTMLElement | undefined) => void)}
	{#if reader.book && reader.rail.mode === 'sheet'}
		<span class="rail-button">
			<IconButton
				label={reader.railAlert
					? `${t('reader.rail.marks')} ${t('reader.rail.attention')}`
					: t('reader.rail.marks')}
				icon="contents"
				placement="below-end"
				aria-haspopup="dialog"
				aria-expanded={reader.rail.drawerOpen}
				aria-controls="reader-rail-sheet"
				bind:element={() => undefined, bind}
				onclick={() => {
					if (reader.activeTab === 'display') reader.rail.selectTab('contents');
					reader.rail.drawerOpen = true;
				}}
			/>
			{#if reader.railAlert}<span class="dot" aria-hidden="true"></span>{/if}
		</span>
	{/if}
{/snippet}

<div class="top-row">
	<IconButton href={LIBRARY_HREF} label={t('reader.sources.back')} icon="back" />
	{#if reader.book}<h1 class="book-title" lang={reader.book.language}>{reader.book.title}</h1>{:else}<span
			class="book-title"
		></span>{/if}
	<span class="top-actions">
		{#if reader.book && reader.content}
			<IconButton
				label={reader.hereBookmark ? t('reader.bookmarks.remove') : t('reader.bookmarks.addHere')}
				icon="bookmark"
				pressed={reader.hereBookmark !== null}
				disabled={!reader.canToggle && !reader.bookmarksFailed}
				placement="below-end"
				onclick={reader.toggleBookmark}
			/>
		{/if}
		{#if reader.aloud.canReadAloud && !reader.aloud.player.open}
			<IconButton
				label={t('reader.aloud.start')}
				icon="sound"
				placement="below-end"
				bind:element={reader.aloud.button}
				onclick={() => reader.aloud.start(reader.aloud.selectionNow())}
			/>
			<!-- Listen first (stories read aloud): the chapter read from its start with its text hidden. Left out of a
			     narrow phone's row, which holds four icons beside the title; there Hide the text in the read-aloud bar does it. -->
			<span class="listen-button">
				<IconButton
					label={t('reader.listen.start')}
					icon="eye-off"
					placement="below-end"
					onclick={() => reader.aloud.listen()}
				/>
			</span>
		{/if}
		<span class="page-rail-button">{@render railButton((el) => (reader.rail.pageButton = el))}</span>
		{#if reader.book && reader.rail.mode === 'sheet' && reader.hasDisplay}
			<IconButton
				label={t('reader.rail.display')}
				icon="display"
				placement="below-end"
				aria-haspopup="dialog"
				onclick={() => {
					reader.rail.selectTab('display');
					reader.rail.drawerOpen = true;
				}}
			/>
		{/if}
	</span>
</div>

<style>
	/* The top row (Reader board): 44px icon buttons around the title, which takes the room left and is cut with an
	   ellipsis; on a narrow phone at a large interface size the actions wrap to a line of their own. */
	.top-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		margin-bottom: var(--space-2);
	}

	.book-title {
		/* One line with the icons on a phone (back, a short title, four icons); a large interface wraps the icons. */
		flex: 1 1 5rem;
		min-width: 0;
		margin: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}

	.top-actions {
		display: inline-flex;
		flex: none;
		justify-content: flex-end;
		align-items: center;
		margin-inline-start: auto;
		color: var(--readable-muted);
	}

	.listen-button {
		display: inline-flex;
	}

	@media (max-width: 399.98px) {
		.listen-button {
			display: none;
		}
	}

	.rail-button {
		position: relative;
		display: inline-flex;
	}

	.dot {
		position: absolute;
		top: 0.2rem;
		inset-inline-end: 0.2rem;
		width: 0.5rem;
		height: 0.5rem;
		border-radius: 50%;
		background: var(--bad);
		/* A --panel ring keeps the dot apart from the icon under it. */
		outline: 2px solid var(--panel);
		pointer-events: none;
	}

	@media (forced-colors: active) {
		.dot {
			background: Highlight;
		}
	}
</style>
