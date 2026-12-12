<script lang="ts">
	// Friends: what you share and do together (#236; #364 FriendSharing board): the shared goals with each friend (a
	// line per goal, Propose a shared goal opening the SharedGoal sheet), who may nudge you (one switch per friend:
	// off mutes their nudges), what friends see (#236's four switches — the same setting as the profile's audiences:
	// a switch on keeps a wider audience, off is only me), and the ways to the profile's audience table and to the
	// people you blocked.
	import { errorText, loadErrorText } from '#lib/api/apiErrors.ts';
	import {
		endPairGoal,
		loadFriends,
		muteFriend,
		saveSharing,
		type Friend,
		type FriendsView,
		type Sharing,
		type SharingItem
	} from '#lib/api/friends.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { Button, LoadState, PageHead, ProgressRow, Row, Section, SwitchRow, resource } from '#lib/ui/index.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import SharedGoalSheet from './SharedGoalSheet.svelte';
	import { goalBar } from './view.ts';

	const view = resource<FriendsView>(() => loadFriends(), { empty: () => false });
	let busy = $state(false);
	let notice = $state('');
	let error = $state('');
	let proposing = $state(false);

	const ITEMS: { id: SharingItem; label: MessageKey }[] = [
		{ id: 'streak', label: 'profile.privacy.part.streak' },
		{ id: 'goal', label: 'profile.privacy.part.goal' },
		{ id: 'week', label: 'profile.privacy.part.week' },
		{ id: 'course', label: 'profile.privacy.part.course' }
	];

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

	function share(s: Sharing, item: SharingItem, on: boolean): Promise<void> {
		return act(() => saveSharing({ ...s, [item]: on }), t('friends.sharing.done'));
	}

	function goalLine(f: Friend): string {
		const g = f.goal!;
		if (!g.accepted)
			return g.proposedByMe
				? t('friends.goal.proposed', { minutes: g.minutes, name: f.username })
				: t('friends.goal.offer', { minutes: g.minutes, name: f.username });
		return t('friends.goal.progress', {
			minutes: g.minutes,
			me: g.me?.days ?? 0,
			name: f.username,
			friend: g.friend?.days ?? 0
		});
	}
</script>

<div class="sharing">
	<PageHead title={t('friends.sharing.heading')} back="/community?tab=friends" />
	<LoadState resource={view} errorText={loadErrorText}>
		{#snippet children(v)}
			<Section title={t('friends.goal.title')}>
				{#each v.friends.filter((f) => f.goal !== null) as f (f.userId)}
					{@const g = f.goal!}
					{#if g.accepted}
						{@const bar = goalBar(g)}
						<ProgressRow
							label={f.username}
							sub={goalLine(f)}
							value={bar.done}
							max={bar.of}
							valueText={t('friends.goal.days', { done: bar.done, of: bar.of })}
							href={`/people/${f.userId}`}
						>
							{#snippet lead()}<Avatar name={f.username} />{/snippet}
						</ProgressRow>
					{:else}
						<Row label={f.username} sub={goalLine(f)} href={`/people/${f.userId}`}>
							{#snippet lead()}<Avatar name={f.username} />{/snippet}
						</Row>
					{/if}
					<div class="end">
						<Button
							variant="plain"
							tone="muted"
							disabled={busy}
							aria-label={t('friends.goal.endNamed', { name: f.username })}
							onclick={() => act(() => endPairGoal(f.userId), t('friends.goal.ended'))}
						>
							{g.accepted ? t('friends.goal.end') : t('friends.goal.withdraw')}
						</Button>
					</div>
				{:else}
					<p class="quiet">{t('friends.goal.none')}</p>
				{/each}
				{#if v.friends.some((f) => f.goal === null)}
					<span>
						<Button icon="add" onclick={() => (proposing = true)}>{t('friends.goal.proposeOne')}</Button>
					</span>
				{/if}
			</Section>

			{#if v.friends.length > 0}
				<Section title={t('friends.nudges.title')}>
					<p class="quiet">{t('friends.nudges.rule')}</p>
					{#each v.friends as f (f.userId)}
						<SwitchRow
							label={t('friends.nudges.may', { name: f.username })}
							checked={!f.muted}
							disabled={busy}
							onchange={(on) =>
								void act(
									() => muteFriend(f.userId, !on),
									t(on ? 'friends.unmuted' : 'friends.muted', { name: f.username })
								)}
						/>
					{/each}
				</Section>
			{/if}

			<Section title={t('friends.sharing.see')}>
				{#each ITEMS as item (item.id)}
					<SwitchRow
						label={t(item.label)}
						checked={v.sharing[item.id]}
						disabled={busy}
						onchange={(on) => void share(v.sharing, item.id, on)}
					/>
				{/each}
				<p class="quiet">{t('friends.sharing.note')}</p>
				<Row label={t('friends.sharing.profile')} href="/profile/privacy" />
				<Row label={t('safety.blocked.title')} href="/settings?tab=privacy" />
			</Section>

			<p class="status" role="status">{notice}</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<SharedGoalSheet
				bind:open={proposing}
				friends={v.friends.filter((f) => f.goal === null)}
				onproposed={(names) => {
					notice = t('friends.goal.sent', { names: names.join(', ') });
					void view.reload();
				}}
			/>
		{/snippet}
	</LoadState>
</div>

<style>
	.sharing {
		display: grid;
		gap: var(--space-4);
	}
	.end {
		display: flex;
		justify-content: flex-end;
		border-bottom: 1px solid var(--hair);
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
