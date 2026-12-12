<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { cleanCardTypes, type DeckSettings } from '#lib/studycore/deckSettings.ts';
	import { saveDeckCardTypes } from '../commands/decks';
	import type { OptInKind } from '#lib/studycore/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { CheckGrid } from '#lib/ui/index.ts';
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

	// The opt-in card kinds as a checkbox grid (every opt-in kind, #135 adds Listening, #229 Dictation, #136 Speaking;
	// v0.11.0 DeckSettings board, #360: what each makes is in Settings → Study).
	const OPTIONS: { kind: OptInKind; label: string }[] = [
		{ kind: 'reverse', label: t('study.cardType.reverse') },
		{ kind: 'cloze', label: t('study.cardType.cloze') },
		{ kind: 'listening', label: t('study.cardType.listening') },
		{ kind: 'dictation', label: t('study.cardType.dictation') },
		{ kind: 'speaking', label: t('study.cardType.speaking') }
	];

	let saving = $state(false);
	let error = $state('');
	// The switches as the learner sees them while a write is in flight.
	let pending = $state<OptInKind[] | null>(null);
	const shown = $derived(pending ?? cleanCardTypes(cardTypes));

	async function change(values: string[]): Promise<void> {
		const ws = workspaceId;
		if (saving || ws === null) return;
		// The stored order, the newly ticked kind last.
		const next = [
			...shown.filter((k) => values.includes(k)),
			...(values.filter((v) => !shown.includes(v as OptInKind)) as OptInKind[])
		];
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

<CheckGrid
	label={t('study.deckTypes.label', { deck: deckName })}
	values={[...shown]}
	options={OPTIONS.map((o) => ({ value: o.kind, label: o.label, disabled: saving }))}
	onchange={(values) => void change(values)}
/>
{#if error}
	<p class="error" role="alert">{error}</p>
{/if}

<style>
	.error {
		margin: var(--space-2) 0 0;
		color: var(--readable-bad);
	}
</style>
