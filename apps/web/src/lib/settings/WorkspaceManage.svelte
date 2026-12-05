<script lang="ts">
	// Settings → Workspaces (#366 WorkspaceManage, #398): the workspaces in the person's order — drag a row's grip, or
	// Move up / Move down — which the switcher sheet, the desktop menu and the side menu follow (the keyed row
	// `workspace-order`, synced). A row opens that workspace's part below the list: its name, the interface
	// language (the current workspace's), and Delete as red text at the bottom (the typed-name confirmation). A new
	// workspace is added at the end (the phone drawer's + lands on #new-workspace).
	import { tick } from 'svelte';
	import { ApiError, api } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import type { Dictionary, Scheme, Workspace } from '#lib/api/types.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { coverage } from '#lib/languages/coverage.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import DeleteWorkspaceDialog from '#lib/workspace/DeleteWorkspaceDialog.svelte';
	import WorkspaceCreateForm from '#lib/workspace/WorkspaceCreateForm.svelte';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { Button, Field, Row, Section, SortList, StateNote } from '#lib/ui/index.ts';
	import WorkspaceLanguageSettings from './WorkspaceLanguageSettings.svelte';

	const session = useSession();
	const list = $derived(session.workspaces.list);

	// Coverage notes on a row (no dictionary, no level lists) read the installed dictionaries and schemes once; a
	// failure only drops the notes.
	let dictionaries = $state<Dictionary[] | null>(null);
	let schemes = $state<Scheme[] | null>(null);
	$effect(() => {
		api<Dictionary[]>('/api/dictionaries').then(
			(l) => (dictionaries = l),
			() => {}
		);
		getSchemes().then(
			(l) => (schemes = l),
			() => {}
		);
	});

	/** "中文 (Novels)", or the language alone for an unnamed workspace. */
	function workspaceName(workspace: { language: string; name?: string | null }): string {
		const language = languageLabel(workspace.language);
		return workspace.name ? t('settings.workspaces.labelNamed', { language, name: workspace.name }) : language;
	}

	function sub(workspace: Workspace): string | undefined {
		const parts: string[] = [];
		if (session.workspaces.current?.id === workspace.id) parts.push(t('settings.workspaces.current'));
		if (dictionaries !== null && schemes !== null) {
			const c = coverage(workspace.language, dictionaries, schemes);
			if (c.dictionaries.length === 0) parts.push(t('settings.workspaces.noDictionary'));
			if (c.levels === 0) parts.push(t('settings.workspaces.noLevels'));
		}
		return parts.length > 0 ? parts.join(' · ') : undefined;
	}

	// The workspace whose part is open below the list (the current one at first).
	let selectedId = $state<number | null>(null);
	const selected = $derived(list.find((w) => w.id === selectedId) ?? session.workspaces.current ?? list[0] ?? null);
	let partHeading = $state<HTMLElement | null>(null);

	async function select(workspace: Workspace): Promise<void> {
		selectedId = workspace.id;
		draft = workspace.name ?? '';
		renameError = '';
		await tick();
		partHeading?.focus();
	}

	let draft = $state('');
	let saving = $state(false);
	let renameError = $state('');
	$effect(() => {
		// A new selection starts from its stored name.
		draft = selected?.name ?? '';
	});

	async function rename(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!selected || saving) return;
		saving = true;
		renameError = '';
		try {
			await session.workspaces.rename(selected.id, draft);
		} catch (err) {
			renameError =
				err instanceof ApiError && err.status === 409 ? t('settings.workspaces.nameTaken') : errorText(err, t('settings.workspaces.renameFailed'));
		} finally {
			saving = false;
		}
	}

	let deleting = $state<Workspace | null>(null);
	let listHeading = $state<HTMLElement | null>(null);
	async function closeDelete(deleted: boolean): Promise<void> {
		deleting = null;
		if (deleted) selectedId = null;
		await tick();
		listHeading?.focus();
	}

	function retry(): void {
		session.workspaces.loadError = '';
		session.workspaces.load().catch((err) => (session.workspaces.loadError = errorText(err, t('app.workspaces.loadFailed'))));
	}
</script>

<p class="hint">{t('settings.workspaces.hint')}</p>

{#if list.length === 0 && !session.workspaces.loaded && session.workspaces.loadError}
	<StateNote kind="error" layout="inline" text={session.workspaces.loadError} action={{ label: t('common.action.retry'), onclick: retry }} />
{:else if list.length === 0 && !session.workspaces.loaded}
	<p class="hint" aria-live="polite">{t('settings.workspaces.loading')}</p>
{:else if list.length === 0}
	<StateNote kind="empty" layout="inline" title={t('settings.workspaces.none')} />
{:else}
	<h2 class="visually-hidden" tabindex="-1" bind:this={listHeading}>{t('settings.workspaces.title')}</h2>
	<SortList
		items={list}
		key={(w) => w.id}
		name={workspaceName}
		label={t('settings.workspaces.title')}
		onmove={(id, index) => session.workspaces.moveTo(Number(id), index)}
	>
		{#snippet row(workspace)}
			<Row label={workspaceName(workspace)} sub={sub(workspace)} onclick={() => void select(workspace)} current={selected?.id === workspace.id}>
				{#snippet lead()}<WorkspaceLabel {workspace} {list} size={20} />{/snippet}
			</Row>
		{/snippet}
	</SortList>

	{#if selected}
		{@const ws = selected}
		<Section title={workspaceName(ws)} headingId="workspace-part" focusable>
			<form class="rename" onsubmit={rename}>
				<Field
					label={t('settings.workspaces.name')}
					id="rename-{ws.id}"
					bind:value={draft}
					maxlength={40}
					autocomplete="off"
					placeholder={t('settings.workspaces.noName')}
					error={renameError || undefined}
				/>
				<Button type="submit" busy={saving}>{saving ? t('common.state.saving') : t('settings.workspaces.rename')}</Button>
			</form>
			{#if session.workspaces.current?.id === ws.id}
				<!-- The interface language of the workspace you are in (#297). -->
				<WorkspaceLanguageSettings label={workspaceName(ws)} />
			{/if}
			{#if list.length > 1}
				<div class="end">
					<Button variant="plain" tone="danger" onclick={() => (deleting = ws)} aria-label={t('settings.workspaces.deleteOf', { workspace: workspaceName(ws) })}>
						{t('settings.workspaces.delete')}
					</Button>
				</div>
			{:else}
				<p class="hint">{t('settings.workspaces.onlyOne')}</p>
			{/if}
		</Section>
	{/if}
{/if}

{#if deleting}
	<DeleteWorkspaceDialog workspace={deleting} {list} onclose={closeDelete} />
{/if}

<Section title={t('settings.workspaces.new')} headingId="new-workspace" focusable>
	<WorkspaceCreateForm idPrefix="settings-new" />
</Section>

<style>
	.hint {
		margin: 0 0 var(--space-3);
		color: var(--readable-muted);
	}

	.rename {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--space-2) var(--space-3);
	}

	.rename :global(.field) {
		flex: 1 1 12rem;
	}

	.end {
		padding-top: var(--space-3);
	}
</style>
