<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	import { ariaKeys } from '#lib/shortcuts/labels.ts';
	import { useShortcuts } from '#lib/shortcuts/store.svelte.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { Button, SectionHeading } from '#lib/ui/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { tick } from 'svelte';
	import type { BookmarkList } from './bookmarkList.svelte';
	import { MAX_LABEL_RUNES, sortForPanel, type Bookmark } from './bookmarks';
	import { chapterTitle, parsePosition } from './position';

	// The side rail's Bookmarks tab, and the accessible path to the
	// bookmarks (the margin markers are only decoration): the add/remove
	// button for the place at the top of the screen, then every bookmark
	// with its label, chapter and date, to jump to, rename or delete.
	// Announcements and alerts live in BookView, outside the rail, so they
	// are heard also while the rail is collapsed or the drawer is closed.
	let {
		list,
		lang,
		titles,
		onjump,
		here,
		canToggle,
		failed,
		ontoggle
	}: {
		list: BookmarkList;
		/** The lang attribute of the book text (labels are snippets of it). */
		lang: string;
		/** Chapter titles known so far (chapters opened in this visit). */
		titles: Record<number, string>;
		onjump: (bookmark: Bookmark) => void;
		/** The bookmark at the top of the screen, if there is one. */
		here: Bookmark | null;
		/** The add/remove button can act now (a place is known, the list is ready, nothing saving). */
		canToggle: boolean;
		/** The list failed to load: the button (and `b`) retries. */
		failed: boolean;
		ontoggle: () => void;
	} = $props();

	let editingId = $state<number | null>(null);
	let draft = $state('');
	let confirmingId = $state<number | null>(null);

	const sorted = $derived(sortForPanel(list.items));
	const draftRunes = $derived(Array.from(draft.trim()).length);

	// Another book: no rename or delete confirmation carries over.
	$effect(() => {
		void list.bookId;
		editingId = null;
		confirmingId = null;
	});

	function chapterOf(b: Bookmark): string {
		const p = parsePosition(b.position);
		if (!p) return t('reader.bookmarks.unknownPlace');
		const number = t('reader.chapter', { n: p.chapter + 1 });
		const title = titles[p.chapter]?.trim();
		return title && title !== chapterTitle('', p.chapter) ? t('reader.chapterTitled', { number, title }) : number;
	}

	// "bookmark 猫", or "untitled bookmark in chapter 3" for an empty label.
	function actionName(b: Bookmark): string {
		if (b.label) return t('reader.bookmarks.actionName', { label: b.label });
		const p = parsePosition(b.position);
		return p
			? t('reader.bookmarks.actionUntitledChapter', { n: p.chapter + 1 })
			: t('reader.bookmarks.actionUntitled');
	}

	function dateOf(b: Bookmark): string {
		const d = new Date(b.createdAt);
		return Number.isNaN(d.getTime()) ? '' : formatDate(d);
	}

	async function startRename(b: Bookmark): Promise<void> {
		confirmingId = null;
		editingId = b.id;
		draft = b.label;
		await tick();
		document.getElementById(`bookmark-rename-${b.id}`)?.focus();
	}

	// Focus returns to the item: the action that was left, or (after a
	// save, while Rename/Delete are disabled until it lands) its label.
	async function focusAction(id: number, action: 'jump' | 'rename' | 'delete'): Promise<void> {
		await tick();
		const prefix = { jump: 'bookmark-jump', rename: 'bookmark-renamebtn', delete: 'bookmark-delete' }[action];
		document.getElementById(`${prefix}-${id}`)?.focus();
	}

	function saveRename(event: SubmitEvent, b: Bookmark): void {
		event.preventDefault();
		if (draftRunes > MAX_LABEL_RUNES) return;
		editingId = null;
		void list.rename(b.id, draft);
		void focusAction(b.id, 'jump');
	}

	function cancelRename(id: number): void {
		editingId = null;
		void focusAction(id, 'rename');
	}

	function renameKey(event: KeyboardEvent, id: number): void {
		if (event.key !== 'Escape' || isImeKey(event)) return;
		event.preventDefault();
		cancelRename(id);
	}

	async function askDelete(b: Bookmark): Promise<void> {
		editingId = null;
		confirmingId = b.id;
		await tick();
		document.getElementById(`bookmark-cancel-${b.id}`)?.focus();
	}

	function cancelDelete(id: number): void {
		confirmingId = null;
		void focusAction(id, 'delete');
	}

	// After a delete, focus goes to the next bookmark (else the previous
	// one, else the add button), never to the page top.
	async function confirmDelete(b: Bookmark): Promise<void> {
		const index = sorted.findIndex((x) => x.id === b.id);
		const neighbour = sorted[index + 1] ?? sorted[index - 1];
		confirmingId = null;
		void list.remove(b.id);
		await tick();
		const next = neighbour && document.getElementById(`bookmark-jump-${neighbour.id}`);
		(next || document.getElementById('bookmark-here'))?.focus({ preventScroll: true });
	}

	function confirmKey(event: KeyboardEvent, id: number): void {
		if (event.key !== 'Escape' || isImeKey(event)) return;
		event.preventDefault();
		cancelDelete(id);
	}
	// The bookmark key as the learner has it (#306).
	const shortcuts = useShortcuts();
