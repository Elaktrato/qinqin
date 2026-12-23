<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { IPA_CARDS_MODES, ipaCardsPatch, readIpaCards, type IpaCardsMode } from '#lib/languages/ipaCards.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import Section from '#lib/ui/Section.svelte';

	// Settings > Reading aids > IPA on cards (#745): a Portuguese or Spanish (#207) word's IPA on its cards, with the answer (the default)
	// or never. Only for a language whose profile has `ipa`. Stored in the workspace's settings (synced, part of a
	// backup); the one rule is lib/languages/ipaCards.ts.
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const shown = $derived(profileOf(workspace?.language ?? '').ipa);
	const stored = $derived(readIpaCards(workspace?.settings));
	let pending = $state<IpaCardsMode | null>(null);
	let error = $state('');

	const LABELS: Record<IpaCardsMode, string> = {
		back: t('settings.ipaCards.back'),
		never: t('settings.ipaCards.never')
	};

	async function change(mode: IpaCardsMode): Promise<void> {
		if (!workspace) return;
		error = '';
		pending = mode;
		try {
			await session.workspaces.setSettings(workspace.id, ipaCardsPatch(mode));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = null;
		}
	}
</script>

{#if workspace && shown}
	<Section title={t('settings.ipaCards.title')}>
		<fieldset class="type">
			<legend>{t('settings.ipaCards.legend')}</legend>
			<div class="modes">
				{#each IPA_CARDS_MODES as mode (mode)}
					<label>
						<input
							type="radio"
							name="ipa-cards"
							value={mode}
							checked={(pending ?? stored) === mode}
							onchange={() => change(mode)}
						/>
						{LABELS[mode]}
					</label>
				{/each}
			</div>
			<p class="note">{t('settings.ipaCards.note')}</p>
		</fieldset>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.type {
		margin: 0 0 var(--space-2);
		padding: 0;
		border: 0;
	}
	legend {
		padding: 0;
		font-weight: var(--weight-strong);
	}
	.modes {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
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
	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
