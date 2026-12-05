<script lang="ts">
	// A group's activity feed (#335, docs/contracts/activity-feed/): the milestones members chose to share with this
	// group, newest first, with one reaction (👏) and Report / Block for the person; no comments. Below, "What I share":
	// the learner's own switches (all off until switched on) and a live preview of exactly what the group will see.
	// Shown only when the session may use the feed (#319 shareActivity, checked by the page).
	//
	// API: <GroupFeed groupId />
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		feedPreview,
		groupFeed,
		loadFeedSharing,
		reactToItem,
		saveFeedSharing,
		type FeedItem,
		type FeedKinds,
		type FeedSharing
	} from '#lib/api/activityFeed.ts';
	import { useApp } from '#lib/context/context.ts';
	import { getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatDay, languageName } from '#lib/i18n/format.ts';
	import PersonSafety from '#lib/safety/PersonSafety.svelte';
	import { Button, Section } from '#lib/ui/index.ts';
	import { FEED_KINDS, itemMessage, noKinds, visibleItems } from './feed';

	let { groupId }: { groupId: number } = $props();
	const app = useApp();
	const language = getLanguage();
	const me = $derived(app.auth.user?.id ?? null);

	let items = $state<FeedItem[]>([]);
	let preview = $state<FeedItem[]>([]);
	let sharing = $state<FeedSharing | null>(null);
	let kinds = $state<FeedKinds>(noKinds());
	let shareHere = $state(false);
	let loaded = $state(false);
	let error = $state('');
	let saveError = $state('');
	let notice = $state('');
	let busy = $state(false);

	async function load(): Promise<void> {
		try {
			const [feed, mine, own] = await Promise.all([groupFeed(groupId), loadFeedSharing(), feedPreview(groupId)]);
			items = feed;
			sharing = mine;
			preview = own;
			kinds = { ...mine.kinds };
			shareHere = mine.groups.includes(groupId);
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.feed.loadFailed'));
		} finally {
			loaded = true;
		}
	}
	$effect(() => {
		void groupId;
		void load();
	});

	const shown = $derived(visibleItems(preview, kinds));

	function text(item: FeedItem): string {
		const m = itemMessage(item, language);
		return t(m.key, m.args);
	}

	const kindLabel: Record<string, MessageKey> = {
		streak: 'groups.feed.kind.streak',
		unit: 'groups.feed.kind.unit',
		section: 'groups.feed.kind.section',
		level: 'groups.feed.kind.level',
		deck: 'groups.feed.kind.deck'
	};

	async function react(item: FeedItem): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			const r = await reactToItem(groupId, item, !item.reacted);
			items = items.map((it) => (it.id === item.id && it.userId === item.userId ? { ...it, ...r } : it));
		} catch (err) {
			error = errorText(err, t('groups.feed.reactFailed'));
		} finally {
			busy = false;
		}
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy || sharing === null) return;
		busy = true;
		saveError = '';
		notice = '';
		const others = sharing.groups.filter((g) => g !== groupId);
		try {
			sharing = await saveFeedSharing({ kinds: { ...kinds }, groups: shareHere ? [...others, groupId] : others });
			notice = t('groups.feed.mine.saved');
			items = await groupFeed(groupId);
		} catch (err) {
			saveError = errorText(err, t('groups.feed.mine.saveFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('groups.feed.title')} level={2}>
	<p class="muted">{t('groups.feed.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded && items.length === 0 && !error}
		<p class="muted">{t('groups.feed.none')}</p>
	{/if}
	{#if items.length > 0}
		<ul class="rows" aria-label={t('groups.feed.title')}>
			{#each items as item (`${item.userId}:${item.id}`)}
				<li>
					<p class="what">{text(item)}</p>
					<div class="actions">
						<span class="muted">{formatDay(item.day)} · {languageName(item.language)}</span>
						{#if item.userId === me}
							<span class="muted">{t('groups.feed.clap', { count: item.reactions })}</span>
						{:else}
							<Button
								aria-pressed={item.reacted}
								aria-label={t('groups.feed.clapNamed', { name: item.username, count: item.reactions })}
								disabled={busy}
								onclick={() => react(item)}>{t('groups.feed.clap', { count: item.reactions })}</Button
							>
							<PersonSafety userId={item.userId} name={item.username} {groupId} />
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	{/if}

	{#if sharing !== null}
		<Section title={t('groups.feed.mine.title')} level={3}>
			<form class="stack" onsubmit={save} aria-label={t('groups.feed.mine.title')}>
				<label class="check">
					<input type="checkbox" bind:checked={shareHere} />
					<span>{t('groups.feed.mine.group')}</span>
				</label>
				<fieldset>
					<legend>{t('groups.feed.mine.kinds')}</legend>
					{#each FEED_KINDS as kind (kind)}
						<label class="check">
							<input type="checkbox" bind:checked={kinds[kind]} />
							<span>{t(kindLabel[kind])}</span>
						</label>
					{/each}
					<p class="muted">{t('groups.feed.mine.kindsHint')}</p>
				</fieldset>
				<div class="actions">
					<Button type="submit" disabled={busy}>{t('groups.feed.mine.save')}</Button>
				</div>
				{#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
				<p class="notice" role="status">{notice}</p>
			</form>
			<h4>{t('groups.feed.preview.title')}</h4>
			{#if !shareHere}<p class="muted">{t('groups.feed.preview.off')}</p>{/if}
			{#if shown.length === 0}
				<p class="muted">{t('groups.feed.preview.none')}</p>
			{:else}
				<ul class="rows" aria-label={t('groups.feed.preview.title')}>
					{#each shown as item (item.id)}
						<li>
							<p class="what">{text(item)}</p>
							<span class="muted">{formatDay(item.day)} · {languageName(item.language)}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</Section>
	{/if}
</Section>

<style>
	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
		margin-bottom: var(--space-4);
	}
	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	legend {
		font-weight: var(--weight-strong);
		margin-bottom: var(--space-2);
	}
	.check {
		display: flex;
		gap: var(--space-2);
		align-items: flex-start;
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}
	.rows li {
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--hair);
	}
	.what {
		margin: 0 0 var(--space-1);
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
	}
	h4 {
		margin: var(--space-3) 0 var(--space-2);
	}
	.muted {
		color: var(--readable-muted);
	}
	.notice:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
