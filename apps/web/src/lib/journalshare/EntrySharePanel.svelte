<script lang="ts">
	// Share one journal entry (#59, docs/contracts/journal-sharing/), in the journal editor: choose friends (#236) and
	// groups (#313) who may read it, comment and suggest corrections; save, stop sharing, or open the shared view.
	// Shown only when the session may share journals (#319 shareJournal) and the entry exists on the server.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadFriends, type Friend } from '#lib/api/friends.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import { getEntryShare, putEntryShare, stopSharing, type EntryShare } from '#lib/api/journalShare.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section } from '#lib/ui/index.ts';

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

	function toggle(list: number[], id: number, on: boolean): number[] {
		return on ? [...new Set([...list, id])] : list.filter((x) => x !== id);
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
		run(async () => adopt(await putEntryShare(workspaceId, entryId, people, chosenGroups)), t('journalShare.panel.saved'));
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
	<Section title={t('journalShare.panel.title')}>
		<p class="muted small">{t('journalShare.panel.hint')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<p class="notice" role="status">{notice}</p>
		{#if loaded}
			<fieldset>
				<legend>{t('journalShare.panel.friends')}</legend>
				{#each friends as f (f.userId)}
					<label class="check"
						><input type="checkbox" checked={people.includes(f.userId)} onchange={(e) => (people = toggle(people, f.userId, e.currentTarget.checked))} />
						<span>{f.username}</span></label
					>
				{:else}
					<p class="muted small">{t('journalShare.panel.noFriends')}</p>
				{/each}
			</fieldset>
			<fieldset>
				<legend>{t('journalShare.panel.groups')}</legend>
				{#each groups as g (g.id)}
					<label class="check"
						><input type="checkbox" checked={chosenGroups.includes(g.id)} onchange={(e) => (chosenGroups = toggle(chosenGroups, g.id, e.currentTarget.checked))} />
						<span>{g.name}</span></label
					>
				{:else}
					<p class="muted small">{t('journalShare.panel.noGroups')}</p>
				{/each}
			</fieldset>
			<div class="actions">
				<Button variant="primary" disabled={busy} onclick={save}>{t('journalShare.panel.save')}</Button>
				{#if share}
					<Button disabled={busy} onclick={stop}>{t('journalShare.panel.stop')}</Button>
					<Button href={`/shared-journal/${share.id}`}>{t('journalShare.panel.open')}</Button>
				{/if}
			</div>
		{/if}
	</Section>
</div>

<style>
	.entry-share {
		min-width: 0;
	}

	fieldset {
		border: 0;
		margin: 0 0 var(--space-3);
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-block-end: var(--space-2);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		overflow-wrap: anywhere;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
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
