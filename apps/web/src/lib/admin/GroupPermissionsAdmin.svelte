<script lang="ts">
	// A group's permissions as the server administrator sets them (#319): per permission the server default, allow
	// or deny; a group admin's narrowing is shown and can be lifted. Several groups: one group's deny wins, else one
	// allow is enough (docs/contracts/group-permissions/).
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		adminGroupPermissions,
		setAdminGroupPermissions,
		type GroupPermissions,
		type PermissionKey,
		type PermissionValue
	} from '#lib/api/permissions.ts';
	import { adminGroupRows } from '#lib/groups/permissionsView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section, Select, Tag } from '#lib/ui/index.ts';

	let { groupId }: { groupId: number } = $props();

	let data = $state<GroupPermissions | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	const rows = $derived(data ? adminGroupRows(data) : []);

	// Bumped by every save: a load that answers after a save is dropped (it is older than what the save returned).
	let writes = 0;

	$effect(() => {
		const id = groupId;
		const at = writes;
		adminGroupPermissions(id).then(
			(d) => {
				if (at === writes) data = d;
			},
			(err) => {
				if (at === writes) error = errorText(err, t('groups.permissions.loadFailed'));
			}
		);
	});

	async function save(change: Parameters<typeof setAdminGroupPermissions>[1]): Promise<void> {
		if (busy) return;
		busy = true;
		writes++;
		error = '';
		try {
			data = await setAdminGroupPermissions(groupId, change);
			notice = t('groups.permissions.saved');
		} catch (err) {
			notice = '';
			error = errorText(err, t('groups.permissions.saveFailed'));
		} finally {
			busy = false;
		}
	}

	const setValue = (key: PermissionKey, value: string) => save({ values: { [key]: value as PermissionValue } });
	const lift = (key: PermissionKey) => save({ narrowed: { [key]: false } });
</script>

<Section title={t('groups.permissions.heading')} level={3}>
	<p class="muted">{t('groups.permissions.admin.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	<ul class="rows">
		{#each rows as row (row.key)}
			<li>
				<Select label={row.label} hint={row.hint} value={row.value} options={row.options} disabled={busy}
					onchange={(e) => setValue(row.key, e.currentTarget.value)} />
				<div class="state">
					<Tag>{row.summary}</Tag>
					{#if row.narrowed}
						<Button disabled={busy} onclick={() => lift(row.key)} aria-label={t('groups.permissions.liftNamed', { name: row.label })}
							>{t('groups.permissions.lift')}</Button
						>
					{/if}
				</div>
			</li>
		{/each}
	</ul>
</Section>

<style>
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-4);
		max-width: 30rem;
	}

	.state {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin-top: var(--space-2);
	}

	.muted {
		color: var(--readable-muted);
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
