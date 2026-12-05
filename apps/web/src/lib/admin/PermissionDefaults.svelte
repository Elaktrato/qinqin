<script lang="ts">
	// The server defaults of the permissions (#319): what people in no group may do, and what a group set to
	// "server default" gives. All allowed out of the box.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { adminPermissions, setPermissionDefaults, type AdminPermissions, type PermissionKey } from '#lib/api/permissions.ts';
	import { defaultRows } from '#lib/groups/permissionsView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section } from '#lib/ui/index.ts';

	let data = $state<AdminPermissions | null>(null);
	let error = $state('');
	let notice = $state('');
	let busy = $state(false);
	const rows = $derived(data ? defaultRows(data) : []);

	onMount(() => {
		adminPermissions().then(
			(d) => (data = d),
			(err) => (error = errorText(err, t('groups.permissions.loadFailed')))
		);
	});

	async function toggle(key: PermissionKey, allowed: boolean): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			data = await setPermissionDefaults({ [key]: allowed });
			notice = t('groups.permissions.saved');
		} catch (err) {
			error = errorText(err, t('groups.permissions.saveFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('groups.permissions.defaults.heading')}>
	<p class="muted">{t('groups.permissions.defaults.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	<ul class="rows">
		{#each rows as row (row.key)}
			<li>
				<label class="check">
					<input type="checkbox" checked={row.allowed} disabled={busy} aria-describedby={`perm-default-${row.key}`}
						onchange={(e) => toggle(row.key, e.currentTarget.checked)} />
					<span>{row.label}</span>
				</label>
				<p class="muted" id={`perm-default-${row.key}`}>{row.hint}</p>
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
