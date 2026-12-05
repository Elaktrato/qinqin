<script lang="ts">
	// The workspace flag of the phone top bar and its switcher sheet (v0.11.0 WorkspaceSwitch board, #356, #398):
	// the current workspace's flag (a 44px target, named "Workspace: Chinese") opens a bottom sheet titled
	// "Workspaces" that lists them in the person's order (#398) — flag, name, the language under a named one, and
	// "Current" on the one in use — then "Add a language" and, at the bottom, "Manage workspaces". Choosing one
	// switches and closes the sheet; the links close it as they leave.
	import { t } from '#lib/i18n/index.ts';
	import Flag from '#lib/components/Flag.svelte';
	import { workspaceDisplay } from '#lib/languages/index.ts';
	import type { Workspace } from '#lib/api/types.ts';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Row from '#lib/ui/Row.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import Tooltip from '#lib/ui/Tooltip.svelte';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();
	const uid = $props.id();
	let open = $state(false);

	const list = $derived(session.workspaces.list);
	const current = $derived(session.workspaces.current);
	const label = $derived(current ? flagName(current) : t('app.workspaces.picker.none'));

	function flagName(workspace: Workspace): string {
		const d = workspaceDisplay(list, workspace);
		return d.showName && d.name !== d.label
			? t('app.workspaces.picker.currentNamed', { label: d.label, name: d.name })
			: t('app.workspaces.picker.current', { label: d.label });
	}

	function rowOf(workspace: Workspace): { label: string; sub?: string } {
		const d = workspaceDisplay(list, workspace);
		return d.showName && d.name !== d.label ? { label: d.name, sub: d.label } : { label: d.showName ? d.name : d.label };
	}

	function choose(id: number): void {
		session.workspaces.select(id);
		open = false;
	}
</script>

<Tooltip text={label} placement="below-end">
	{#snippet children()}
		<button
			type="button"
			class="flag"
			aria-label={label}
			aria-haspopup="dialog"
			aria-expanded={open}
			aria-controls={open ? `${uid}-sheet` : undefined}
			onclick={() => (open = true)}
			>{#if current}<Flag code={current.language} size={30} decorative />{:else}<Icon name="flag" />{/if}</button
		>
	{/snippet}
</Tooltip>

<Sheet bind:open label={t('app.workspaces.picker.list')} title={t('app.workspaces.picker.list')}>
	<div class="switch" id="{uid}-sheet">
		<ul aria-label={t('app.workspaces.picker.list')}>
			{#each list as workspace (workspace.id)}
				{@const row = rowOf(workspace)}
				<li aria-current={workspace.id === current?.id ? 'true' : undefined}>
					<Row
						label={row.label}
						sub={row.sub}
						value={workspace.id === current?.id ? t('nav.workspaces.current') : undefined}
						tone="accent"
						onclick={() => choose(workspace.id)}
					>
						{#snippet lead()}<Flag code={workspace.language} size={28} decorative />{/snippet}
					</Row>
				</li>
			{/each}
		</ul>
		<Button variant="plain" icon="add" href="/settings?tab=workspaces#new-workspace" onclick={() => (open = false)}
			>{t('nav.workspaces.add')}</Button
		>
		<span class="manage">
			<Button variant="plain" tone="muted" href="/settings?tab=workspaces" onclick={() => (open = false)}
				>{t('nav.workspaces.manage')}</Button
			>
		</span>
	</div>
</Sheet>

<style>
	.flag {
		display: inline-grid;
		place-items: center;
		box-sizing: border-box;
		width: var(--hit);
		height: var(--hit);
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: inherit;
		cursor: pointer;
	}
	.flag:hover {
		background: var(--raised);
	}
	.flag:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.switch {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-2);
	}
	ul {
		align-self: stretch;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.manage {
		align-self: center;
		margin-top: var(--space-3);
	}
</style>
