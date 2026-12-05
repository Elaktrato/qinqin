<script lang="ts">
	// The shared journal (#59, docs/contracts/journal-sharing/): the caller's unseen notices, the entries friends and
	// groups share with them, and the entries they share. Each opens /shared-journal/{id}.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { seeShareNotices, shareNotices, sharedJournal, type ListedShare, type ShareNotice } from '#lib/api/journalShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { Button, Section } from '#lib/ui/index.ts';
	import { noticeLine } from './view';

	let withMe = $state<ListedShare[] | null>(null);
	let mine = $state<ListedShare[]>([]);
	let notices = $state<ShareNotice[]>([]);
	let error = $state('');
	let busy = $state(false);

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

{#snippet rows(list: ListedShare[], label: string)}
	{#if list.length === 0}
		<p class="muted">{t('journalShare.list.none')}</p>
	{:else}
		<ul class="list" aria-label={label}>
			{#each list as s (s.id)}
				<li>
					<a class="title" href={`/shared-journal/${s.id}`}>{s.title || formatDay(s.date)}</a>
					<span class="muted small">{t('journalShare.list.meta', { name: s.owner.username, date: formatDay(s.date) })} · {t('journalShare.list.comments', { count: s.comments })}</span>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

<div class="shared-journal">
	<h1>{t('journalShare.title')}</h1>
	<p class="muted">{t('journalShare.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if notices.length > 0}
		<Section title={t('journalShare.notices.heading')}>
			<ul class="list" aria-label={t('journalShare.notices.heading')}>
				{#each notices as n (n.id)}
					<li><a href={`/shared-journal/${n.shareId}`}>{noticeLine(n)}</a></li>
				{/each}
			</ul>
			<Button disabled={busy} onclick={seeAll}>{t('journalShare.notices.seen')}</Button>
		</Section>
	{/if}

	{#if withMe !== null}
		<Section title={t('journalShare.list.withMe')}>
			{@render rows(withMe, t('journalShare.list.withMe'))}
		</Section>
		<Section title={t('journalShare.list.mine')}>
			{@render rows(mine, t('journalShare.list.mine'))}
		</Section>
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
		display: grid;
		gap: var(--space-2);
	}

	.list li {
		display: grid;
		gap: var(--space-1);
		padding-block: var(--space-2);
		border-block-end: 1px solid var(--line);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.title {
		font-weight: var(--weight-strong);
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-s);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
