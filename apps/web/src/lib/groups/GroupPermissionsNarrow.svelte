<script lang="ts">
	// A group admin's narrowing (#319): per permission, on as far as this group decides, or turned off for the
	// group. What the server administrator does not give stays off and cannot be turned on here; the server accepts
	// nothing but narrowings from a group admin.
	import {
		groupPermissions,
		narrowGroupPermissions,
		type GroupPermissions,
		type PermissionKey
	} from '#lib/api/permissions.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Section, SwitchRow } from '#lib/ui/index.ts';
	import { PermissionsForm } from './permissionsForm.svelte.ts';
	import { narrowRows } from './permissionsView';

	let { groupId }: { groupId: number } = $props();

	// The order of the server's answers, the switch while a save is out and "Saved." (#369, #446).
	const form = new PermissionsForm<GroupPermissions, boolean>();
	const rows = $derived(form.data ? narrowRows(form.data) : []);

	$effect(() => {
		const id = groupId;
		form.load(() => groupPermissions(id));
	});

	function toggle(key: PermissionKey, on: boolean): void {
		const id = groupId;
		void form.save(() => narrowGroupPermissions(id, { [key]: !on }), { key, value: on });
	}
</script>

<Section title={t('groups.permissions.heading')} level={2}>
	<p class="muted">{t('groups.permissions.groupAdmin.intro')}</p>
	{#if form.error}<p class="error" role="alert">{form.error}</p>{/if}
	<!-- Always in the accessibility tree, so its text is announced (and found) when it arrives. -->
	<p class="notice" role="status">{form.notice}</p>
	<div class="rows">
		{#each rows as row (row.key)}
			<SwitchRow
				label={row.label}
				checked={form.shown(row.key, row.on)}
				sub={row.note ? `${row.hint} ${row.note}` : row.hint}
				disabled={form.busy || !row.toggleable}
				onchange={(on) => toggle(row.key, on)}
			/>
		{/each}
	</div>
</Section>

<style>
	/* Open style (design §5, #369): the permissions as switch rows with their hint as the sub line. */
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
