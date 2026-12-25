<script lang="ts">
	// The entry page's example sentences: the entry's sentences with their actions (EntrySentences), what the last
	// action said, and the AI examples (#186).
	import type { Entry, Sentence } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import AiExamples from './examples/AiExamples.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import ExampleActions from './examples/ExampleActions.svelte';
	import { aiLabel } from './examples/examples';
	import type { EntrySentences } from './entrySentences.svelte';
	import Sentences from './Sentences.svelte';
	import TranslationEditor from './TranslationEditor.svelte';

	let {
		entry,
		sentenceActions,
		providerNames
	}: {
		entry: Entry;
		sentenceActions: EntrySentences;
		/** The AI providers' names, for the "AI-written" label. */
		providerNames: ReadonlyMap<string, string>;
	} = $props();
	const session = useSession();
</script>

<Sentences
	sentences={entry.sentences}
	language={entry.language}
	term={entry.written}
	aiLabelOf={(mark) => aiLabel(mark, providerNames)}
>
	{#snippet actions(sentence: Sentence, id: string)}
		<ExampleActions describedBy={id} onremove={(reason) => sentenceActions.removeAi(sentence, reason)} />
	{/snippet}
	{#snippet ownActions(sentence: Sentence, id: string)}
		<Button variant="plain" aria-describedby={id} onclick={() => void sentenceActions.makeReadCard(sentence)}>
			{t('entry.sentences.readCard')}
		</Button>
		<Button variant="plain" aria-describedby={id} onclick={() => void sentenceActions.removeOwn(sentence)}>
			{t('entry.sentences.remove')}
		</Button>
	{/snippet}
	{#snippet ownTranslation(sentence: Sentence)}
		<TranslationEditor entryId={sentence.entryId} {sentence} onsaved={sentenceActions.translated} />
	{/snippet}
</Sentences>
{#if sentenceActions.readNote}<p class="read-note" role="status">{sentenceActions.readNote}</p>{/if}
{#if sentenceActions.exampleError}<p class="example-error" role="alert">
		{sentenceActions.exampleError}
	</p>{/if}
<!-- The AI examples are not offered while the learner's AI switch is off (Settings → Features). Without an AI key
     AiExamples still shows drafts already waiting, with no Generate. -->
{#if aiOn(session.features.list)}{#key entry.id}<AiExamples {entry} onkept={sentenceActions.add} />{/key}{/if}

<style>
	.example-error {
		margin: 0;
		color: var(--readable-bad);
	}

	.read-note {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
</style>
