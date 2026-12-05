<script lang="ts">
	// A group admin's narrowing (#319): per permission, on as far as this group decides, or turned off for the
	// group. What the server administrator does not give stays off and cannot be turned on here; the server accepts
	// nothing but narrowings from a group admin.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { groupPermissions, narrowGroupPermissions, type GroupPermissions, type PermissionKey } from '#lib/api/permissions.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';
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
	<ul class="rows">
		{#each rows as row (row.key)}
			<li>
				<label class="check">
					<input
						type="checkbox"
						checked={row.on}
						disabled={busy || !row.toggleable}
						aria-describedby={`perm-${row.key}-hint`}
						onchange={(e) => toggle(row.key, e.currentTarget.checked)}
					/>
					<span>{row.label}</span>
				</label>
				<p class="muted" id={`perm-${row.key}-hint`}>{row.hint}{row.note ? ' ' + row.note : ''}</p>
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
		gap: var(--space-3);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
	}

	.rows p {
		margin: 0;
		padding-inline-start: calc(var(--space-2) + 1.25rem);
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
