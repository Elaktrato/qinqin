<script lang="ts">
	// A group admin's narrowing (#319): per permission, on as far as this group decides, or turned off for the
	// group. What the server administrator does not give stays off and cannot be turned on here; the server accepts
	// nothing but narrowings from a group admin.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { groupPermissions, narrowGroupPermissions, type GroupPermissions, type PermissionKey } from '#lib/api/permissions.ts';
	import { t } from '#lib/i18n/index.ts';
	import { CheckRow, Section } from '#lib/ui/index.ts';
	import { narrowRows } from './permissionsView';

	let { groupId }: { groupId: number } = $props();

	let data = $state<GroupPermissions | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	const rows = $derived(data ? narrowRows(data) : []);

	$effect(() => {
		const id = groupId;
		groupPermissions(id).then(
			(d) => (data = d),
			(err) => (error = errorText(err, t('groups.permissions.loadFailed')))
		);
	});

	async function toggle(key: PermissionKey, on: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			data = await narrowGroupPermissions(groupId, { [key]: !on });
			notice = t('groups.permissions.saved');
		} catch (err) {
			error = errorText(err, t('groups.permissions.saveFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('groups.permissions.heading')} level={2}>
	<p class="muted">{t('groups.permissions.groupAdmin.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	<div class="rows">
		{#each rows as row (row.key)}
			<CheckRow
				label={row.label}
				checked={row.on}
				sub={row.note ? `${row.hint} ${row.note}` : row.hint}
				disabled={busy || !row.toggleable}
				onchange={(on) => toggle(row.key, on)}
			/>
		{/each}
	</div>
</Section>

<style>
	/* Open style (design §5, #369): the permissions as check rows with their hint as the sub line. */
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
