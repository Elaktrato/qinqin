<script lang="ts">
	// Friends (#236, docs/contracts/friends/): requests to the caller, their friends with what each shares, nudges, the
	// shared goal of a pair, asking someone (from the caller's groups or by exact user name or email), the requests
	// they sent, and what they share themselves (four switches, all off). The server computes every number; a request
	// answers alike whether or not it reached anyone.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		acceptRequest,
		askFriend,
		deleteRequest,
		endPairGoal,
		loadCandidates,
		loadFriends,
		muteFriend,
		nudgeFriend,
		removeFriend,
		saveSharing,
		setPairGoal,
		type Candidate,
		type Friend,
		type FriendsView,
		type NudgeKind,
		type SharingItem
	} from '#lib/api/friends.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import PersonSafety from '#lib/safety/PersonSafety.svelte';
	import { Button, Field, Section } from '#lib/ui/index.ts';
	import { goalBar, sharedLines, validMinutes } from './view';

	let view = $state<FriendsView | null>(null);
	let candidates = $state<Candidate[]>([]);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	let name = $state('');
	let nameError = $state('');
	let minutes = $state<Record<number, string>>({});

	const ITEMS: { item: SharingItem; label: MessageKey }[] = [
		{ item: 'streak', label: 'friends.sharing.streak' },
		{ item: 'goal', label: 'friends.sharing.goal' },
		{ item: 'week', label: 'friends.sharing.week' },
		{ item: 'course', label: 'friends.sharing.course' }
	];
	const NUDGES: { kind: NudgeKind; label: MessageKey }[] = [
		{ kind: 'keepGoing', label: 'friends.nudge.keepGoing' },
		{ kind: 'studyTogether', label: 'friends.nudge.studyTogether' }
	];

	async function load(): Promise<void> {
		try {
			const [v, c] = await Promise.all([loadFriends(), loadCandidates()]);
			view = v;
			candidates = c;
			error = '';
		} catch (err) {
			error = errorText(err, t('friends.error.load'));
		}
	}

	/** act runs one change, shows its notice, and reloads. */
	async function act(run: () => Promise<unknown>, done: string, reload = true): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			if (reload) await load();
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}

	async function toggle(item: SharingItem, on: boolean): Promise<void> {
		if (!view) return;
		const next = { ...view.sharing, [item]: on };
		await act(async () => {
			const saved = await saveSharing(next);
			if (view) view.sharing = saved;
		}, t('friends.sharing.saved'), false);
	}

	async function ask(e: Event): Promise<void> {
		e.preventDefault();
		nameError = '';
		const typed = name.trim();
		if (typed === '') {
			nameError = t('friends.add.empty');
			return;
		}
		await act(() => askFriend({ name: typed }), t('friends.add.sent'));
		if (error === '') name = '';
	}

	async function goal(f: Friend, value: string): Promise<void> {
		const n = validMinutes(value);
		if (n === null) {
			error = t('friends.goal.invalid');
			return;
		}
		await act(() => setPairGoal(f.userId, n), t('friends.goal.saved', { name: f.username }));
	}

	onMount(() => {
		void load();
	});
</script>

