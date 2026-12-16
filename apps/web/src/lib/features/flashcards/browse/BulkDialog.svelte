<script lang="ts">
	// The dialogs of the card browser's bulk bar (#305): move, add or remove a tag, reset, delete, and saving the
	// filters under a name. The fields live in BulkDialogState; confirming is the browser's (`onconfirm`).
	import { t } from '#lib/i18n/index.ts';
	import { Button, Dialog, Field, Select } from '#lib/ui/index.ts';
	import { dialogConfirm, dialogTitle } from './browseView';
	import type { BulkDialogState } from './bulkDialog.svelte';

	interface Props {
		dialog: BulkDialogState;
		/** How many cards are chosen. */
		count: number;
		decks: readonly { id: string; name: string }[];
		/** The tags of the chosen cards (the ones Remove tag offers). */
		chosenTags: readonly string[];
		onconfirm: () => void;
	}

	let { dialog, count, decks, chosenTags, onconfirm }: Props = $props();
</script>

{#if dialog.kind !== null}
	<Dialog bind:open={dialog.open} title={dialogTitle(dialog.kind, count)} onclose={() => dialog.close()}>
		<form
			id="browse-dialog"
			onsubmit={(e) => {
				e.preventDefault();
				onconfirm();
			}}
		>
			{#if dialog.kind === 'move'}
				<Select
					label={t('flashcards.browse.move.deck')}
					bind:value={dialog.moveTarget}
					options={[
						{ value: '', label: t('flashcards.deck.chooseDeck') },
						...decks.map((d) => ({ value: d.id, label: d.name }))
					]}
				/>
			{:else if dialog.kind === 'tag'}
				<Field
					label={t('flashcards.browse.tag.label')}
					bind:value={dialog.tagInput}
					hint={t('flashcards.browse.tag.hint')}
					error={dialog.tagError}
					autocomplete="off"
				/>
			{:else if dialog.kind === 'untag'}
				<Select
					label={t('flashcards.browse.tag.label')}
					bind:value={dialog.tagInput}
					error={dialog.tagError}
					options={[
						{ value: '', label: t('flashcards.browse.tag.choose') },
						...chosenTags.map((tag) => ({ value: tag, label: tag }))
					]}
				/>
			{:else if dialog.kind === 'reset'}
				<p>{t('flashcards.browse.reset.text', { count })}</p>
			{:else if dialog.kind === 'delete'}
				<p>{t('flashcards.browse.delete.text', { count })}</p>
			{:else if dialog.kind === 'save'}
				<Field
					label={t('flashcards.browse.saved.name')}
					bind:value={dialog.saveName}
					error={dialog.saveError}
					autocomplete="off"
					maxlength={60}
				/>
			{/if}
		</form>
		{#snippet actions()}
			<Button onclick={() => dialog.close()}>{t('common.action.cancel')}</Button>
			<Button
				variant="primary"
				tone={dialog.kind === 'delete' ? 'danger' : 'default'}
				type="submit"
				form="browse-dialog"
				disabled={(dialog.kind === 'move' && dialog.moveTarget === '') ||
					(dialog.kind === 'untag' && dialog.tagInput === '')}
			>
				{dialogConfirm(dialog.kind ?? 'save', count)}
			</Button>
		{/snippet}
	</Dialog>
{/if}
