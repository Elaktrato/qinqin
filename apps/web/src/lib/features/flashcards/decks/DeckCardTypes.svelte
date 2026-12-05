<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { cleanCardTypes, type DeckSettings } from '#lib/studycore/deckSettings.ts';
	import { saveDeckCardTypes } from '../commands/decks';
	import type { OptInKind } from '#lib/studycore/types.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	interface Props {
		/** The workspace the deck belongs to (the shown data's): the write goes there (#174). */
		workspaceId: number | null;
		deckId: string;
		deckName: string;
		/** The deck's stored switches (`deckcfg:` row); none when absent. */
		cardTypes: readonly OptInKind[];
		onSaved?: (settings: DeckSettings) => void;
	}

	let { workspaceId, deckId, deckName, cardTypes, onSaved }: Props = $props();

	// The card type names and the setup's one-line descriptions (every opt-in kind, #135 adds Listening, #229 Dictation, #136 Speaking).
	const OPTIONS: { kind: OptInKind; label: string; info: string }[] = [
		{ kind: 'reverse', label: t('study.cardType.reverse'), info: t('study.setup.info.reverse') },
		{ kind: 'cloze', label: t('study.cardType.cloze'), info: t('study.setup.info.cloze') },
		{ kind: 'listening', label: t('study.cardType.listening'), info: t('study.setup.info.listening') },
		{ kind: 'dictation', label: t('study.cardType.dictation'), info: t('study.setup.info.dictation') },
		{ kind: 'speaking', label: t('study.cardType.speaking'), info: t('study.setup.info.speaking') }
	];

	let saving = $state(false);
	let error = $state('');
	// The switches as the learner sees them while a write is in flight.
	let pending = $state<OptInKind[] | null>(null);
	const shown = $derived(pending ?? cleanCardTypes(cardTypes));

	async function toggle(kind: OptInKind): Promise<void> {
		const ws = workspaceId;
		if (saving || ws === null) return;
		const next = shown.includes(kind) ? shown.filter((k) => k !== kind) : [...shown, kind];
		saving = true;
		error = '';
		pending = cleanCardTypes(next);
		try {
			const saved = await saveDeckCardTypes(session.study, ws, deckId, next);
			onSaved?.(saved);
		} catch (err) {
			error = errorText(err, t('study.deckTypes.saveFailed'));
		} finally {
			pending = null;
			saving = false;
		}
	}
</script>

<fieldset class="switches" aria-label={t('study.deckTypes.label', { deck: deckName })}>
	{#each OPTIONS as option (option.kind)}
		<label class="switch">
			<input
				type="checkbox"
				checked={shown.includes(option.kind)}
				disabled={saving}
				onchange={() => void toggle(option.kind)}
			/>
			<span>{option.label}</span>
			<span class="info">{option.info}</span>
		</label>
	{/each}
	{#if error}
		<p class="error" role="alert">{error}</p>
	{/if}
</fieldset>

<style>
	.switches {
		margin: 0;
		padding: 0;
		display: grid;
		font-size: var(--font-size-s);
	}

	.switch {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
		min-height: var(--hit);
		padding-block: var(--space-1);
	}

	.switch + .switch {
		border-top: 1px solid var(--hair);
	}

	.info {
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
