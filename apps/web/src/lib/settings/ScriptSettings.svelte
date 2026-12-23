<script lang="ts">
	// Settings > Reading aids > Chinese characters: simplified or traditional (the workspace's `script` setting,
	// lib/languages/hanScript.ts), the course's first choice. A Chinese workspace only. The course shows its
	// characters, words and texts in it.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import {
		HAN_SCRIPTS,
		hanScriptPatch,
		hasHanScript,
		readHanScript,
		type HanScript
	} from '#lib/languages/hanScript.ts';
	import { browserStorage, saveVariant } from '#lib/features/reader/prefs.ts';
	import Section from '#lib/ui/Section.svelte';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const stored = $derived(readHanScript(workspace?.settings));
	let pending = $state<HanScript | null>(null);
	let error = $state('');

	const LABELS: Record<HanScript, string> = {
		simplified: t('settings.script.simplified'),
		traditional: t('settings.script.traditional')
	};

	async function change(script: HanScript): Promise<void> {
		if (!workspace) return;
		error = '';
		pending = script;
		try {
			await session.workspaces.setSettings(workspace.id, hanScriptPatch(script));
			// The Reader on this device follows the choice too (it keeps its own switch afterwards).
			saveVariant(browserStorage(), script);
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = null;
		}
	}
</script>

{#if workspace && hasHanScript(workspace.language)}
	<Section title={t('settings.script.title')}>
		<p class="note intro">{t('settings.script.intro')}</p>
		<fieldset class="scripts">
			<legend class="visually-hidden">{t('settings.script.title')}</legend>
			{#each HAN_SCRIPTS as script (script)}
				<label>
					<input
						type="radio"
						name="han-script"
						value={script}
						checked={(pending ?? stored) === script}
						onchange={() => change(script)}
					/>
					{LABELS[script]}
				</label>
			{/each}
		</fieldset>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.scripts {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
		margin: 0;
		padding: 0;
		border: 0;
	}
	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
	}
	.note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.intro {
		margin-bottom: var(--space-3);
	}
	.visually-hidden {
		position: absolute;
		inline-size: 1px;
		block-size: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
