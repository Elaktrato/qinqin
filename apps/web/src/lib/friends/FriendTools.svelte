<script lang="ts">
	// A friend's tools on their profile (#364; #236, docs/contracts/friends/): the shared goal of the pair (propose,
	// accept, decline, withdraw, end, and both people's days as a bar) and muting their nudges. Loaded from the friends
	// list, so a friend out of reach shows nothing here.
	//
	// API: <FriendTools userId name />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { endPairGoal, loadFriends, muteFriend, setPairGoal, type Friend } from '#lib/api/friends.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, ProgressRow, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import SharedGoalSheet from './SharedGoalSheet.svelte';
	import { goalBar } from './view.ts';

	let { userId, name }: { userId: number; name: string } = $props();

	let friend = $state<Friend | null>(null);
	let proposing = $state(false);
	let busy = $state(false);
	let notice = $state('');
	let error = $state('');

	async function load(): Promise<void> {
		try {
			friend = (await loadFriends()).friends.find((f) => f.userId === userId) ?? null;
		} catch {
			friend = null;
		}
	}

	$effect(() => {
		void userId;
		void load();
	});

	async function act(run: () => Promise<unknown>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			await load();
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}

	async function accept(minutes: number): Promise<void> {
		await act(() => setPairGoal(userId, minutes), t('friends.goal.saved', { name }));
	}
</script>

{#if friend}
	{@const goal = friend.goal}
	<section class="tools" aria-labelledby="friend-goal">
		<SectionHeading id="friend-goal" text={t('friends.goal.title')} />
		{#if goal === null}
			<span>
				<Button
					icon="add"
					disabled={busy}
					aria-label={t('friends.goal.proposeNamed', { name })}
					onclick={() => (proposing = true)}
				>
					{t('friends.goal.proposeOne')}
				</Button>
			</span>
			<SharedGoalSheet
				bind:open={proposing}
				friends={[{ userId, username: name }]}
				chosen={[userId]}
				onproposed={() => {
					notice = t('friends.goal.saved', { name });
					void load();
				}}
			/>
		{:else if goal.accepted}
			{@const bar = goalBar(goal)}
			<ProgressRow
				label={t('friends.goal.barNamed', { name })}
				sub={t('friends.goal.progress', {
					minutes: goal.minutes,
					me: goal.me?.days ?? 0,
					name,
					friend: goal.friend?.days ?? 0
				})}
				value={bar.done}
				max={bar.of}
				valueText={t('friends.goal.days', { done: bar.done, of: bar.of })}
			/>
			<Button
				variant="plain"
				tone="muted"
				disabled={busy}
				onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}
			>
				{t('friends.goal.end')}
			</Button>
		{:else if goal.proposedByMe}
			<p>{t('friends.goal.proposed', { minutes: goal.minutes, name })}</p>
			<Button
				variant="plain"
				tone="muted"
				disabled={busy}
				onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}
			>
				{t('friends.goal.withdraw')}
			</Button>
		{:else}
			<p>{t('friends.goal.offer', { minutes: goal.minutes, name })}</p>
			<p class="quiet">{t('friends.goal.privacy')}</p>
			<div class="row">
				<Button disabled={busy} onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}>
					{t('friends.goal.decline')}
				</Button>
				<Button variant="filled" disabled={busy} onclick={() => accept(goal.minutes)}>
					{t('friends.goal.accept')}
				</Button>
			</div>
		{/if}

		<SwitchRow
			label={t('friends.nudges.may', { name })}
			checked={!friend.muted}
			disabled={busy}
			onchange={(on) =>
				void act(() => muteFriend(userId, !on), t(on ? 'friends.unmuted' : 'friends.muted', { name }))}
		/>
		<p class="status" role="status">{notice}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<style>
	.tools {
		display: grid;
		gap: var(--space-3);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.tools > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.tools p {
		margin: 0;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}
	.quiet,
	.status {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
