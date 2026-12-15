<script lang="ts">
	// Community · Friends (#364, CommunityFriends board; #236, docs/contracts/friends/): requests to you with Accept and
	// Not now in place, your friends (each opens their profile, with the first thing they share as the sub line), the
	// requests you sent, Add a friend, and what friends see (the privacy table, #364). Nudging, the shared goal and
	// muting are on a friend's profile.
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import { acceptRequest, deleteRequest, loadFriends, type FriendsView } from '#lib/api/friends.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Icon, LoadState, Row, SectionHeading, resource } from '#lib/ui/index.ts';
	import { sharedLines } from './view.ts';

	const view = resource(() => loadFriends(), { empty: () => false });
	let busy = $state(false);
	let notice = $state('');
	let error = $state('');

	async function act(run: () => Promise<unknown>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			await view.reload();
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}

	function firstLine(f: FriendsView['friends'][number]): string {
		return sharedLines(f.shared)[0] ?? t('friends.list.nothingShared', { name: f.username });
	}
</script>

<div class="friends-tab">
	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<LoadState resource={view} layout="inline" errorText={loadErrorText}>
		{#snippet children(v)}
			{#if v.incoming.length > 0}
				<section aria-labelledby="friends-in">
					<SectionHeading id="friends-in" text={t('friends.requests.in')} />
					{#each v.incoming as r (r.id)}
						<Row label={r.username} sub={t('friends.requests.wants')} href={`/people/${r.userId}`}>
							{#snippet lead()}<Avatar name={r.username} />{/snippet}
						</Row>
						<div class="answer">
							<Button
								variant="plain"
								tone="muted"
								disabled={busy}
								aria-label={t('friends.requests.declineNamed', { name: r.username })}
								onclick={() => act(() => deleteRequest(r.id), t('friends.requests.declined'))}
							>
								{t('friends.requests.notNow')}
							</Button>
							<Button
								variant="filled"
								disabled={busy}
								aria-label={t('friends.requests.acceptNamed', { name: r.username })}
								onclick={() =>
									act(
										() => acceptRequest(r.id),
										t('friends.requests.accepted', { name: r.username })
									)}
							>
								{t('friends.requests.accept')}
							</Button>
						</div>
					{/each}
				</section>
			{/if}

			<section aria-labelledby="friends-list">
				<SectionHeading id="friends-list" text={t('friends.list.title')} />
				{#each v.friends as f (f.userId)}
					<Row label={f.username} sub={firstLine(f)} href={`/people/${f.userId}`}>
						{#snippet lead()}<Avatar name={f.username} />{/snippet}
					</Row>
				{:else}
					<p class="quiet">{t('friends.list.none')}</p>
				{/each}
				<Row label={t('friends.add.title')} href="/community/add-friend">
					{#snippet lead()}<span class="add-mark"><Icon name="add" /></span>{/snippet}
				</Row>
			</section>

			{#if v.outgoing.length > 0}
				<section aria-labelledby="friends-out">
					<SectionHeading id="friends-out" text={t('friends.requests.out')} />
					{#each v.outgoing as r (r.id)}
						<Row label={r.label} sub={t('friends.requests.waiting')}>
							{#snippet trail()}
								<Button
									variant="plain"
									disabled={busy}
									aria-label={t('friends.requests.cancelNamed', { name: r.label })}
									onclick={() => act(() => deleteRequest(r.id), t('friends.requests.cancelled'))}
								>
									{t('friends.requests.cancel')}
								</Button>
							{/snippet}
						</Row>
					{/each}
				</section>
			{/if}

			<p class="quiet">{t('friends.sharing.note')}</p>
			<Button variant="plain" href="/community/sharing">{t('friends.sharing.change')}</Button>
		{/snippet}
	</LoadState>
</div>

<style>
	.friends-tab {
		display: grid;
		gap: var(--space-4);
		justify-items: stretch;
	}
	.answer {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
		padding-block: var(--space-2);
		border-block-end: 1px solid var(--hair);
	}
	.add-mark {
		display: inline-grid;
		place-items: center;
		inline-size: 2rem;
		block-size: 2rem;
		border-radius: 50%;
		background: var(--raised);
		color: var(--reading-accent);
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
