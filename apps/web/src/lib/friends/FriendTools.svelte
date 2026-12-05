<script lang="ts">
	// A friend's tools on their profile (#364; #236, docs/contracts/friends/): the shared goal of the pair (propose,
	// accept, decline, withdraw, end, and both people's days as a bar) and muting their nudges. Loaded from the friends
	// list, so a friend out of reach shows nothing here.
	//
	// API: <FriendTools userId name />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { endPairGoal, loadFriends, muteFriend, setPairGoal, type Friend } from '#lib/api/friends.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, SectionHeading, SwitchRow } from '#lib/ui/index.ts';
	import { goalBar, validMinutes } from './view.ts';

	let { userId, name }: { userId: number; name: string } = $props();

	let friend = $state<Friend | null>(null);
	let minutes = $state('20');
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

	async function propose(value: string): Promise<void> {
		const n = validMinutes(value);
		if (n === null) {
			error = t('friends.goal.invalid');
			return;
		}
		await act(() => setPairGoal(userId, n), t('friends.goal.saved', { name }));
	}
</script>

{#if friend}
	{@const goal = friend.goal}
	<section class="tools" aria-labelledby="friend-goal">
		<SectionHeading id="friend-goal" text={t('friends.goal.title')} />
		{#if goal === null}
			<form
				class="row"
				onsubmit={(e) => {
					e.preventDefault();
					void propose(minutes);
				}}
			>
				<Field label={t('friends.goal.minutes')} type="number" inputmode="numeric" min="5" max="240" bind:value={minutes} />
				<Button type="submit" disabled={busy} aria-label={t('friends.goal.proposeNamed', { name })}>{t('friends.goal.propose')}</Button>
			</form>
			<p class="quiet">{t('friends.goal.privacy')}</p>
		{:else if goal.accepted}
			{@const bar = goalBar(goal)}
			<p>{t('friends.goal.progress', { minutes: goal.minutes, me: goal.me?.days ?? 0, name, friend: goal.friend?.days ?? 0 })}</p>
			<progress max={bar.of} value={bar.done} aria-label={t('friends.goal.barNamed', { name })}></progress>
			<Button variant="plain" tone="muted" disabled={busy} onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}
				>{t('friends.goal.end')}</Button
			>
		{:else if goal.proposedByMe}
			<p>{t('friends.goal.proposed', { minutes: goal.minutes, name })}</p>
			<Button variant="plain" tone="muted" disabled={busy} onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}
				>{t('friends.goal.withdraw')}</Button
			>
		{:else}
			<p>{t('friends.goal.offer', { minutes: goal.minutes, name })}</p>
			<p class="quiet">{t('friends.goal.privacy')}</p>
			<div class="row">
				<Button disabled={busy} onclick={() => act(() => endPairGoal(userId), t('friends.goal.ended'))}>{t('friends.goal.decline')}</Button>
				<Button variant="filled" disabled={busy} onclick={() => propose(String(goal.minutes))}>{t('friends.goal.accept')}</Button>
			</div>
		{/if}

		<SwitchRow
			label={t('friends.muteNamed', { name })}
			checked={friend.muted}
			disabled={busy}
			onchange={(on) => void act(() => muteFriend(userId, on), t(on ? 'friends.muted' : 'friends.unmuted', { name }))}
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
	.tools p {
		margin: 0;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}
	progress {
		width: 100%;
		accent-color: var(--accent);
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
