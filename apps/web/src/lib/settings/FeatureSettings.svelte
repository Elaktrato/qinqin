<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	// Settings -> Features: switch a core feature off in this workspace, or in every workspace (the default).
	import { t } from '#lib/i18n/index.ts';
	import { confirmLabel } from '#lib/workspace/workspaceDelete.ts';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import DrillSettings from './DrillSettings.svelte';
	import {
		featureSwitches,
		saveFeatureSwitch,
		saveWorkspaceFeatureSwitch,
		type FeatureScope
	} from './featureSwitches';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	const workspace = $derived(session.workspaces.current);
	let chosen = $state<string>('workspace');
	// Without a workspace there is only the account's switch.
	const scope = $derived<FeatureScope>(workspace === null || chosen === 'account' ? 'account' : 'workspace');
	const switches = $derived(featureSwitches(session.features.account, scope, workspace?.settings));
	const workspaceName = $derived(workspace === null ? '' : confirmLabel(session.workspaces.list, workspace));
	let saving = $state<string | null>(null);
	let saved = $state<string | null>(null);
	let error = $state('');
	// Another workspace chosen in the shell: what was said about the last one no longer applies.
	let shownFor: number | null = null;
	$effect(() => {
		const id = workspace?.id ?? null;
		if (id === shownFor) return;
		shownFor = id;
		saved = null;
		error = '';
	});

	async function toggle(id: string, event: Event): Promise<void> {
		const box = event.currentTarget as HTMLInputElement;
		const enabled = box.checked;
		// The shell may switch workspace, or the person the scope, while this saves: the answer then belongs to a
		// row no longer shown.
		const forWorkspace = workspace?.id ?? null;
		const forScope = scope;
		const still = (): boolean => (workspace?.id ?? null) === forWorkspace && scope === forScope;
		saving = id;
		saved = null;
		error = '';
		try {
			if (scope === 'workspace' && workspace !== null)
				await saveWorkspaceFeatureSwitch(
					session.workspaces,
					workspace.id,
					session.features.account,
					id,
					enabled
				);
			else await saveFeatureSwitch(session.features, id, enabled);
			if (still()) saved = id;
		} catch (err) {
			// Back to what is in effect now (the checkbox may stand for another workspace's switch by now).
			box.checked = switches.find((s) => s.id === id)?.enabled ?? !enabled;
			if (still()) error = errorText(err, t('settings.features.saveFailed'));
		} finally {
			saving = null;
		}
	}
</script>

<p class="hint">{t('settings.features.hint')}</p>
{#if workspace !== null}
	<InlineChoice
		label={t('settings.features.scope')}
		sub={scope === 'workspace'
			? t('settings.features.scopeWorkspaceSub', { workspace: workspaceName })
			: t('settings.features.scopeAccountSub')}
		bind:value={chosen}
		options={[
			{ value: 'workspace', label: workspaceName },
			{ value: 'account', label: t('settings.features.scopeAccount') }
		]}
		onchange={() => {
			saved = null;
			error = '';
		}}
	/>
{/if}

{#if session.features.status === 'loading' || session.features.status === 'idle'}
	<p>{t('common.loading')}</p>
{:else if session.features.status === 'error'}
	<p class="error" role="alert">{t('settings.features.loadFailed')}</p>
{:else}
	<ul class="features">
		{#each switches as feature (feature.id)}
			<li class="feature">
				<label class="inline">
					<input
						aria-describedby={feature.own ? `feature-own-${feature.id}` : undefined}
						type="checkbox"
						checked={feature.enabled}
						disabled={saving === feature.id}
						onchange={(event) => toggle(feature.id, event)}
					/>
					<span class="title">{feature.title}</span>
				</label>
				{#if feature.own}<span class="own" id="feature-own-{feature.id}">
						{t('settings.features.own')}
					</span>{/if}
				{#if saved === feature.id}<span class="saved">{t('settings.features.saved')}</span>{/if}
			</li>
		{/each}
	</ul>
	{#if error}
		<p class="error" role="alert">{error}</p>
	{/if}
	<DrillSettings />
{/if}

<style>
	.features {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	/* One switch per hairline row, not a box (#106). */
	.feature {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
	}
	.feature + .feature {
		border-top: 1px solid var(--hair);
	}
	.inline {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		cursor: pointer;
	}
	.title {
		font-weight: var(--weight-medium);
	}
	/* The words say it; the --good dot repeats it as a shape (#106). */
	.saved {
		margin-inline-start: var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.saved::before {
		content: '';
		display: inline-block;
		width: 0.45em;
		height: 0.45em;
		margin-inline-end: 0.35em;
		border-radius: 50%;
		background: var(--good);
		vertical-align: 0.1em;
	}
	.error {
		margin: var(--space-2) 0 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
	.own {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.hint {
		color: var(--readable-muted);
	}
</style>
