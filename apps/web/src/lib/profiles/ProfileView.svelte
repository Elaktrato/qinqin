<script lang="ts">
	// A profile page (#364, ProfileMe and Profile boards; docs/contracts/profiles/): the head with the face, the shown
	// name and the handle line, the languages and the about text, the two actions, the big numbers (streak, days this
	// week), today's goal and the course, the groups, and a quiet note. Only what the server answered shows: a part the
	// person keeps from this viewer arrives empty and leaves no gap. Your own page has the Settings gear, Edit profile
	// and What others see; another person's has their relation's actions and the ⋯ menu (Remove friend, Block, Report).
	// A preview (`preview`) is your own page as someone else sees it: no actions.
	//
	// API: <ProfileView profile back preview? onchange? />
	//   onchange  after an action that changes the relation (accept, remove, block): the page reloads the profile
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { acceptRequest, askFriend, deleteRequest, nudgeFriend, removeFriend } from '#lib/api/friends.ts';
	import type { ProfileView } from '#lib/api/profiles.ts';
	import Avatar from '#lib/frame/Avatar.svelte';
	import FriendTools from '#lib/friends/FriendTools.svelte';
	import { t } from '#lib/i18n/index.ts';
	import BlockDialog from '#lib/safety/BlockDialog.svelte';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { formatRating } from '#lib/features/flashcards/shared/feedback.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Button, IconButton, Menu, MenuItem, PageHead, Row, SectionHeading, Stat } from '#lib/ui/index.ts';
	import { displayName, handleLine, languagesLine, personAction, profileLines, profileStats } from './view.ts';

	let {
		profile,
		back,
		preview = false,
		onchange
	}: { profile: ProfileView; back: string; preview?: boolean; onchange?: () => void } = $props();

	const name = $derived(displayName(profile));
	const action = $derived(preview ? 'none' : personAction(profile));
	const stats = $derived(profileStats(profile.shared));
	const lines = $derived(profileLines(profile.shared));
	const languages = $derived(languagesLine(profile));
	const items = $derived(profile.sharedItems);
	const self = $derived(profile.relation === 'self' && !preview);

	let busy = $state(false);
	let cheered = $state(false);
	let sent = $state(false);
	let notice = $state('');
	let error = $state('');
	let dialog = $state<'report' | 'block' | null>(null);

	async function act(run: () => Promise<unknown>, done: string, reload: boolean): Promise<boolean> {
		if (busy) return false;
		busy = true;
		error = '';
		try {
			await run();
			notice = done;
			if (reload) onchange?.();
			return true;
		} catch (err) {
			error = errorText(err, t('profile.error.action'));
			return false;
		} finally {
			busy = false;
		}
	}

	async function cheer(): Promise<void> {
		if (await act(() => nudgeFriend(profile.userId, 'keepGoing'), t('friends.nudge.sent', { name }), false))
			cheered = true;
	}

	async function add(): Promise<void> {
		if (await act(() => askFriend({ userId: profile.userId }), t('friends.add.sent'), false)) sent = true;
	}
</script>