</script>

<section class="bookmarks" aria-labelledby="bookmarks-heading">
	<SectionHeading
		id="bookmarks-heading"
		text={list.ready ? t('reader.bookmarks.titleCount', { count: list.items.length }) : t('reader.bookmarks.title')}
	/>

	<Button
		id="bookmark-here"
		variant="secondary"
		class={here !== null ? 'here remove' : 'here'}
		aria-disabled={!canToggle && !failed}
		aria-busy={list.saving || list.loading}
		aria-keyshortcuts={ariaKeys(shortcuts.keysOf('reader.bookmark'))}
		aria-describedby={failed ? 'bookmarks-load-error' : 'bookmark-here-hint'}
		onclick={ontoggle}
	>
		<svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true" focusable="false">
			<path
				d="M4 1.75h8a.75.75 0 0 1 .75.75v12l-4.75-3.2-4.75 3.2v-12A.75.75 0 0 1 4 1.75z"
				fill={here ? 'currentColor' : 'none'}
				stroke="currentColor"
				stroke-width="1.5"
				stroke-linejoin="round"
			/>
		</svg>
		{failed ? t('reader.bookmarks.loadAgain') : here ? t('reader.bookmarks.remove') : t('reader.bookmarks.addHere')}
	</Button>
	<p id="bookmark-here-hint" class="hint">
		{#if here}<Msg key="reader.bookmarks.hereHint">
				{#snippet kbd(text: string)}<kbd>{text}</kbd>{/snippet}
			</Msg>{:else}<Msg key="reader.bookmarks.addHint">
				{#snippet kbd(text: string)}<kbd>{text}</kbd>{/snippet}
			</Msg>{/if}
	</p>

	{#if failed}
		<p class="error" id="bookmarks-load-error">
			{list.loadError}
			<Button variant="plain" onclick={ontoggle}>{t('reader.highlights.retry')}</Button>
		</p>
	{/if}
	{#if list.error}<p class="error">{list.error}</p>{/if}

	<div class="body">
		{#if list.loading}
			<p>{t('reader.bookmarks.loading')}</p>
		{:else if list.loadError}
			<!-- The error and its Retry are shown next to the button above. -->
		{:else if sorted.length === 0}
			<p class="empty">{t('reader.bookmarks.empty')}</p>
		{:else}
			<ul>
				{#each sorted as b (b.id)}
					<li>
						{#if editingId === b.id}
							<form class="rename" onsubmit={(e) => saveRename(e, b)}>
								<label class="visually-hidden" for="bookmark-rename-{b.id}">
									{t('reader.bookmarks.name')}
								</label>
								<input
									id="bookmark-rename-{b.id}"
									{lang}
									bind:value={draft}
									onkeydown={(e) => renameKey(e, b.id)}
									aria-invalid={draftRunes > MAX_LABEL_RUNES}
									aria-describedby="bookmark-count-{b.id}"
								/>
								<span
									id="bookmark-count-{b.id}"
									class="count"
									class:over={draftRunes > MAX_LABEL_RUNES}
								>
									{draftRunes}/{MAX_LABEL_RUNES}
								</span>
								<Button type="submit" variant="plain" disabled={draftRunes > MAX_LABEL_RUNES}>
									{t('reader.bookmarks.save')}
								</Button>
								<Button variant="plain" tone="muted" onclick={() => cancelRename(b.id)}>
									{t('common.action.cancel')}
								</Button>
							</form>
						{:else}
							<button
								id="bookmark-jump-{b.id}"
								type="button"
								class="jump"
								onclick={() => onjump(b)}
								disabled={b.id < 0}
								aria-describedby="bookmark-meta-{b.id}"
							>
								<span class="label" lang={b.label ? lang : undefined}>
									{b.label || t('reader.bookmarks.untitled')}
								</span>
							</button>
							<span class="meta" id="bookmark-meta-{b.id}">
								{chapterOf(b)}{#if dateOf(b)}<span aria-hidden="true">{' · '}</span><span
										class="visually-hidden"
									>
										{`${t('reader.bookmarks.addedOn')} `}
									</span>{dateOf(b)}{/if}
							</span>
							{#if confirmingId === b.id}
								<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
								<span
									class="actions"
									role="group"
									aria-label={t('reader.highlights.confirmDelete', { name: actionName(b) })}
									onkeydown={(e) => confirmKey(e, b.id)}
								>
									{t('reader.bookmarks.deleteQuestion')}
									<Button variant="plain" tone="danger" onclick={() => confirmDelete(b)}>
										{t('reader.editor.yesDelete')}
									</Button>
									<Button
										id="bookmark-cancel-{b.id}"
										variant="plain"
										tone="muted"
										onclick={() => cancelDelete(b.id)}
									>
										{t('common.action.cancel')}
									</Button>
								</span>
							{:else}
								<span class="actions">
									<Button
										id="bookmark-renamebtn-{b.id}"
										variant="plain"
										onclick={() => startRename(b)}
										disabled={list.busy(b.id)}
										aria-label={t('reader.bookmarks.renameNamed', { name: actionName(b) })}
									>
										{t('reader.bookmarks.rename')}
									</Button>
									<Button
										id="bookmark-delete-{b.id}"
										variant="plain"
										tone="danger"
										onclick={() => askDelete(b)}
										disabled={list.busy(b.id)}
										aria-label={t('reader.highlights.deleteNamed', { name: actionName(b) })}
									>
										{t('reader.editor.delete')}
									</Button>
								</span>
							{/if}
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</section>

<style>
	.bookmarks :global(.here.remove svg) {
		color: var(--reading-accent);
	}

	.bookmarks :global(.here[aria-disabled='true']) {
		color: var(--readable-muted);
		cursor: default;
	}

	.hint {
		margin: 0.35rem 0 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.error {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
		align-items: center;
	}

	.body {
		margin-top: 0.75rem;
	}

	ul {
		list-style: none;
		padding: 0;
		margin: 0;
	}

	li {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
		align-items: baseline;
		padding: 0.5rem 0;
		border-bottom: 1px solid var(--hair);
	}

	.jump {
		flex: 1 1 100%;
		min-width: 0;
		min-height: 44px;
		text-align: start;
		background: none;
		border: none;
		padding: 0;
		font: inherit;
		color: inherit;
		cursor: pointer;
	}

	/* Two lines at most in the list; the full label stays the button's name. */
	.jump .label {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
		text-decoration: underline;
		text-decoration-color: var(--line);
		overflow-wrap: anywhere;
	}

	.jump:disabled {
		cursor: default;
		color: var(--readable-muted);
	}

	.meta {
		font-size: 0.85rem;
		color: var(--readable-muted);
	}

	.actions {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 0.4rem;
		align-items: center;
		margin-inline-start: auto;
	}

	.rename {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
		align-items: center;
		width: 100%;
	}

	.rename input {
		flex: 1 1 12rem;
		min-width: 0;
		min-height: 44px;
		font: inherit;
		border: 0;
		border-bottom: var(--outline-width) solid var(--line);
		background: transparent;
		color: var(--text);
	}

	/* The underline becomes the accent line while the field has focus (Field's cue). */
	.rename input:focus {
		outline: none;
	}
	.rename:focus-within input {
		border-bottom-color: var(--accent);
		box-shadow: 0 1px 0 0 var(--accent);
	}

	.count {
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.count.over {
		color: var(--readable-bad);
	}

	.empty {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
