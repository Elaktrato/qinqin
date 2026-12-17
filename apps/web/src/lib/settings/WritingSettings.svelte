<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import {
		hasWritingCards,
		readWritingSettings,
		writingPatch,
		type WritingAnswer
	} from '#lib/features/flashcards/cards/writingTyped.ts';
	import RadioList from '#lib/ui/RadioList.svelte';
	import Section from '#lib/ui/Section.svelte';

	// Settings > Study > Writing cards: draw the characters on the pad (the default) or type the word with a keyboard
	// or an input method (accessibility check item 8). Stored in the workspace's settings (synced, part of a backup);
	// the rules are lib/features/flashcards/cards/writingTyped.ts and cards/writing-typed.json. Only for a language
	// with writing cards (Chinese, Japanese).
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const settings = $derived(readWritingSettings(workspace?.settings));
	let pending = $state<WritingAnswer | null>(null);
	let error = $state('');

	async function change(value: string): Promise<void> {
		const answer: WritingAnswer = value === 'type' ? 'type' : 'draw';
		if (!workspace || answer === settings.answer) return;
		error = '';
		pending = answer;
		try {
			await session.workspaces.setSettings(workspace.id, writingPatch(answer));
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			pending = null;
		}
	}
</script>

{#if workspace && hasWritingCards(workspace.language)}
	<Section title={t('settings.writing.title')}>
		<div class="answer" data-writing-setting="answer">
			<RadioList
				label={t('settings.writing.title')}
				value={pending ?? settings.answer}
				options={[
					{ value: 'draw', label: t('settings.writing.draw'), sub: t('settings.writing.drawNote') },
					{ value: 'type', label: t('settings.writing.type'), sub: t('settings.writing.typeNote') }
				]}
				onchange={(value) => void change(value)}
			/>
		</div>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</Section>
{/if}

<style>
	.answer {
		max-width: 32rem;
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
