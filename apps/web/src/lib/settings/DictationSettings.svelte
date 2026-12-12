<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { useSession } from '#lib/context/context.ts';
	import {
		MAX_FREE_REPLAYS,
		dictationPatch,
		readDictationSettings,
		type DictationSettings
	} from '#lib/features/flashcards/cards/dictation.ts';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';

	// Settings > Study > Dictation (#229): play slowly (0.75×, off by default) and the replays before the answer that do
	// not count as a hint (3 by default, 0–10). Stored in the workspace's settings (synced, part of a backup), a member
	// at a time by merge patch; the rules are lib/features/flashcards/cards/dictation.ts and cards/dictation.json.
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const settings = $derived(readDictationSettings(workspace?.settings));
	let pending = $state<Partial<DictationSettings>>({});
	let error = $state('');

	const REPLAY_OPTIONS = Array.from({ length: MAX_FREE_REPLAYS + 1 }, (_, n) => ({
		value: String(n),
		label: formatNumber(n)
	}));

	async function change<K extends keyof DictationSettings>(member: K, value: DictationSettings[K]): Promise<void> {
		if (!workspace || value === settings[member]) return;
		error = '';
		pending = { ...pending, [member]: value };
		try {
			await session.workspaces.setSettings(workspace.id, dictationPatch(member, value));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = { ...pending, [member]: undefined };
		}
	}
</script>

{#if workspace}
	<Section title={t('settings.dictation.title')} level={4}>
		<p class="note">{t('settings.dictation.intro')}</p>
		<div class="switch" data-dictation-setting="slow">
			<label>
				<input
					type="checkbox"
					checked={pending.slow ?? settings.slow}
					onchange={(e) => change('slow', e.currentTarget.checked)}
				/>
				{t('settings.dictation.slow')}
			</label>
			<p class="note">{t('settings.dictation.slowNote')}</p>
		</div>
		<div class="replays" data-dictation-setting="freeReplays">
			<Select
				label={t('settings.dictation.freeReplays')}
				hint={t('settings.dictation.freeReplaysNote')}
				options={REPLAY_OPTIONS}
				value={String(pending.freeReplays ?? settings.freeReplays)}
				onchange={(e) => change('freeReplays', Number(e.currentTarget.value))}
			/>
		</div>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.switch,
	.replays {
		margin-bottom: var(--space-2);
		max-width: 32rem;
	}
	label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--hit);
		font-weight: var(--weight-strong);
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
