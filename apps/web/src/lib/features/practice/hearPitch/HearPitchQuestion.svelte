<script lang="ts">
	// One hear-the-pitch question (contract 192): a Japanese word is played with no text (HearWord) and the learner
	// picks its pattern among those of its mora count, each drawn as the pitch-accent lines draw a reading (#281: a line
	// over the high morae, a hook where the pitch drops, a slot for a particle after the word) over blank morae. A tap
	// answers. Then the word, its reading and its pitch line with the pack's credit, the right pattern marked; heiban and
	// odaka count for each other, with a line saying why (they differ only on a following particle). The component is
	// not remounted between items.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { getEntryAudio, type AudioClip } from '#lib/api/audio.ts';
	import { headwordClips } from '#lib/audio/button.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import PitchAccentLine from '#lib/aids/PitchAccentLine.svelte';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { useSession } from '#lib/context/context.ts';
	import type { ReadingPitch } from '#lib/pitch/answer.ts';
	import { pitchKindName as kindName, pitchLine } from '#lib/pitch/lines.ts';
	import { pattern } from '#lib/pitch/pitch.ts';
	import HearWord from '../HearWord.svelte';
	import type { DrillQuestionProps } from '../types';
	import { checkPitch, choicesOf, HEAR_MODE, type PitchCheck, type PitchChoice } from './answer';
	import type { PitchItemData } from './words';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const session = useSession();
	const settings = $derived(session.workspaces.current?.settings);
	const deviceVoice = $derived(readAudioSettings(settings).deviceVoice);

	const data = $derived(item.data as PitchItemData);
	const word = $derived(data.words[data.next] ?? data.words[0]);
	const n = $derived(word.morae.length);
	const textLang = $derived(studyLang(word.language));
	const choices = $derived(choicesOf(n));

	let result = $state<PitchCheck | null>(null);
	let clips = $state.raw<AudioClip[]>([]);
	const hidden = $derived(result === null && !answered);

	// A new word: the component is not remounted, so it forgets the last answer itself.
	$effect(() => {
		const id = word.entryId;
		result = null;
		clips = [];
		void getEntryAudio(session.caches.audio, id).then(
			(res) => {
				if (word.entryId === id) clips = headwordClips(res);
			},
			() => {}
		);
	});

	function choose(choice: PitchChoice): void {
		if (answered || result !== null) return;
		result = checkPitch(choice.downstep, word);
		onAnswer({ mode: HEAR_MODE, grade: result.grade });
	}

	/** The word's pitch as the pitch-accent lines take it (after the answer). */
	const readings = $derived<ReadingPitch[]>([
		{
			reading: word.reading,
			morae: word.morae,
			accents: word.downsteps.flatMap((d) => {
				const p = pattern(n, d);
				return p === null ? [] : [{ downstep: d, kind: p.kind, pattern: p.pattern }];
			}),
			source: word.source
		}
	]);

	const blank = $derived(word.morae.map(() => '○'));
	const nameOf = (c: PitchChoice): string =>
		c.downstep === 0
			? t('practice.hearPitch.choice', { kind: kindName(c.kind), drop: t('study.aids.pitch.noDrop') })
			: t('practice.hearPitch.choice', {
					kind: kindName(c.kind),
					drop: t('study.aids.pitch.dropAfter', { n: c.downstep })
				});
	const rightOf = (c: PitchChoice): boolean => word.downsteps.includes(c.downstep);
	const rightNames = $derived(choices.filter(rightOf).map(nameOf).join(t('practice.hearPitch.or')));
</script>

{#if hidden}
	<HearWord entryId={word.entryId} speak={word.speak} lang={word.language} {deviceVoice} />
{:else}
	<div class="word">
		<p class="written" lang={textLang}>{word.written}</p>
		<PlayButton {clips} speakText={word.speak} lang={word.language} {deviceVoice} label={word.written} />
	</div>
	<PitchAccentLine {readings} />
{/if}
<p class="ask">{t('practice.hearPitch.ask', { count: n })}</p>

<ul class="choices" aria-label={t('practice.hearPitch.choices')}>
	{#each choices as choice (choice.downstep)}
		{@const line = pitchLine(blank, choice.pattern)}
		{@const chosen = result?.chosen === choice.downstep}
		{@const right = !hidden && rightOf(choice)}
		<li>
			<button
				type="button"
				class="choice"
				class:chosen
				class:right
				class:wrong={chosen && result !== null && !result.correct}
				aria-pressed={chosen}
				aria-disabled={!hidden}
				aria-label={nameOf(choice)}
				data-downstep={choice.downstep}
				data-right={right ? 'true' : undefined}
				onclick={() => choose(choice)}
			>
				{#if line}
					<span class="line" aria-hidden="true">
						{#each line.morae as mora, i (i)}<span
								class="mora"
								class:high={mora.high}
								class:drop={mora.drop}
							>
								{mora.text}
							</span>{/each}<span class="particle" class:high={line.particleHigh}></span>
					</span>
				{/if}
				<span class="kind" aria-hidden="true">
					{kindName(
						choice.kind
					)}{#if right}&nbsp;✓{:else if chosen && result !== null && !result.correct}&nbsp;✗{/if}
				</span>
			</button>
		</li>
	{/each}
</ul>

<p class="feedback" class:bad={result !== null && !result.correct} role="status" aria-live="polite">
	{#if result !== null}
		{#if !result.correct}
			{t('practice.hearPitch.wrong', { answer: rightNames })}
		{:else if result.alike}
			{t('practice.hearPitch.alike', { answer: rightNames })}
		{:else}
			{t('practice.hearPitch.right', { answer: rightNames })}
		{/if}
	{/if}
</p>

<style>
	.word {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.written {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-xxl) * 1.25);
		line-height: 1.1;
	}
	.ask {
		margin: 0;
	}
	.choices {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.choice {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		min-width: 5rem;
		min-height: var(--hit);
		padding: var(--space-2);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.choice[aria-disabled='true'] {
		cursor: default;
	}
	.choice:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.choice.right {
		border: 2px solid var(--good);
	}
	.choice.wrong {
		border: 2px solid var(--bad);
	}
	.line {
		display: inline-flex;
		align-items: flex-end;
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		line-height: 1;
	}
	.mora {
		position: relative;
		padding-top: calc(var(--space-1) / 2);
		border-top: 2px solid transparent;
	}
	.mora.high {
		border-top-color: currentColor;
	}
	.mora.drop::after {
		content: '';
		position: absolute;
		top: -2px;
		inset-inline-end: -1px;
		height: 0.5em;
		border-inline-end: 2px solid currentColor;
	}
	.particle {
		align-self: stretch;
		width: 0.6em;
		border-top: 2px dashed transparent;
	}
	.particle.high {
		border-top-color: currentColor;
	}
	.kind {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.feedback {
		min-height: 1.4rem;
		margin: 0;
		font-weight: var(--weight-strong);
	}
	.feedback.bad {
		color: var(--readable-bad);
	}
	@media (forced-colors: active) {
		.choice.right,
		.choice.wrong {
			border: 2px solid Highlight;
		}
	}
</style>
