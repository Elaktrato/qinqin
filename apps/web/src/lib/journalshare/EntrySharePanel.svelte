<script lang="ts">
	// Share one journal entry (#59, docs/contracts/journal-sharing/), in the journal editor: choose friends (#236) and
	// groups (#313) who may read it, comment and suggest corrections; save, stop sharing, or open the shared view.
	// Shown only when the session may share journals (#319 shareJournal) and the entry exists on the server.
	// #362 (JournalShare board): in the bottom sheet the entry's share icon opens — Friends and Groups as check grids,
	// Share as the sheet's one primary, Stop sharing as red text at the bottom.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadFriends, type Friend } from '#lib/api/friends.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import { getEntryShare, putEntryShare, stopSharing, type EntryShare } from '#lib/api/journalShare.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, CheckGrid, Row, SectionHeading } from '#lib/ui/index.ts';

	let { workspaceId, entryId }: { workspaceId: number; entryId: string } = $props();
	const session = useSession();

	let share = $state<EntryShare | null>(null);
	let friends = $state<Friend[]>([]);
	let groups = $state<GroupView[]>([]);
	let people = $state<number[]>([]);
	let chosenGroups = $state<number[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	function adopt(s: EntryShare | null): void {
		share = s;
		people = s ? s.people.map((p) => p.userId) : [];
		chosenGroups = s ? s.groups.map((g) => g.id) : [];
	}

	async function load(): Promise<void> {
		try {
			const [s, f, g] = await Promise.all([
				getEntryShare(workspaceId, entryId),
				session.permissions.can('social') ? loadFriends().then((v) => v.friends) : Promise.resolve([]),
				myGroups()
			]);
			adopt(s);
			friends = f;
			groups = g.filter((x) => x.status === 'active');
			loaded = true;
		} catch (err) {
			error = errorText(err, t('journalShare.error.load'));
		}
	}

	async function run(work: () => Promise<void>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await work();
			notice = done;
		} catch (err) {
			error = errorText(err, t('journalShare.error.action'));
		} finally {
			busy = false;
		}
	}

	const save = () =>
		run(
			async () => adopt(await putEntryShare(workspaceId, entryId, people, chosenGroups)),
			t('journalShare.panel.saved')
		);
	const stop = () =>
		run(async () => {
			await stopSharing(workspaceId, entryId);
			adopt(null);
		}, t('journalShare.panel.stopped'));

	onMount(() => {
		void load();
	});
</script>

<div class="entry-share">
	<p class="muted small">{t('journalShare.panel.hint')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	{#if loaded}
		<SectionHeading text={t('journalShare.panel.friends')} level={3} />
		{#if friends.length > 0}
			<CheckGrid
				label={t('journalShare.panel.friends')}
				bind:values={() => people.map(String), (v) => (people = v.map(Number))}
				options={friends.map((f) => ({ value: String(f.userId), label: f.username }))}
			/>
		{:else}
			<p class="muted small">{t('journalShare.panel.noFriends')}</p>
		{/if}
		<SectionHeading text={t('journalShare.panel.groups')} level={3} />
		{#if groups.length > 0}
			<CheckGrid
				label={t('journalShare.panel.groups')}
				bind:values={() => chosenGroups.map(String), (v) => (chosenGroups = v.map(Number))}
				options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
			/>
		{:else}
			<p class="muted small">{t('journalShare.panel.noGroups')}</p>
		{/if}
		{#if share}
			<Row label={t('journalShare.panel.open')} href={`/shared-journal/${share.id}`} />
		{/if}
		<div class="actions">
			<Button variant="primary" wide disabled={busy} onclick={save}>{t('journalShare.panel.save')}</Button>
			{#if share}
				<Button variant="plain" tone="danger" disabled={busy} onclick={stop}>
					{t('journalShare.panel.stop')}
				</Button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.entry-share {
		min-width: 0;
	}

	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-4);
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
	}
</style>
