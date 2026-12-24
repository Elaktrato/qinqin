<script lang="ts">
	// One sound-pair question (drill id `sound-pairs`): a word of a set is played with no text (HearWord) and the
	// learner picks it among the set's two or three words, which differ only in the contrast's sound. Then the right
	// word is marked and each word of the set gets a play button, so the learner can hear them side by side. The
	// component is not remounted between items: a pick counts only for its own question.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import HearWord from '../HearWord.svelte';
	import type { DrillQuestionProps } from '../types';
	import { spoken, type SoundWord } from './data';
	import { HEAR_MODE, isRight, type SoundPairItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const session = useSession();
	const deviceVoice = $derived(readAudioSettings(session.workspaces.current?.settings).deviceVoice);

	const data = $derived(item.data as SoundPairItemData);
	const lang = $derived(studyLang(data.language));
	const right = $derived(spoken(data.target));

	// The pick belongs to its question: when the next one comes, the old pick stops counting in the same render.
	let chosen = $state<{ question: string; value: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.question === data.question ? chosen.value : null);
	const done = $derived(answered || picked !== null);

	function pick(value: string): void {
		if (done) return;
		const word = data.choices.find((w) => spoken(w) === value);
		if (word === undefined) return;
		chosen = { question: data.question, value };
		onAnswer({ mode: HEAR_MODE, grade: isRight(data, word) ? 3 : 1, extra: { asked: right, given: value } });
	}

	/** A word as a choice names it: its reading, with the written word after it where they differ (びょういん 病院). */
	const nameOf = (w: SoundWord): string => (w.reading === undefined ? w.text : `${w.reading} ${w.text}`);
	const choices = $derived(data.choices.map((w) => ({ value: spoken(w), label: nameOf(w) })));
	const correct = $derived(picked === null ? null : picked === right);
</script>

<!-- Stays for the whole question, so an answer does not cut the word off. -->
<HearWord entryId={null} question={data.question} speak={right} lang={data.language} {deviceVoice} />
<p class="ask">{t('practice.soundPairs.ask')}</p>
<ChoiceGrid
	label={t('practice.soundPairs.choices')}
	{choices}
	answered={done}
	{right}
	{picked}
	columns={choices.length === 3 ? 3 : 2}
	big
	{lang}
	onpick={pick}
/>
<p class="feedback" class:bad={correct === false} role="status" aria-live="polite">
	{#if correct === true}
		{t('practice.soundPairs.right', { word: nameOf(data.target) })}
	{:else if correct === false}
		{t('practice.soundPairs.wrong', { word: nameOf(data.target) })}
	{/if}
</p>
{#if done}
	<div class="compare">
		<p class="hint">{t('practice.soundPairs.compare')}</p>
		<ul>
			{#each data.choices as word (spoken(word))}
				<li>
					<span {lang}>{nameOf(word)}</span>
					<PlayButton
						clips={[]}
						speakText={spoken(word)}
						lang={data.language}
						{deviceVoice}
						label={nameOf(word)}
					/>
				</li>
			{/each}
		</ul>
	</div>
{/if}

<style>
	.ask,
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}
	.feedback {
		min-height: 1.4rem;
		margin: 0;
		font-weight: var(--weight-strong);
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
	.compare {
		display: grid;
		gap: var(--space-1);
	}
	.compare ul {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.compare li {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
</style>