<div class="profile">
	<PageHead title={name} {back} big sub={handleLine(profile)}>
		{#snippet lead()}
			<Avatar {name} size="xl" src={profile.avatarUrl} tint={profile.tint ?? undefined} />
		{/snippet}
		{#snippet actions()}
			{#if self}
				<IconButton icon="settings" label={t('nav.settings')} href="/settings" />
			{:else if !preview && action !== 'none'}
				<Menu icon="more" label={t('profile.more', { name })}>
					{#if action === 'friend'}
						<MenuItem
							onselect={() =>
								void act(
									() => nudgeFriend(profile.userId, 'studyTogether'),
									t('friends.nudge.sent', { name }),
									false
								)}
						>
							{t('friends.nudge.studyTogether')}
						</MenuItem>
						<MenuItem
							onselect={() =>
								void act(() => removeFriend(profile.userId), t('friends.removed', { name }), true)}
						>
							{t('profile.action.remove')}
						</MenuItem>
					{/if}
					<MenuItem tone="bad" onselect={() => (dialog = 'block')}>{t('safety.person.block')}</MenuItem>
					<MenuItem tone="bad" onselect={() => (dialog = 'report')}>{t('safety.person.report')}</MenuItem>
				</Menu>
			{/if}
		{/snippet}
	</PageHead>

	{#if languages}<p class="languages">{languages}</p>{/if}
	{#if profile.about}<p class="about">{profile.about}</p>{/if}

	{#if self}
		<div class="actions">
			<Button href="/profile/edit">{t('profile.action.edit')}</Button>
			<Button href="/profile/privacy">{t('profile.action.privacy')}</Button>
		</div>
	{:else if action === 'friend'}
		<div class="actions">
			<Button icon="check" href="/community?tab=friends" aria-label={t('profile.action.friendsNamed', { name })}>
				{t('profile.action.friends')}
			</Button>
			<Button
				variant="primary"
				disabled={busy || cheered}
				aria-label={t('profile.action.cheerNamed', { name })}
				onclick={cheer}
			>
				{cheered ? t('profile.action.cheered') : t('profile.action.cheer')}
			</Button>
		</div>
	{:else if action === 'accept' && profile.request}
		{@const id = profile.request.id}
		<div class="actions">
			<Button
				disabled={busy}
				aria-label={t('friends.requests.declineNamed', { name })}
				onclick={() => act(() => deleteRequest(id), t('friends.requests.declined'), true)}
			>
				{t('friends.requests.decline')}
			</Button>
			<Button
				variant="primary"
				disabled={busy}
				aria-label={t('friends.requests.acceptNamed', { name })}
				onclick={() => act(() => acceptRequest(id), t('friends.requests.accepted', { name }), true)}
			>
				{t('friends.requests.accept')}
			</Button>
		</div>
	{:else if action === 'sent'}
		<div class="actions"><Button disabled>{t('profile.action.sent')}</Button></div>
	{:else if action === 'add'}
		<div class="actions">
			<Button
				variant="primary"
				disabled={busy || sent}
				aria-label={t('friends.add.askNamed', { name })}
				onclick={add}
			>
				{sent ? t('profile.action.sent') : t('profile.action.add')}
			</Button>
		</div>
	{/if}

	<p class="status" role="status">{notice}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if stats.length > 0}
		<div class="stats">
			{#each stats as s (s.label)}<Stat value={s.value} label={s.label} />{/each}
		</div>
	{/if}

	{#if lines.length > 0 || items}
		<section aria-labelledby="profile-shared">
			<SectionHeading id="profile-shared" text={t('profile.shared')} />
			{#each lines as line, i (i)}<Row label={line} />{/each}
			{#if items}
				{#each items.decks as d (d.id)}
					<Row
						label={d.name}
						lang={studyLang(d.language)}
						href={`/flashcards/shared/${d.id}`}
						sub={[
							t('profile.sharedItems.deck', { count: d.words }),
							d.ratingCount > 0
								? t('profile.sharedItems.rating', {
										average: formatRating(d.ratingAverage),
										count: d.ratingCount
									})
								: ''
						]
							.filter(Boolean)
							.join(' · ')}
					/>
				{/each}
				{#each items.notes as n (n.id)}
					<Row
						label={n.headword}
						href={`/entry/${n.entryId}`}
						sub={t('profile.sharedItems.mnemonic')}
						value={`▲ ${n.votes}`}
					/>
				{/each}
				{#if items.noteCount > items.notes.length}
					<p class="more">{t('profile.sharedItems.more', { count: items.noteCount })}</p>
				{/if}
				{#if items.decks.length === 0 && items.notes.length === 0 && self}
					<p class="more">{t('profile.sharedItems.none')}</p>
				{/if}
			{/if}
		</section>
	{/if}

	{#if action === 'friend'}
		<FriendTools userId={profile.userId} {name} />
	{/if}

	{#if profile.groups.length > 0}
		<section aria-labelledby="profile-groups">
			<SectionHeading id="profile-groups" text={self ? t('profile.groupsMine') : t('profile.groupsShared')} />
			{#each profile.groups as g (g.id)}<Row label={g.name} href={`/groups/${g.id}`} />{/each}
		</section>
	{/if}

	<p class="note">
		{preview ? t('profile.preview.note') : self ? t('profile.note.self') : t('profile.note.otherShared', { name })}
	</p>
</div>

{#if dialog === 'report'}
	<ReportDialog
		target={{ kind: 'user', id: profile.userId }}
		{name}
		onclose={(done) => {
			dialog = null;
			if (done.sent) notice = done.blocked ? t('safety.report.sentBlocked', { name }) : t('safety.report.sent');
			if (done.blocked) void goto('/community?tab=friends');
		}}
	/>
{:else if dialog === 'block'}
	<BlockDialog
		userId={profile.userId}
		{name}
		onclose={(blocked) => {
			dialog = null;
			if (blocked) void goto('/community?tab=friends');
		}}
	/>
{/if}

<style>
	.profile {
		display: grid;
		gap: var(--space-4);
	}
	.languages,
	.about,
	.note,
	.status,
	.error {
		margin: 0;
	}
	.languages {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.about {
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	.actions {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr));
		gap: var(--space-2);
	}
	.stats {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-5);
	}
	.status:empty {
		display: none;
	}
	.status {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.note,
	.more {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.more {
		margin: var(--space-2) 0 0;
	}
</style>
