<script lang="ts">
	// A group's permissions as the server administrator sets them (#319): per permission the server default, allow
	// or deny; a group admin's narrowing is shown and can be lifted. Several groups: one group's deny wins, else one
	// allow is enough (docs/contracts/group-permissions/).
	import {
		adminGroupPermissions,
		setAdminGroupPermissions,
		type GroupPermissions,
		type PermissionKey,
		type PermissionValue
	} from '#lib/api/permissions.ts';
	import { PermissionsForm } from '#lib/groups/permissionsForm.svelte.ts';
	import { adminGroupRows } from '#lib/groups/permissionsView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Section, Select, Tag } from '#lib/ui/index.ts';

	let { groupId }: { groupId: number } = $props();

	// The order of the server's answers, the select while a save is out and "Saved." (#369, #446).
	const form = new PermissionsForm<GroupPermissions, PermissionValue>();
	const rows = $derived(form.data ? adminGroupRows(form.data) : []);

	$effect(() => {
		const id = groupId;
		form.load(() => adminGroupPermissions(id));
	});

	function setValue(key: PermissionKey, raw: string): void {
		const id = groupId;
		const value = raw as PermissionValue;
		void form.save(() => setAdminGroupPermissions(id, { values: { [key]: value } }), { key, value });
	}

	function lift(key: PermissionKey): void {
		const id = groupId;
		void form.save(() => setAdminGroupPermissions(id, { narrowed: { [key]: false } }));
	}
</script>

<Section title={t('groups.permissions.heading')} level={3}>
	<p class="muted">{t('groups.permissions.admin.intro')}</p>
	{#if form.error}<p class="error" role="alert">{form.error}</p>{/if}
	<!-- Always in the accessibility tree, so its text is announced (and found) when it arrives. -->
	<p class="notice" role="status">{form.notice}</p>
	<ul class="rows">
		{#each rows as row (row.key)}
			<li>
				<Select
					label={row.label}
					hint={row.hint}
					value={form.shown(row.key, row.value)}
					options={row.options}
					disabled={form.busy}
					onchange={(e) => setValue(row.key, e.currentTarget.value)}
				/>
				<div class="state">
					<Tag>{row.summary}</Tag>
					{#if row.narrowed}
						<Button
							disabled={form.busy}
							onclick={() => lift(row.key)}
							aria-label={t('groups.permissions.liftNamed', { name: row.label })}
						>
							{t('groups.permissions.lift')}
						</Button>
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
