<script lang="ts">
	// One similar-words question (drill id `similar-words`): an example sentence with a gap and its translation, and the
	// group's two to four words to choose from; only one fits. Then the sentence is shown filled in (with a play button),
	// and the whole group side by side: each word's gloss, the note on when to use which and an example per word. The
	// component is not remounted between items: a pick counts only for its own question.
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { pick } from './data';
	import { CHOOSE_MODE, rightWord, sentenceOf, wordIn, type SimilarItemData } from './items';
	import SimilarCompare from './SimilarCompare.svelte';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const session = useSession();
	const deviceVoice = $derived(readAudioSettings(session.workspaces.current?.settings).deviceVoice);

	const data = $derived(item.data as SimilarItemData);
	const lang = $derived(studyLang(data.language));
	const right = $derived(rightWord(data));
	const sentence = $derived(sentenceOf(data.group, data.example, data.language));
	const meaning = $derived(pick(data.group.examples[data.example].meaning, getLanguage()));

	// The pick belongs to its question: when the next one comes, the old pick stops counting in the same render.
	let chosen = $state<{ question: string; value: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.question === data.question ? chosen.value : null);
	const done = $derived(answered || picked !== null);

	function choose(value: string): void {
		if (done || !data.order.includes(value)) return;
		chosen = { question: data.question, value };
		onAnswer({ mode: CHOOSE_MODE, grade: value === right ? 3 : 1, extra: { asked: right, given: value } });
	}

	const choices = $derived(
		data.order.map((text) => {
			const w = data.group.words.find((x) => x.text === text);
			return { value: text, label: w === undefined ? text : wordIn(w, data.language) };
		})
	);
	const correct = $derived(picked === null ? null : picked === right);
	const filled = $derived(`${sentence.before}${sentence.fill}${sentence.after}`);
</script>

<p class="ask">{t('practice.similarWords.ask')}</p>
<p class="sentence">
	<span {lang}>
		{#if done}{sentence.before}<mark>{sentence.fill}</mark>{sentence.after}{:else}{sentence.before}<span
				class="gap"
				aria-label={t('practice.similarWords.gap')}
			>
				＿＿
			</span>{sentence.after}{/if}
	</span>
	{#if done}<PlayButton clips={[]} speakText={filled} lang={data.language} {deviceVoice} label={filled} />{/if}
</p>
{#if meaning !== ''}<p class="meaning">{meaning}</p>{/if}
<ChoiceGrid
	label={t('practice.similarWords.choices')}
	{choices}
	answered={done}
	{right}
	{picked}
	columns={choices.length === 3 ? 3 : 2}
	big
	{lang}
	onpick={choose}
/>
<p class="feedback" class:bad={correct === false} role="status" aria-live="polite">
	{#if correct !== null}{correct ? t('practice.similarWords.right') : t('practice.similarWords.wrong')}{/if}
</p>
{#if done}
	<SimilarCompare group={data.group} language={data.language} />
{/if}

<style>
	.ask,
	.meaning {
		margin: 0;
		color: var(--readable-muted);
	}
	.sentence {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0 var(--space-1);
	}
	.gap {
		color: var(--readable-muted);
	}
	mark {
		background: none;
		color: inherit;
		font-weight: var(--weight-strong);
		box-shadow: inset 0 -2px 0 var(--line);
	}
	.feedback {
		min-height: 1.4rem;
		margin: 0;
		font-weight: var(--weight-strong);
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
</style>
