<script lang="ts">
	// Add a friend (#364, FriendAdd board; #236): an exact user name or email (the answer is the same whether or not
	// anyone was reached, so the form is no list of users), and the people your groups already show you. A sent
	// request shows "Sent" in place.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { askFriend, loadCandidates } from '#lib/api/friends.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, PageHead, Row, SectionHeading, resource } from '#lib/ui/index.ts';

	const candidates = resource(() => loadCandidates());
	let name = $state('');
	let nameError = $state('');
	let busy = $state(false);
	let notice = $state('');
	let error = $state('');
	let sent = $state<Record<number, boolean>>({});

	async function ask(e: Event): Promise<void> {
		e.preventDefault();
		nameError = '';
		const typed = name.trim();
		if (typed === '') {
			nameError = t('friends.add.empty');
			return;
		}
		if (busy) return;
		busy = true;
		error = '';
		try {
			await askFriend({ name: typed });
			notice = t('friends.add.sent');
			name = '';
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}

	async function askCandidate(userId: number): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await askFriend({ userId });
			sent[userId] = true;
		} catch (err) {
			error = errorText(err, t('friends.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="add-friend">
	<PageHead title={t('friends.add.title')} back="/community?tab=friends" />
	<form class="ask" onsubmit={ask} novalidate>
		<Field
			label={t('friends.add.name')}
			hint={t('friends.add.hint')}
			error={nameError}
			bind:value={name}
			autocomplete="off"
			spellcheck="false"
			autocapitalize="off"
		/>
		<p class="quiet">{t('friends.add.privacy')}</p>
		<Button variant="primary" type="submit" wide {busy}>{t('friends.add.send')}</Button>
	</form>
	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if (candidates.value ?? []).length > 0}
		<section aria-labelledby="add-candidates">
			<SectionHeading id="add-candidates" text={t('friends.add.candidates')} />
			{#each candidates.value ?? [] as c (c.userId)}
				<Row label={c.username}>
					{#snippet lead()}<Avatar name={c.username} />{/snippet}
					{#snippet trail()}
						{#if sent[c.userId]}
							<span class="sent">{t('profile.action.sent')}</span>
						{:else}
							<Button
								variant="plain"
								disabled={busy}
								aria-label={t('friends.add.askNamed', { name: c.username })}
								onclick={() => askCandidate(c.userId)}
							>
								{t('friends.add.ask')}
							</Button>
						{/if}
					{/snippet}
				</Row>
			{/each}
		</section>
	{/if}
</div>

<style>
	.add-friend,
	.ask {
		display: grid;
		gap: var(--space-4);
	}
	.quiet,
	.status,
	.error,
	.sent {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet,
	.status,
	.sent {
		color: var(--readable-muted);
	}
	.status:empty {
		display: none;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