<div class="friends">
	<h1>{t('friends.title')}</h1>
	<p class="muted">{t('friends.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>

	{#if view && view.incoming.length > 0}
		<Section title={t('friends.requests.in')}>
			<ul class="list" aria-label={t('friends.requests.in')}>
				{#each view.incoming as r (r.id)}
					<li>
						<span class="name">{r.username}</span>
						<div class="actions">
							<Button variant="primary" disabled={busy} aria-label={t('friends.requests.acceptNamed', { name: r.username })}
								onclick={() => act(() => acceptRequest(r.id), t('friends.requests.accepted', { name: r.username }))}
								>{t('friends.requests.accept')}</Button
							>
							<Button disabled={busy} aria-label={t('friends.requests.declineNamed', { name: r.username })}
								onclick={() => act(() => deleteRequest(r.id), t('friends.requests.declined'))}>{t('friends.requests.decline')}</Button
							>
						</div>
					</li>
				{/each}
			</ul>
		</Section>
	{/if}

	<Section title={t('friends.list.title')}>
		{#if view && view.friends.length > 0}
			<ul class="list cards" aria-label={t('friends.list.title')}>
				{#each view.friends as f (f.userId)}
					{@const lines = sharedLines(f.shared)}
					<li class="friend">
						<h2 class="name">{f.username}</h2>
						{#if lines.length > 0}
							<ul class="shared">
								{#each lines as line, i (i)}<li>{line}</li>{/each}
							</ul>
						{:else}
							<p class="muted">{t('friends.list.nothingShared', { name: f.username })}</p>
						{/if}

						<div class="actions">
							{#each NUDGES as n (n.kind)}
								<Button disabled={busy} aria-label={t('friends.nudge.sendNamed', { name: f.username, nudge: t(n.label) })}
									onclick={() => act(() => nudgeFriend(f.userId, n.kind), t('friends.nudge.sent', { name: f.username }), false)}
									>{t(n.label)}</Button
								>
							{/each}
						</div>

						<div class="goal">
							{#if f.goal === null}
								<form class="row" onsubmit={(e) => { e.preventDefault(); void goal(f, minutes[f.userId] ?? '20'); }}>
									<Field label={t('friends.goal.minutes')} type="number" inputmode="numeric" min="5" max="240"
										value={minutes[f.userId] ?? '20'} oninput={(e) => (minutes[f.userId] = (e.currentTarget as HTMLInputElement).value)} />
									<Button type="submit" disabled={busy} aria-label={t('friends.goal.proposeNamed', { name: f.username })}>{t('friends.goal.propose')}</Button>
								</form>
								<p class="muted small">{t('friends.goal.privacy')}</p>
							{:else if f.goal.accepted}
								{@const bar = goalBar(f.goal)}
								<p>{t('friends.goal.progress', { minutes: f.goal.minutes, me: f.goal.me?.days ?? 0, name: f.username, friend: f.goal.friend?.days ?? 0 })}</p>
								<progress max={bar.of} value={bar.done} aria-label={t('friends.goal.barNamed', { name: f.username })}></progress>
								<Button disabled={busy} onclick={() => act(() => endPairGoal(f.userId), t('friends.goal.ended'))}>{t('friends.goal.end')}</Button>
							{:else if f.goal.proposedByMe}
								<p>{t('friends.goal.proposed', { minutes: f.goal.minutes, name: f.username })}</p>
								<Button disabled={busy} onclick={() => act(() => endPairGoal(f.userId), t('friends.goal.ended'))}>{t('friends.goal.withdraw')}</Button>
							{:else}
								<p>{t('friends.goal.offer', { minutes: f.goal.minutes, name: f.username })}</p>
								<p class="muted small">{t('friends.goal.privacy')}</p>
								<div class="actions">
									<Button variant="primary" disabled={busy} onclick={() => goal(f, String(f.goal?.minutes ?? ''))}>{t('friends.goal.accept')}</Button>
									<Button disabled={busy} onclick={() => act(() => endPairGoal(f.userId), t('friends.goal.ended'))}>{t('friends.goal.decline')}</Button>
								</div>
							{/if}
						</div>

						<div class="actions">
							<Button disabled={busy} aria-label={t(f.muted ? 'friends.unmuteNamed' : 'friends.muteNamed', { name: f.username })}
								onclick={() => act(() => muteFriend(f.userId, !f.muted), t(f.muted ? 'friends.unmuted' : 'friends.muted', { name: f.username }))}
								>{t(f.muted ? 'friends.unmute' : 'friends.mute')}</Button
							>
							<Button disabled={busy} aria-label={t('friends.removeNamed', { name: f.username })}
								onclick={() => act(() => removeFriend(f.userId), t('friends.removed', { name: f.username }))}>{t('friends.remove')}</Button
							>
							<PersonSafety userId={f.userId} name={f.username} />
						</div>
					</li>
				{/each}
			</ul>
		{:else if view}
			<p class="muted">{t('friends.list.none')}</p>
		{/if}
	</Section>

	<Section title={t('friends.add.title')}>
		<form class="stack" onsubmit={ask}>
			<Field label={t('friends.add.name')} hint={t('friends.add.hint')} error={nameError} bind:value={name} autocomplete="off"
				spellcheck="false" autocapitalize="off" />
			<p class="muted small">{t('friends.add.privacy')}</p>
			<Button type="submit" disabled={busy}>{t('friends.add.send')}</Button>
		</form>
		{#if candidates.length > 0}
			<h3>{t('friends.add.candidates')}</h3>
			<ul class="list" aria-label={t('friends.add.candidates')}>
				{#each candidates as c (c.userId)}
					<li>
						<span class="name">{c.username}</span>
						<Button disabled={busy} aria-label={t('friends.add.askNamed', { name: c.username })}
							onclick={() => act(() => askFriend({ userId: c.userId }), t('friends.add.sent'))}>{t('friends.add.ask')}</Button
						>
					</li>
				{/each}
			</ul>
		{/if}
		{#if view && view.outgoing.length > 0}
			<h3>{t('friends.requests.out')}</h3>
			<ul class="list" aria-label={t('friends.requests.out')}>
				{#each view.outgoing as r (r.id)}
					<li>
						<span class="name">{r.label}</span>
						<Button disabled={busy} aria-label={t('friends.requests.cancelNamed', { name: r.label })}
							onclick={() => act(() => deleteRequest(r.id), t('friends.requests.cancelled'))}>{t('friends.requests.cancel')}</Button
						>
					</li>
				{/each}
			</ul>
		{/if}
	</Section>

	{#if view}
		<Section title={t('friends.sharing.title')}>
			<p class="muted">{t('friends.sharing.hint')}</p>
			<div class="stack">
				{#each ITEMS as it (it.item)}
					<label class="check">
						<input type="checkbox" checked={view.sharing[it.item]} disabled={busy}
							onchange={(e) => toggle(it.item, (e.currentTarget as HTMLInputElement).checked)} />
						{t(it.label)}
					</label>
				{/each}
			</div>
		</Section>
	{/if}
</div>

<style>
	.friends {
		max-width: 40rem;
	}

	h1 {
		margin: 0 0 var(--space-2);
	}

	h2.name {
		font-size: inherit;
		margin: 0;
	}

	h3 {
		margin: var(--space-4) 0 var(--space-2);
		font-size: inherit;
	}

	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-3);
	}

	.list > li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		justify-content: space-between;
		align-items: center;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.list > li.friend {
		display: grid;
		justify-content: stretch;
		padding-block-end: var(--space-3);
		border-block-end: 1px solid var(--line);
	}

	.shared {
		margin: 0;
		padding-inline-start: var(--space-4);
	}

	.name {
		font-weight: var(--weight-strong);
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.actions,
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: end;
	}

	.goal {
		display: grid;
		gap: var(--space-2);
	}

	.goal p {
		margin: 0;
	}

	progress {
		width: 100%;
		max-width: 20rem;
	}

	.stack {
		display: grid;
		gap: var(--space-3);
		max-width: 26rem;
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-s);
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
