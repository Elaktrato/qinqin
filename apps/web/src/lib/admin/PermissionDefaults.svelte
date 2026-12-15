<script lang="ts">
	// The server defaults of the permissions (#319): what people in no group may do, and what a group set to
	// "server default" gives. All allowed out of the box.
	import { onMount } from 'svelte';
	import {
		adminPermissions,
		setPermissionDefaults,
		type AdminPermissions,
		type PermissionKey
	} from '#lib/api/permissions.ts';
	import { PermissionsForm } from '#lib/groups/permissionsForm.svelte.ts';
	import { defaultRows } from '#lib/groups/permissionsView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section, SwitchRow } from '#lib/ui/index.ts';

	// The order of the server's answers, the switch while a save is out and "Saved." (#446).
	const form = new PermissionsForm<AdminPermissions, boolean>();
	const rows = $derived(form.data ? defaultRows(form.data) : []);

	onMount(() => form.load(() => adminPermissions()));

	function toggle(key: PermissionKey, allowed: boolean): void {
		void form.save(() => setPermissionDefaults({ [key]: allowed }), { key, value: allowed });
	}
</script>

<Section title={t('groups.permissions.defaults.heading')}>
	<p class="muted">{t('groups.permissions.defaults.intro')}</p>
	{#if form.error}<p class="error" role="alert">{form.error}</p>{/if}
	<!-- Always in the accessibility tree, so its text is announced (and found) when it arrives. -->
	<p class="notice" role="status">{form.notice}</p>
	<ul class="rows">
		{#each rows as row (row.key)}
			<li>
				<SwitchRow
					label={row.label}
					sub={row.hint}
					checked={form.shown(row.key, row.allowed)}
					disabled={form.busy}
					onchange={(on) => toggle(row.key, on)}
				/>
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
	}

	.muted {
		color: var(--readable-muted);
	}

	/* Empty: no space, but still in the accessibility tree (a live region must exist before its text). */
	.notice:empty {
		margin: 0;
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
