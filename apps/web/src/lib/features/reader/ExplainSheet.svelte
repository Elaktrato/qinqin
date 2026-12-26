<script lang="ts">
	import { grammarHref } from '#lib/features/grammar/route.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button, Sheet } from '#lib/ui/index.ts';
	import type { SentenceExplainer } from './sentenceExplainer.svelte';

	// Explain this sentence (docs/contracts/explain/README.md): the sentence, its translation, its words one by one
	// (reading, meaning here, role) and its grammar points, each with a link to the installed lesson that teaches it.
	// Written by the learner's AI provider and saved on the server: the note under it says whether this one was saved
	// before (nothing spent), and Ask again writes a new one.
	let { explainer, returnFocus }: { explainer: SentenceExplainer; returnFocus?: () => HTMLElement | null } = $props();

	const answer = $derived(explainer.answer);
	// A word's reading follows the workspace's romanisation setting (#284), as everywhere else.
	const roman = useRomanisation();
	// The sentence's lang attribute (zh-Hans/zh-Hant select glyphs); '' leaves the page's.
	const textLang = $derived(explainer.textLang || undefined);
</script>

<Sheet
	open
	title={t('reader.explain.title')}
	label={t('reader.explain.title')}
	onclose={() => explainer.close()}
	{returnFocus}
>
	<div class="explain">
		<p class="sentence" lang={textLang}>{explainer.sentence}</p>
		<div class="state" aria-live="polite">
			{#if explainer.busy}
				<p class="hint">{t('reader.explain.working')}</p>
			{:else if explainer.error}
				<p class="error">{explainer.error}</p>
				<Button onclick={() => explainer.retry()}>{t('reader.explain.retry')}</Button>
			{/if}
		</div>
		{#if answer && !explainer.busy}
			<p class="translation">{answer.translation}</p>
			<h3>{t('reader.explain.words')}</h3>
			<ol class="words">
				{#each answer.words as word, i (i)}
					<li>
						<span class="text" lang={textLang}>{word.text}</span>
						{#if roman.text(word.reading, explainer.language)}<span class="reading">
								{roman.text(word.reading, explainer.language)}
							</span>{/if}
						<span class="meaning">{word.meaning}</span>
						{#if word.role}<span class="role">{word.role}</span>{/if}
					</li>
				{/each}
			</ol>
			{#if answer.grammar.length > 0}
				<h3>{t('reader.explain.grammar')}</h3>
				<ul class="grammar">
					{#each answer.grammar as point, i (i)}
						<li>
							<strong>{point.point}</strong>
							<p>{point.note}</p>
							{#if point.pack && point.lesson}
								<a href={grammarHref({ view: 'lesson', pack: point.pack, lesson: point.lesson })}>
									{t('reader.explain.lesson', { title: point.title })}
								</a>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
			<p class="note">
				{answer.saved
					? t('reader.explain.saved', { model: answer.model })
					: t('reader.explain.written', { model: answer.model })}
			</p>
			<Button onclick={() => explainer.again()}>{t('reader.explain.again')}</Button>
		{/if}
	</div>
</Sheet>

<style>
	.explain {
		display: grid;
		gap: var(--space-3);
	}
	.sentence {
		margin: 0;
		font-size: var(--font-size-l);
		line-height: 1.6;
	}
	.translation {
		margin: 0;
		color: var(--readable-muted);
	}
	.hint,
	.note {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		margin: 0;
		color: var(--danger);
	}
	h3 {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-m);
	}
	.words,
	.grammar {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.words li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-2);
		padding-bottom: var(--space-2);
		border-bottom: 1px solid var(--line);
	}
	.words .text {
		font-size: var(--font-size-l);
		font-weight: 700;
	}
	.reading,
	.role {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.role {
		flex-basis: 100%;
	}
	.grammar p {
		margin: var(--space-1) 0;
	}
</style>
