<script lang="ts">
	// A group's milestones (#335, docs/contracts/activity-feed/; #364 GroupFeed board): the milestones members chose to
	// share with this group, newest first, with one clap and the person's ⋯ menu; no comments. Two forms:
	//   `latest`   the newest three under "Milestones" on the group page (the empty note while there is none), with
	//              "All milestones" and "Your sharing", so every member, not only admins, reaches the sharing switches
	//   the page   underline tabs Feed and Your sharing: the kinds you share (all off until switched on, for every
	//              group you share with), whether this group gets them, and a preview of exactly what it sees
	// Shown only when the session may use the feed (#319 shareActivity, checked by the caller).
	//
	//   `start`    the page's first tab: 'feed' (default) or 'mine'
	//
	// API: <GroupFeed groupId latest? start? />
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		feedPreview,
		groupFeed,
		loadFeedSharing,
		reactToItem,
		saveFeedSharing,
		type FeedItem,
		type FeedKind,
		type FeedSharing
	} from '#lib/api/activityFeed.ts';
	import { useApp } from '#lib/context/context.ts';
	import { getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
	import { formatDay, languageName } from '#lib/i18n/format.ts';
	import { Button, CheckGrid, Row, Section, StateNote, SwitchRow, Tabs } from '#lib/ui/index.ts';
	import FeedRow from './FeedRow.svelte';
	import { FEED_KINDS, itemMessage, noKinds, visibleItems } from './feed';

	let {
		groupId,
		latest = false,
		start = 'feed'
	}: { groupId: number; latest?: boolean; start?: 'feed' | 'mine' } = $props();
	const app = useApp();
	const language = getLanguage();
	const me = $derived(app.auth.user?.id ?? null);

	let items = $state<FeedItem[]>([]);
	let preview = $state<FeedItem[]>([]);
	let sharing = $state<FeedSharing | null>(null);
	let kinds = $state<string[]>([]);
	let shareHere = $state(false);
	let loaded = $state(false);
	let error = $state('');
	let saveError = $state('');
	let notice = $state('');
	let busy = $state(false);
	// svelte-ignore state_referenced_locally (the first tab is read once, on mount)
	let tab = $state<string>(start);

	async function load(): Promise<void> {
		try {
			if (latest) {
				items = await groupFeed(groupId);
			} else {
				const [feed, mine, own] = await Promise.all([
					groupFeed(groupId),
					loadFeedSharing(),
					feedPreview(groupId)
				]);
				items = feed;
				sharing = mine;
				preview = own;
				kinds = FEED_KINDS.filter((k) => mine.kinds[k]);
				shareHere = mine.groups.includes(groupId);
			}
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

	const kindSet = $derived({ ...noKinds(), ...Object.fromEntries(kinds.map((k) => [k, true])) });
	const shown = $derived(visibleItems(preview, kindSet));
	const list = $derived(latest ? items.slice(0, 3) : items);

	function text(item: FeedItem): string {
		const m = itemMessage(item, language);
		return t(m.key, m.args);
	}

	const KIND_LABEL: Record<FeedKind, MessageKey> = {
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
			sharing = await saveFeedSharing({
				kinds: { ...kindSet },
				groups: shareHere ? [...others, groupId] : others
			});
			notice = t('groups.feed.mine.saved');
			items = await groupFeed(groupId);
		} catch (err) {
			saveError = errorText(err, t('groups.feed.mine.saveFailed'));
		} finally {
			busy = false;
		}
	}
</script>

{#snippet feed()}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#each list as item (`${item.userId}:${item.id}`)}
		<FeedRow {item} text={text(item)} {busy} {me} {groupId} onclap={() => void react(item)} />
	{/each}
{/snippet}

{#if latest}
	{#if loaded}
		<Section title={t('groups.feed.title')}>
			{#if list.length === 0 && !error}<p class="quiet">{t('groups.feed.none')}</p>{/if}
			{@render feed()}
			{#if list.length > 0}<Row label={t('groups.feed.seeAll')} href={`/groups/${groupId}/feed`} />{/if}
			<Row label={t('groups.feed.mine.title')} href={`/groups/${groupId}/feed?tab=mine`} />
		</Section>
	{/if}
{:else}
	<Tabs
		label={t('groups.feed.title')}
		tabs={[
			{ id: 'feed', label: t('groups.feed.tab.feed') },
			{ id: 'mine', label: t('groups.feed.mine.title') }
		]}
		bind:selected={tab}
	>
		{#snippet panel(which)}
			<div class="panel">
				{#if which === 'feed'}
					{#if loaded && items.length === 0 && !error}
						<StateNote
							kind="empty"
							layout="inline"
							title={t('groups.feed.none')}
							text={t('groups.feed.intro')}
						/>
					{:else}
						{@render feed()}
					{/if}
				{:else if sharing !== null}
					<form class="mine" onsubmit={save} aria-label={t('groups.feed.mine.title')}>
						<p class="quiet">{t('groups.feed.mine.kindsHint')}</p>
						<CheckGrid
							label={t('groups.feed.mine.kinds')}
							bind:values={kinds}
							columns={1}
							options={FEED_KINDS.map((k) => ({ value: k, label: t(KIND_LABEL[k]) }))}
						/>
						<SwitchRow label={t('groups.feed.mine.group')} bind:checked={shareHere} />
						{#if saveError}<p class="error" role="alert">{saveError}</p>{/if}
						<p class="status" role="status">{notice}</p>
						<Button type="submit" variant="primary" wide {busy}>{t('groups.feed.mine.save')}</Button>
					</form>
					<Section title={t('groups.feed.preview.title')}>
						{#if !shareHere}<p class="quiet">{t('groups.feed.preview.off')}</p>{/if}
						{#each shown as item (item.id)}
							<Row label={text(item)} sub={`${formatDay(item.day)} · ${languageName(item.language)}`} />
						{:else}
							<p class="quiet">{t('groups.feed.preview.none')}</p>
						{/each}
					</Section>
				{/if}
			</div>
		{/snippet}
	</Tabs>
{/if}

<style>
	.panel,
	.mine {
		display: grid;
		gap: var(--space-4);
	}
	.panel {
		padding-block-start: var(--space-3);
	}
	.quiet,
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
