<script lang="ts">
	// Server admin → Groups (#313; AdminGroups board, #367): every group of the server as a row with its counts (a
	// group without a group admin says so) that opens the group's management view, then "New group".
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminCreateGroup, adminGroups, type AdminGroup } from '#lib/api/groups.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, Row, SectionHeading } from '#lib/ui/index.ts';
	import { adminGroupHref } from './sections';

	let groups = $state<AdminGroup[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let busy = $state(false);
	let name = $state('');
	let description = $state('');

	async function load(): Promise<void> {
		try {
			groups = await adminGroups();
			error = '';
		} catch (err) {
			error = errorText(err, t('groups.error.load'));
		} finally {
			loaded = true;
		}
	}
	onMount(() => void load());

	async function create(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			const out = await adminCreateGroup(name, description);
			name = '';
			description = '';
			await goto(adminGroupHref(out.group.id));
		} catch (err) {
			error = errorText(err, t('admin.groups.error.create'));
		} finally {
			busy = false;
		}
	}

</script>

	<section aria-labelledby="groups-list">
		<SectionHeading text={t('admin.groups.title')} id="groups-list" />
		<p class="muted">{t('admin.groups.intro')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if loaded && groups.length > 0}
			<ul class="rows" aria-label={t('admin.groups.title')}>
				{#each groups as g (g.id)}
					<li>
						<Row
							label={g.name}
							sub={[
								t('groups.memberCount', { count: g.memberCount }),
								g.pendingCount > 0 ? t('admin.groups.pendingCount', { count: g.pendingCount }) : '',
								g.adminCount === 0 ? t('groups.noAdmins') : '',
								g.locked ? t('groups.locked') : '',
								g.allowNewAccounts ? t('admin.groups.newAccounts') : ''
							]
								.filter(Boolean)
								.join(' · ')}
							href={adminGroupHref(g.id)}
						/>
					</li>
				{/each}
			</ul>
		{:else if loaded}
			<p class="muted">{t('admin.groups.none')}</p>
		{/if}
	</section>

	<section aria-labelledby="groups-new">
		<SectionHeading text={t('admin.groups.create.title')} id="groups-new" />
		<form class="stack" onsubmit={create}>
			<Field label={t('groups.field.name')} bind:value={name} maxlength={80} required autocomplete="off" />
			<Field label={t('groups.field.description')} multiline bind:value={description} maxlength={500} />
			<Button type="submit" variant="primary" wide disabled={busy || name.trim() === ''}>{t('admin.groups.create.submit')}</Button>
		</form>
	</section>

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-bottom: var(--space-5);
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.stack {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 28rem;
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
