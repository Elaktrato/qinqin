<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import {
		conjugationFamiliesOf,
		conjugationFamilyPatch,
		enabledFamilies,
		hasConjugationSettings,
		tableLanguage
	} from '#lib/exercises/conjugationSettings.ts';
	import type { Tense } from '#lib/entry/inflection.ts';
	import { tenseLabel } from '#lib/entry/tenseLabels.ts';
	import { familyLabel } from '#lib/features/practice/conjugation/labels.ts';
	import Section from '#lib/ui/Section.svelte';

	// Settings > Study > Conjugation (#178): one switch per form family of the conjugation drill (Practice): a
	// Japanese workspace's form families, a German, Spanish, Portuguese, Russian or Lithuanian workspace's tenses. Stored in the workspace's settings (`conjugation.families`, synced, part of a backup); the
	// rules are lib/exercises/conjugationSettings.ts and docs/contracts/conjugation/.
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const language = $derived(workspace?.language ?? '');
	const tables = $derived(tableLanguage(language) !== null);
	const families = $derived(conjugationFamiliesOf(language));
	const on = $derived(enabledFamilies(workspace?.settings, language));
	const label = (family: string) => (tables ? tenseLabel(language, family as Tense) : familyLabel(family));
	let pending = $state<Partial<Record<string, boolean>>>({});
	let error = $state('');

	async function change(family: string, value: boolean): Promise<void> {
		if (!workspace) return;
		error = '';
		pending = { ...pending, [family]: value };
		try {
			await session.workspaces.setSettings(workspace.id, conjugationFamilyPatch(family, value));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = { ...pending, [family]: undefined };
		}
	}
</script>

{#if workspace && hasConjugationSettings(workspace.language)}
	<Section title={t('settings.conjugation.title')}>
		<p class="note">{tables ? t('settings.conjugation.introTables') : t('settings.conjugation.intro')}</p>
		<p class="note">{tables ? t('settings.conjugation.laterTables') : t('settings.conjugation.later')}</p>
		{#each families as family (family)}
			<label data-conjugation-family={family}>
				<input
					type="checkbox"
					checked={pending[family] ?? on.includes(family)}
					onchange={(e) => change(family, e.currentTarget.checked)}
				/>
				<span>{label(family)}</span>
			</label>
		{/each}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		overflow-wrap: anywhere;
	}
	.note {
		margin: 0 0 var(--space-2);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
