<script lang="ts">
	// The notification inbox (#365, Notifications board; docs/contracts/notifications/): what happened to you, newest
	// first under Today, This week and Earlier — a face or an icon, the line, when, and an accent dot while unread.
	// Opening an item marks it read; a friend request still open is answered in place (Accept, Not now). Mark all
	// read at the top; "Choose what you're told about" at the bottom opens Settings → Notifications.
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { acceptRequest, deleteRequest } from '#lib/api/friends.ts';
	import { loadInbox, markRead, type Inbox, type NotificationItem } from '#lib/api/notifications.ts';
	import { useSession } from '#lib/context/context.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { formatRelativeFrom } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Icon, LoadState, PageHead, Row, SectionHeading, resource } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';
	import { groupItems, itemHref, itemText } from './view.ts';

	const session = useSession();
	const inbox = resource(
		async () => {
			const answer = await loadInbox();
			session.inbox.set(answer.unread);
			return answer;
		},
		{ empty: (v: Inbox) => v.items.length === 0 }
	);
	let busy = $state(false);
	let notice = $state('');
	let error = $state('');

	const ICONS: Partial<Record<NotificationItem['kind'], IconName>> = {
		upvote: 'arrow-up',
		challenge: 'milestone',
		announcement: 'bell',
		correctionAccepted: 'check'
	};

	function setRead(ids: number[] | 'all'): void {
		inbox.update((v) => {
			const items = v.items.map((it) => (ids === 'all' || ids.includes(it.id) ? { ...it, read: true } : it));
			const unread =
				ids === 'all'
					? 0
					: Math.max(0, v.unread - v.items.filter((it) => !it.read && ids.includes(it.id)).length);
			session.inbox.set(unread);
			return { items, unread };
		});
	}

	function open(it: NotificationItem): void {
		if (it.read) return;
		setRead([it.id]);
		void markRead([it.id]).catch(() => undefined);
	}

	async function readAll(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await markRead('all');
			setRead('all');
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}

	async function answer(it: NotificationItem, accept: boolean): Promise<void> {
		if (busy || it.request === null) return;
		const name = it.actor?.username ?? '';
		const id = it.request.id;
		busy = true;
		error = '';
		try {
			await (accept ? acceptRequest(id) : deleteRequest(id));
			notice = accept ? t('friends.requests.accepted', { name }) : t('friends.requests.declined');
			inbox.update((v) => ({
				...v,
				items: v.items.map((x) => (x.id === it.id ? { ...x, request: null, read: true } : x))
			}));
			void markRead([it.id]).catch(() => undefined);
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="inbox">
	<PageHead title={t('nav.bell')}>
		{#snippet actions()}
			{#if (inbox.value?.unread ?? 0) > 0}
				<Button variant="plain" disabled={busy} onclick={readAll}>{t('inbox.markAll')}</Button>
			{/if}
		{/snippet}
	</PageHead>
	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<LoadState
		resource={inbox}
		errorText={loadErrorText}
		empty={{ title: t('inbox.empty.title'), text: t('inbox.empty.text') }}
	>
		{#snippet children(v)}
			{#each groupItems(v.items) as group (group.id)}
				<section aria-labelledby="inbox-{group.id}">
					<SectionHeading id="inbox-{group.id}" text={group.label} />
					{#each group.items as it (it.id)}
						<div class="item">
							<Row
								label={itemText(it)}
								sub={formatRelativeFrom(it.at)}
								href={itemHref(it)}
								chevron={false}
								onclick={() => open(it)}
							>
								{#snippet lead()}
									{#if it.actor}
										<Avatar name={it.actor.username} />
									{:else}
										<span class="mark"><Icon name={ICONS[it.kind] ?? 'bell'} /></span>
									{/if}
								{/snippet}
								{#snippet trail()}
									{#if !it.read}<span class="dot" role="img" aria-label={t('inbox.unread')}
										></span>{/if}
								{/snippet}
							</Row>
							{#if it.kind === 'friendRequest' && it.request}
								{@const name = it.actor?.username ?? ''}
								<div class="answer">
									<Button
										variant="plain"
										tone="muted"
										disabled={busy}
										aria-label={t('friends.requests.declineNamed', { name })}
										onclick={() => answer(it, false)}
									>
										{t('friends.requests.notNow')}
									</Button>
									<Button
										variant="filled"
										disabled={busy}
										aria-label={t('friends.requests.acceptNamed', { name })}
										onclick={() => answer(it, true)}
									>
										{t('friends.requests.accept')}
									</Button>
								</div>
							{/if}
						</div>
					{/each}
				</section>
			{/each}
		{/snippet}
	</LoadState>

	<Button variant="plain" href="/settings?tab=notifications">{t('inbox.settings')}</Button>
</div>

<style>
	.inbox {
		display: grid;
		gap: var(--space-4);
	}
	.mark {
		display: inline-grid;
		place-items: center;
		inline-size: 2rem;
		block-size: 2rem;
		border-radius: 50%;
		background: var(--raised);
		color: var(--reading-accent);
	}
	.dot {
		display: inline-block;
		inline-size: 0.625rem;
		block-size: 0.625rem;
		border-radius: 50%;
		background: var(--accent);
	}
	.answer {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
		padding-block: var(--space-2);
	}
	.status,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.status {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
	@media (forced-colors: active) {
		.dot {
			background: Highlight;
		}
	}
</style>
