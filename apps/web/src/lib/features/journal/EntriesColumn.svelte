<script lang="ts">
	// The journal's entries column (#103; #362 JournalList board): Today's idea (the ideas on demand: an AI call only
	// when asked), Write today's entry (the view's primary on the list), Talk it through and From a photo of a page,
	// then the entries as dated rows (DateMark, the title, the status from the stored review and the length), the
	// count line and the settings. The list is the cached per-workspace store.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { onMount } from 'svelte';
	import { Button, DateMark, Icon, IconButton, Row, SectionHeading } from '#lib/ui/index.ts';
	import { photoObjectUrl } from './api';
	import { entryLabel } from './entryLabel';
	import { entryStatus, entryStatusLabel } from './entryStatus';
	import { journalEntriesFor } from './journalEntries.svelte';
	import { clearDraft, loadDraft } from './photoDraftStore';
	import { journalHref } from './route';
	import type { JournalEntry } from './types';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	let {
		workspaceId,
		language,
		currentId = null,
		primaryNew = true,
		onideas
	}: {
		workspaceId: number;
		workspaceName?: string;
		language: string;
		currentId?: string | null;
		primaryNew?: boolean;
		onideas: () => void;
	} = $props();

	const store = $derived(journalEntriesFor(session.caches.journalEntries, workspaceId));
	let resumable = $state(false);

	$effect(() => {
		void store.load();
	});

	// A saved photo draft is only offered while its photo still exists.
	async function checkDraft(): Promise<void> {
		const draft = loadDraft(workspaceId);
		if (!draft) return;
		try {
			URL.revokeObjectURL(await photoObjectUrl(draft.photoId));
			resumable = true;
		} catch {
			clearDraft();
		}
	}

	onMount(() => {
		void checkDraft();
	});

	/** "2 corrections · 42 characters": the status (when known) and the length. */
	function sub(entry: JournalEntry): string {
		const status = entryStatus(entry, store.reviews.get(entry.id));
		const chars = t('journal.list.chars', { count: [...entry.text].length });
		return status === null ? chars : `${entryStatusLabel(status)} · ${chars}`;
	}
</script>

<div class="column">
	<section class="idea" aria-labelledby="idea-heading">
		<SectionHeading id="idea-heading" text={t('journal.list.idea')} />
		<button type="button" class="ideas" onclick={onideas}>{t('journal.list.ideasToday')}</button>
		<Button variant={primaryNew ? 'primary' : 'secondary'} wide href={journalHref({ view: 'new' })}>{t('journal.list.write')}</Button>
	</section>

	<ul class="ways">
		<li>
			<Row label={t('journal.list.talk')} href={journalHref({ view: 'talk' })}>
				{#snippet lead()}<Icon name="community" />{/snippet}
			</Row>
		</li>
		<li>
			<Row label={t(resumable ? 'journal.list.resume' : 'journal.list.photo')} href={journalHref({ view: 'photo' })}>
				{#snippet lead()}<Icon name="camera" />{/snippet}
			</Row>
		</li>
	</ul>

	{#if store.loading && store.items.length === 0}
		<p role="status">{t('journal.list.loading')}</p>
	{:else if store.error}
		<p class="error" role="alert">{store.error}</p>
		<Button variant="secondary" onclick={() => store.load(true)}>{t('journal.list.retry')}</Button>
	{:else if store.items.length === 0}
		<p class="hint">{t('journal.list.empty')}</p>
	{:else}
		<ul class="entries" aria-label={t('journal.list.entries')}>
			{#each store.items as entry (entry.id)}
				<li>
					<Row
						label={entryLabel(entry)}
						lang={studyLang(language)}
						sub={sub(entry)}
						href={journalHref({ view: 'entry', id: entry.id })}
						current={currentId === entry.id}
						chevron={false}
					>
						{#snippet lead()}<DateMark day={entry.date} />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
		<p class="count">{t('journal.list.count', { count: store.items.length })}</p>
	{/if}

	<div class="foot">
		<IconButton href={journalHref({ view: 'settings' })} icon="settings" label={t('journal.list.settings')} />
	</div>
</div>

<style>
	.column {
		display: grid;
		gap: var(--space-4);
		align-content: start;
		min-width: 0;
	}
	.idea {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.idea > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.ways,
	.entries {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.ways :global(.lead) {
		color: var(--reading-accent);
	}
	.hint,
	.error,
	.count {
		margin: 0;
		color: var(--readable-muted);
	}
	.count {
		font-size: var(--font-size-label);
	}
	.error {
		color: var(--readable-bad);
	}
	.ideas {
		justify-self: start;
		min-height: var(--hit);
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--reading-accent);
		font: inherit;
		font-weight: var(--weight-strong);
		cursor: pointer;
	}
	.ideas:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.foot {
		display: flex;
		justify-content: flex-end;
	}
</style>
