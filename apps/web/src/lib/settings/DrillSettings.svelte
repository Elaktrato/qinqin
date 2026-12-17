<script lang="ts">
	// Settings → Features, Practice drills: show or hide each drill that applies to the current workspace's language
	// (the workspace-settings key `practiceDrills`, docs/contracts/drills/switches.json). Setup hides the drills of
	// the study goals the learner did not pick; here each comes back one at a time. Hiding deletes nothing.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { availableDrillIds, deviceStorage } from '#lib/features/practice/applies.ts';
	import { DRILL_NAMES } from '#lib/features/practice/drillNames.ts';
	import { AI_DRILLS, drillsPatch, hiddenDrills } from '#lib/features/practice/drillSwitches.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { confirmLabel } from '#lib/workspace/workspaceDelete.ts';
	import { t } from '#lib/i18n/index.ts';
	import { SectionHeading, SwitchRow } from '#lib/ui/index.ts';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	// The registered drills of the language (the developer harness is not a drill to hide).
	const ids = $derived(
		workspace === null
			? []
			: availableDrillIds(workspace.language, deviceStorage())
					.filter((id) => DRILL_NAMES[id] !== undefined)
					// With the AI switch off the AI drills are not offered at all (Settings → Features → AI features).
					.filter((id) => aiOn(session.features.list) || !AI_DRILLS.includes(id))
	);
	const hidden = $derived(hiddenDrills(workspace?.settings));
	const workspaceName = $derived(workspace === null ? '' : confirmLabel(session.workspaces.list, workspace));
	let saving = $state<string | null>(null);
	let error = $state('');
	// A switch flips itself on a tap: one that was not saved is drawn again from the stored settings.
	let redraw = $state(0);

	async function toggle(id: string, on: boolean): Promise<void> {
		const ws = workspace;
		if (ws === null || saving !== null) {
			redraw++;
			return;
		}
		saving = id;
		error = '';
		try {
			await session.workspaces.setSettings(ws.id, drillsPatch({ [id]: on }));
		} catch (err) {
			error = errorText(err, t('settings.features.saveFailed'));
			redraw++;
		} finally {
			saving = null;
		}
	}
</script>

{#if ids.length > 0}
	<section class="drills" aria-labelledby="settings-drills">
		<SectionHeading id="settings-drills" text={t('settings.features.drills.title')} />
		<p class="hint">{t('settings.features.drills.hint', { workspace: workspaceName })}</p>
		{#key redraw}
			{#each ids as id (id)}
				<SwitchRow
					label={t(DRILL_NAMES[id])}
					checked={!hidden.has(id)}
					disabled={saving !== null}
					onchange={(on) => void toggle(id, on)}
				/>
			{/each}
		{/key}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<style>
	.drills {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-5);
	}
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
</style>
