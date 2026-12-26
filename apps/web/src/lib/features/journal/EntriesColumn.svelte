<script lang="ts">
	// The journal's entries column (#103; #362 JournalList board): Ideas for today (on the phone only: it opens the
	// ideas sheet; from 45rem on the ideas are the margin beside this column, so a second way there only repeated
	// them), Write today's entry (the view's primary on the list), Talk it through (with AI, or while there are
	// conversations from before) and From a photo of a page, then the entries as dated rows (DateMark, the title, the
	// status from the stored review and the length), the count line and the settings. The list is the cached
	// per-workspace store.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { onMount } from 'svelte';
	import { Button, DateMark, Icon, IconButton, Row } from '#lib/ui/index.ts';
	import { photoObjectUrl } from './api';
	import { entryLabel } from './entryLabel';
	import { entryStatus, entryStatusLabel } from './entryStatus';
	import { journalEntriesFor } from './journalEntries.svelte';
	import { clearDraft, loadDraft } from './photoDraftStore';
	import { journalHref } from './route';
	import type { JournalEntry } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { listConversations } from './conversation/conversations';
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
		/** Opens the ideas sheet; without it (beside an open entry) the column offers no ideas link. */
		onideas?: () => void;
	} = $props();

	const store = $derived(journalEntriesFor(session.caches.journalEntries, workspaceId));
	let resumable = $state(false);

	$effect(() => {
		void store.load();
	});

	// Without an AI key the conversations started before stay reachable: Talk lists them. Asked only once the status
	// says no AI (with AI the row shows anyway; with the switch off the Talk page is switched off).
	let pastTalks = $state(false);
	$effect(() => {
		if (!aiOn(session.features.list) || !session.ai.unavailable) return;
		const ws = workspaceId;
		let live = true;
		listConversations(ws).then(
			(found) => {
				if (live) pastTalks = found.length > 0;
			},
			() => undefined
		);
		return () => {
			live = false;
		};
	});
	const talkRow = $derived(aiReady(session) || (aiOn(session.features.list) && pastTalks));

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
	<div class="idea">
		{#if onideas}
			<button type="button" class="ideas" onclick={onideas}>{t('journal.list.ideasToday')}</button>
		{/if}
		<Button variant={primaryNew ? 'primary' : 'secondary'} wide href={journalHref({ view: 'new' })}>
			{t('journal.list.write')}
		</Button>
	</div>

	<ul class="ways">
		<!-- Talking it through is the AI partner's: offered with AI (the switch on and a key), and without a key while
		     conversations started before are there to read. -->
		{#if talkRow}
			<li>
				<Row label={t('journal.list.talk')} href={journalHref({ view: 'talk' })}>
					{#snippet lead()}<Icon name="community" />{/snippet}
				</Row>
			</li>
		{/if}
		<li>
			<Row
				label={t(resumable ? 'journal.list.resume' : 'journal.list.photo')}
				href={journalHref({ view: 'photo' })}
			>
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
	/* The desktop frame (#99, frame/breakpoint.ts: 720px = 45rem) shows the ideas in the margin beside the list. */
	@media (min-width: 45rem) {
		.ideas {
			display: none;
		}
	}
	.foot {
		display: flex;
		justify-content: flex-end;
	}
</style>
