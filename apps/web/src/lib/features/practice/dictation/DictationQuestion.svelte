<script lang="ts">
	// One sentence dictation (docs/contracts/dictation/): the saved sentence is played (once on its own where the
	// browser allows, then Play and Slower) and the learner types what they hear. Check marks each word heard or
	// missed (check.ts) and grades the item; the words missed bring their cards forward (study/sooner.json). The
	// component is not remounted between items: the field keeps the focus and is empty for the next sentence. No
	// reading is shown, so hidden romanisation stays hidden.
	import { tick, untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { segmentWithReadings } from '#lib/api/segment.ts';
	import type { SegmentMatch } from '#lib/api/types.ts';
	import { activate, buttonState } from '#lib/audio/button.ts';
	import { hasDeviceVoice } from '#lib/audio/player.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { probeVoice } from '#lib/native/speech.ts';
	import { useSession } from '#lib/context/context.ts';
	import { soonerCards } from '#lib/studycore/commands/sooner.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { checkDictation, normaliseDictationText, type DictationCheck } from './check';
	import { DICTATION_MODE, type DictationItemData } from './dictationDrill';

	/** Slow playback, as the dictation cards' (#229). */
	const SLOW = 0.75;

	let { item, answered, onAnswer, onNext }: DrillQuestionProps = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const language = $derived(workspace?.language ?? '');
	const textLang = $derived(studyLang(language));
	const deviceVoice = $derived(readAudioSettings(workspace?.settings).deviceVoice);
	const sentence = $derived((item.data as DictationItemData).sentence);

	let voiceAvailable = $state(false);
	const voice = $derived(
		buttonState({
			clips: [],
			speakText: sentence.text,
			deviceVoice,
			voiceAvailable,
			ai: session.aiVoice.on,
			natural: session.naturalVoice.usable(language)
		})
	);

	let typed = $state('');
	let result = $state.raw<DictationCheck | null>(null);
	let checking = $state(false);
	let problem = $state('');
	let sooner = $state(0);
	let playing = $state(false);
	let field = $state<HTMLInputElement | HTMLTextAreaElement | undefined>();
	let segments: Promise<SegmentMatch[]> = Promise.resolve([]);

	const words = $derived(result === null ? [] : result.pieces.filter((p) => p.heard !== null));
	const right = $derived(words.filter((p) => p.heard === true).length);
	const feedback = $derived.by(() => {
		if (result === null) return '';
		const line =
			right === words.length
				? t('practice.dictation.allRight')
				: t('practice.dictation.someRight', { right: String(right), total: String(words.length) });
		return sooner > 0 ? `${line} ${t('practice.dictation.sooner', { count: sooner })}` : line;
	});

	$effect(() => {
		const lang = language;
		void probeVoice(lang).then(() => (voiceAvailable = hasDeviceVoice(lang)));
	});

	// A new sentence: forget the last answer, start cutting it into words (the check waits for it; offline it is
	// cut by characters and spaces) and give the field the focus when nothing has it. Only the item is read here:
	// a voice that turns up later must not wipe an answer.
	let autoPlayed = false;
	$effect(() => {
		void item.key;
		untrack(() => {
			typed = '';
			result = null;
			checking = false;
			problem = '';
			sooner = 0;
			autoPlayed = false;
			segments = segmentWithReadings(language, sentence.text).catch(() => []);
			void tick().then(() => {
				const active = document.activeElement;
				if (active === null || active === document.body) field?.focus();
			});
		});
	});

	// Play each sentence once on its own, as soon as a voice can (the device voice is known a moment later), unless
	// the learner has started typing or checked.
	$effect(() => {
		if (!voice.visible || autoPlayed || result !== null || typed !== '') return;
		autoPlayed = true;
		untrack(() => void play(1));
	});

	async function play(rate: number): Promise<void> {
		if (!voice.visible) return;
		playing = true;
		try {
			await activate(
				session.player,
				{
					clips: [],
					speakText: sentence.text,
					deviceVoice,
					ai: session.aiVoice.on,
					natural: session.naturalVoice.usable(language)
				},
				language,
				rate === 1 ? undefined : rate
			);
		} catch {
			// A voice that fails leaves the buttons to try again.
		} finally {
			playing = false;
		}
	}

	async function check(): Promise<void> {
		if (answered || result !== null || checking) return;
		if (normaliseDictationText(typed) === '') {
			problem = t('practice.dictation.typeFirst');
			return;
		}
		problem = '';
		checking = true;
		const id = item.key;
		const matches = await segments;
		if (item.key !== id) return;
		const checked = checkDictation(sentence.text, matches, typed, sentence.entryIds, language);
		result = checked;
		checking = false;
		onAnswer({ mode: DICTATION_MODE, grade: checked.grade });
		if (checked.missedEntries.length === 0 || workspace === null || workspace === undefined) return;
		try {
			const n = await soonerCards(
				session.study,
				session.zone,
				workspace.id,
				checked.missedEntries,
				new Date().toISOString()
			);
			if (item.key === id) sooner = n;
		} catch {
			// The grade is recorded; bringing the cards forward is a bonus that may fail.
		}
	}

	function onKeydown(event: KeyboardEvent): void {
		if (event.key !== 'Enter' || isImeKey(event)) return;
		event.preventDefault();
		if (result === null) void check();
		else onNext();
	}

	// A tap on a button leaves the focus in the field, so a phone keeps its keyboard up.
	function keepFieldFocus(event: PointerEvent): void {
		if (document.activeElement === field) event.preventDefault();
	}
</script>

<p class="ask">{t('practice.dictation.ask')}</p>
{#if voice.visible}
	<div class="play">
		<Button
			variant="secondary"
			icon="sound"
			disabled={playing}
			onpointerdown={keepFieldFocus}
			onclick={() => play(1)}
		>
			{t('practice.dictation.play')}
		</Button>
		<Button variant="plain" disabled={playing} onpointerdown={keepFieldFocus} onclick={() => play(SLOW)}>
			{t('practice.dictation.slower')}
		</Button>
	</div>
{:else}
	<p class="note">{t('practice.dictation.noVoice')}</p>
{/if}

{#if voice.visible || result !== null}
	<div class="entry">
		<Field
			label={t('practice.dictation.field')}
			id="dictation-answer"
			lang={textLang}
			bind:element={field}
			bind:value={typed}
			onkeydown={onKeydown}
			readonly={answered || result !== null}
			enterkeyhint={result === null ? 'done' : 'next'}
			autocomplete="off"
			autocapitalize="off"
			spellcheck="false"
			error={problem}
			oninput={() => (problem = '')}
		/>
		{#if result === null && !answered}
			<Button variant="primary" disabled={checking} onpointerdown={keepFieldFocus} onclick={check}>
				{t('practice.dictation.check')}
			</Button>
		{/if}
	</div>
{/if}

{#if result !== null}
	<p class="sentence" lang={textLang} aria-label={t('practice.dictation.sentence')}>
		{#each result.pieces as piece, i (i)}
			{#if piece.heard === null}
				<span>{piece.text}</span>
			{:else}
				<span class:heard={piece.heard} class:missed={!piece.heard} data-heard={piece.heard}>
					{piece.text}<span class="visually-hidden">
						{piece.heard ? t('practice.dictation.heardMark') : t('practice.dictation.missedMark')}
					</span>
				</span>
			{/if}
		{/each}
	</p>
	{#if result.extra !== ''}
		<p class="extra">{t('practice.dictation.extra', { text: result.extraTyped })}</p>
	{/if}
	{#if sentence.translation !== ''}
		<p class="translation">{sentence.translation}</p>
	{/if}
	{#if sentence.source !== undefined && sentence.source.title !== ''}
		<p class="source">{t('practice.dictation.from', { title: sentence.source.title })}</p>
	{/if}
{/if}

<p class="feedback" class:bad={result !== null && result.grade === 1} role="status" aria-live="polite">
	{feedback}
</p>

<style>
	.ask,
	.note,
	.feedback,
	.extra,
	.translation,
	.source {
		margin: 0;
	}
	.note,
	.source,
	.extra {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.play {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-2);
	}
	.entry {
		display: grid;
		gap: var(--space-2);
		width: 100%;
		justify-items: stretch;
		text-align: start;
	}
	.sentence {
		margin: 0;
		font-size: var(--font-size-xl);
		line-height: 1.8;
	}
	.heard {
		color: var(--good);
	}
	.missed {
		color: var(--readable-bad);
		text-decoration: underline wavy;
		text-underline-offset: 0.25em;
	}
	.bad {
		color: var(--readable-bad);
	}
</style>
