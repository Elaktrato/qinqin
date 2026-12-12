<script lang="ts">
	// The shared journal (#59, docs/contracts/journal-sharing/): the caller's unseen notices, the entries friends and
	// groups share with them, and the entries they share. Each opens /shared-journal/{id}.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		seeShareNotices,
		shareNotices,
		sharedJournal,
		type ListedShare,
		type ShareNotice
	} from '#lib/api/journalShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { Button, Face, PageHead, Row, SectionHeading, StateNote, Tabs } from '#lib/ui/index.ts';
	import { noticeLine } from './view';

	let withMe = $state<ListedShare[] | null>(null);
	let mine = $state<ListedShare[]>([]);
	let notices = $state<ShareNotice[]>([]);
	let error = $state('');
	let busy = $state(false);
	let tab = $state('withMe');

	async function load(): Promise<void> {
		try {
			const [list, n] = await Promise.all([sharedJournal(), shareNotices()]);
			withMe = list.withMe;
			mine = list.mine;
			notices = n;
			error = '';
		} catch (err) {
			error = errorText(err, t('journalShare.error.load'));
		}
	}

	async function seeAll(): Promise<void> {
		if (busy) return;
		busy = true;
		try {
			await seeShareNotices();
			notices = [];
		} catch (err) {
			error = errorText(err, t('journalShare.error.action'));
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<!-- #362 part 2 (SharedJournal board): the head, the new notices as rows with "Mark all as seen", then "Shared with
     you" and "You share" as underline tabs; each entry a row with its author's face, the title and "name · date ·
     comments". -->
{#snippet rows(list: ListedShare[], label: string)}
	{#if list.length === 0}
		<p class="muted">{t('journalShare.list.none')}</p>
	{:else}
		<ul class="list" aria-label={label}>
			{#each list as s (s.id)}
				<li>
					<Row
						label={s.title || formatDay(s.date)}
						sub={`${t('journalShare.list.meta', { name: s.owner.username, date: formatDay(s.date) })} · ${t('journalShare.list.comments', { count: s.comments })}`}
						href={`/shared-journal/${s.id}`}
					>
						{#snippet lead()}<Face name={s.owner.username} size="m" />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

<div class="page-body shared-journal">
	<PageHead title={t('journalShare.title')} />
	<p class="muted small">{t('journalShare.intro')}</p>
	{#if error}<StateNote kind="error" layout="inline" text={error} />{/if}

	{#if notices.length > 0}
		<section aria-labelledby="notices-heading">
			<SectionHeading id="notices-heading" text={t('journalShare.notices.heading')}>
				{#snippet actions()}<Button variant="plain" disabled={busy} onclick={seeAll}>
						{t('journalShare.notices.seen')}
					</Button>{/snippet}
			</SectionHeading>
			<ul class="list" aria-label={t('journalShare.notices.heading')}>
				{#each notices as n (n.id)}
					<li><Row label={noticeLine(n)} href={`/shared-journal/${n.shareId}`} /></li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if withMe !== null}
		{@const lists = { withMe, mine }}
		<Tabs
			label={t('journalShare.title')}
			tabs={[
				{ id: 'withMe', label: t('journalShare.list.withMe') },
				{ id: 'mine', label: t('journalShare.list.mine') }
			]}
			bind:selected={tab}
			scroll
		>
			{#snippet panel(id: string)}
				{#if id === 'mine'}
					{@render rows(lists.mine, t('journalShare.list.mine'))}
				{:else}
					{@render rows(lists.withMe, t('journalShare.list.withMe'))}
				{/if}
			{/snippet}
		</Tabs>
	{/if}
</div>

<style>
	.shared-journal {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	p {
		margin: 0;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-label);
	}
</style>
