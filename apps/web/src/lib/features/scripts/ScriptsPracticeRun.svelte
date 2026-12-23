<script lang="ts">
	// One practice round (recognise, recall, read, type or write): ten questions, feedback after each, a score at the end.
	// The round is built once from the progress at its start; each answer goes to `onanswer`, which records it.
	// v0.11.0 ScriptsPractice board (#360): the modes as route tabs, the progress line, the prompt and the glyph large,
	// the options as a ChoiceGrid (the right one and a wrong pick named), Next docked; the end on ResultHead.
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import {
		Button,
		ChoiceGrid,
		Field,
		InlineChoice,
		ProgressLine,
		ResultHead,
		StateNote,
		Tabs
	} from '#lib/ui/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { keyboardNote, layoutLabel, modeLabel, promptLabel, systemLabel } from './labels';
	import { KEY_ORDERS } from '#lib/languages/screenKeyboard.ts';
	import { pick } from './localised';
	import { useApp } from '#lib/context/context.ts';
	import { cyrillicStack } from '#lib/fonts/hanzi.ts';
	import { buildRound } from './queue';
	import type { CharOutcome } from '#lib/exercises/writing.ts';
	import { advance, startRun, submit, type RunState } from './run';
	import { scriptsHref } from './route';
	import type { ItemState } from './progress';
	import type { Mode, Question, ScriptSystem } from './types';
	import ScriptsWritePad from './ScriptsWritePad.svelte';
	import { bundledStrokes } from './strokeSource';
	import { writeAnswer, writeVerdict } from './write';
	import { hidesRomaji, practiceModes, ROMAJI_ANSWER_MODES } from './romaji';
	import { systemModes } from './types';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useScreenKeyboard } from '#lib/languages/useScreenKeyboard.svelte.ts';
	import AnswerKeyboard from '#lib/components/AnswerKeyboard.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';

	let {
		system,
		mode,
		progress,
		deviceVoice,
		glossLanguage = 'en',
		noteLanguage = 'en',
		embedded = false,
		ondone,
		onanswer
	}: {
		system: ScriptSystem;
		mode: Mode;
		progress: ReadonlyMap<string, ItemState>;
		deviceVoice: boolean;
		/** The language a word's gloss is shown in (the workspace's meaning language). */
		glossLanguage?: string;
		/** The language a note is shown in (the interface language). */
		noteLanguage?: string;
		onanswer: (q: Question, ok: boolean) => void;
		/** Inside a course lesson (courses/ScriptsStep.svelte): no mode tabs, and no "again" or "back" at the end. */
		embedded?: boolean;
		/** The round ended (or had nothing to ask): its right answers and questions. */
		ondone?: (right: number, total: number) => void;
	} = $props();

	let run = $state.raw<RunState>(
		untrack(() => startRun(buildRound(system, mode, progress, Date.now(), Math.random)))
	);
	let given = $state('');
	let typed = $state('');
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	// The on-screen keyboard of the Type mode (#712): offered where the system's language has one.
	const keyboard = useScreenKeyboard(() => system.language);
	let showKey = $state(false);

	const q = $derived(run.done ? null : run.questions[run.index]);
	const app = useApp();
	// A handwritten letter is asked as such (#713), an italic one as italic.
	const ask = $derived(q?.face === 'hand' ? t('scripts.run.prompt.formsHand') : promptLabel(mode));
	// The forms mode's faces (#713): the Cyrillic serif's italic, or the handwriting face.
	const faceFont = $derived(
		q?.face === undefined ? undefined : cyrillicStack(q.face === 'hand' ? 'hand' : 'serif', app.fonts.installed)
	);
	// Hidden romaji (#284, ./romaji.ts): a sound prompt plays the sound and keeps the romaji behind a hint; the modes
	// that answer by choosing a romaji are not run.
	const roman = useRomanisation();
	const noRomaji = $derived(hidesRomaji(system.id, roman.shows));
	const blocked = $derived(noRomaji && ROMAJI_ANSWER_MODES.includes(mode));
	let showRomaji = $state(false);
	const soundPrompt = $derived(q !== null && (q.mode === 'recall' || q.mode === 'type' || q.mode === 'write'));
	const promptHidden = $derived(noRomaji && soundPrompt && !showRomaji);
	const back = $derived(scriptsHref({ view: 'overview', system: system.id }));
	// The modes as route tabs (the overview offers the same; Write when the system has strokes to write by).
	const modeTabs = $derived(
		practiceModes(systemModes(system, true), noRomaji).map((m) => ({
			id: m,
			label: modeLabel(m),
			href: scriptsHref({ view: 'practice', system: system.id, mode: m })
		}))
	);
	// Tells the caller once the round has ended, or that it has nothing to ask.
	$effect(() => {
		if (run.done || run.questions.length === 0 || blocked) untrack(() => ondone?.(run.right, run.questions.length));
	});
	const right = $derived(q === null ? null : (q.options.find((o) => q.accepts.includes(o)) ?? q.answer));
	// A system with a phonetic layout (Cyrillic, #711): the Type mode offers it beside the standard one.
	const phoneticLayout = $derived(system.items.some((i) => i.phonetic !== undefined));
	// The layout is the on-screen keyboard's key order (#712), one setting per workspace on this device: the hint names
	// that layout's keys and the on-screen keyboard (when shown) lays its keys out the same way.
	const phonetic = $derived(phoneticLayout && keyboard.order === 'phonetic');
	const layoutOptions = KEY_ORDERS.map((l) => ({ value: l, label: layoutLabel(l) }));
	// The choice shows at once; the keyboard setting keeps it and hands it back.
	let layoutValue = $derived<string>(keyboard.order);
	const typeHint = $derived(phonetic ? t('scripts.keyboard.cyrillicPhonetic') : keyboardNote(system.id) || undefined);
	const keyShown = $derived(
		q === null
			? ''
			: phonetic
				? q.phonetic
					? t('scripts.run.keyHint', { key: q.phonetic })
					: t('scripts.run.keyVaries')
				: q.key
					? t('scripts.run.keyHint', { key: q.key })
					: ''
	);
	const hasKey = $derived(q !== null && (phonetic ? q.phonetic !== undefined : q.key !== undefined));

	function answer(text: string): void {
		const current = q;
		if (current === null || run.answered) return;
		given = text;
		run = submit(run, text);
		onanswer(current, run.ok === true);
	}

	// The write mode: the pad reports a finished glyph; the verdict is the answer. A letter the server has no strokes for is skipped uncounted.
	function finishWrite(outcome: CharOutcome, hints: number): void {
		const current = q;
		if (current === null) return;
		answer(writeAnswer(current, writeVerdict(outcome, hints)));
	}

	function skipWrite(): void {
		if (run.answered || run.done) return;
		run = advance({ ...run, answered: true, ok: null });
		given = '';
	}

	function next(): void {
		run = advance(run);
		given = '';
		typed = '';
		showKey = false;
		showRomaji = false;
	}

	function again(): void {
		run = startRun(buildRound(system, mode, progress, Date.now(), Math.random));
		given = '';
		typed = '';
		showKey = false;
		showRomaji = false;
	}

	function onkeydown(e: KeyboardEvent): void {
		if (e.key !== 'Enter') return;
		// Enter that confirms an input-method candidate is not the answer.
		if (isImeKey(e)) return;
		e.preventDefault();
		if (run.answered) next();
		else if (typed.trim() !== '') answer(typed);
	}
</script>

{#snippet keyboardToggle()}
	<IconButton
		label={t('common.keyboard.show')}
		icon="keyboard"
		pressed={keyboard.on}
		onclick={() => keyboard.toggle(field)}
	/>
{/snippet}

<div class="run">
	{#if modeTabs.length > 1 && !embedded}
		<Tabs label={t('scripts.run.modes')} tabs={modeTabs} selected={mode} scroll />
	{/if}

	{#if blocked}
		<div data-testid="romaji-hidden">
			<StateNote
				kind="off"
				layout="inline"
				title={modeLabel(mode)}
				text={t('scripts.mode.romajiHidden')}
				action={embedded ? undefined : { label: t('scripts.run.back'), href: back }}
			/>
		</div>
	{:else if run.questions.length === 0}
		<StateNote
			kind="empty"
			layout="inline"
			title={t('scripts.run.emptyTitle')}
			text={t('scripts.run.empty')}
			action={embedded ? undefined : { label: t('scripts.run.back'), href: back }}
		/>
	{:else if q === null}
		<div class="done">
			<ResultHead
				level={2}
				title={t('scripts.run.done')}
				line={`${systemLabel(system.id)} · ${modeLabel(mode)}`}
				score={{
					value: run.right,
					max: run.questions.length,
					text: t('scripts.run.score', { right: run.right, total: run.questions.length })
				}}
			/>
			<p class="score" role="status">
				{t('scripts.run.score', { right: run.right, total: run.questions.length })}
			</p>
			{#if !embedded}<div class="actions">
					<Button variant="primary" wide onclick={again}>{t('scripts.run.again')}</Button>
					<Button variant="plain" href={back}>{t('scripts.run.back')}</Button>
				</div>{/if}
		</div>
	{:else}
		<div class="line">
			<ProgressLine
				label={t('scripts.run.progress', { n: run.index + 1, total: run.questions.length })}
				value={run.index}
				max={run.questions.length}
				text={`${formatNumber(run.index + 1)} / ${formatNumber(run.questions.length)}`}
				showText
			/>
		</div>
		<div class="prompt" class:compact={q.mode === 'write' || q.mode === 'type'}>
			<p class="ask">{ask}</p>
			{#if !promptHidden}<span
					class="shown"
					class:italic={q.face === 'italic'}
					class:hand={q.face === 'hand'}
					style:font-family={faceFont}
					lang={q.mode === 'recognise' || q.mode === 'read' || q.mode === 'forms'
						? system.language
						: undefined}
				>
					{q.prompt}
				</span>{/if}
			{#if q.speak !== null}
				<PlayButton
					clips={[]}
					speakText={q.speak}
					lang={system.voice}
					{deviceVoice}
					label={promptHidden ? t('scripts.run.playSound') : q.prompt}
				/>
			{/if}
			{#if promptHidden}
				<Button variant="plain" onclick={() => (showRomaji = true)} data-testid="show-romaji">
					{t('scripts.run.showRomaji')}
				</Button>
			{/if}
		</div>

		{#if q.mode === 'type'}
			<div class="typed">
				{#if phoneticLayout}
					<InlineChoice
						label={t('scripts.run.layout')}
						bind:value={layoutValue}
						options={layoutOptions}
						onchange={(v) => keyboard.setOrder(v === 'phonetic' ? 'phonetic' : 'standard')}
					/>
				{/if}
				<Field
					label={t('scripts.run.typeLabel')}
					hint={typeHint}
					bind:value={typed}
					disabled={run.answered}
					lang={system.language}
					autocomplete="off"
					autocapitalize="off"
					spellcheck={false}
					{onkeydown}
					bind:element={field}
					inputmode={keyboard.inputMode}
					end={keyboard.offered && !run.answered ? keyboardToggle : undefined}
				/>
				{#if keyboard.on && !run.answered}
					<AnswerKeyboard {keyboard} target={field} />
				{/if}
				{#if hasKey}
					{#if showKey}
						<p class="hint">{keyShown}</p>
						<!-- The keys are a US keyboard's (#711 review): a German one names some of them differently. -->
						{#if phoneticLayout}<p class="hint keys">{t('scripts.run.keyUs')}</p>{/if}
					{:else}
						<Button variant="plain" onclick={() => (showKey = true)} data-testid="show-key">
							{t('scripts.run.showKey')}
						</Button>
					{/if}
				{/if}
			</div>
		{:else if q.mode === 'write'}
			{#key run.index}
				<ScriptsWritePad
					glyph={q.answer}
					sound={promptHidden ? t('scripts.run.thisSound') : q.prompt}
					language={system.language}
					bundled={bundledStrokes(system.id)}
					done={run.answered}
					onfinish={finishWrite}
					onskip={skipWrite}
				/>
			{/key}
		{:else}
			<ChoiceGrid
				label={ask}
				choices={q.options.map((option) => ({
					value: option,
					lang: q.mode === 'recall' || q.mode === 'forms' || q.scriptChoices ? system.language : undefined
				}))}
				answered={run.answered}
				{right}
				picked={run.answered ? given : null}
				big={q.mode === 'recall' || q.mode === 'forms'}
				onpick={answer}
			/>
		{/if}

		<p class="feedback" class:bad={run.answered && !run.ok} role="status">
			{#if run.answered}
				{run.ok ? t('scripts.run.right') : t('scripts.run.wrong', { answer: q.answer })}
				{#if q.gloss}<span class="gloss">
						{t('scripts.run.gloss', { gloss: pick(q.gloss, glossLanguage) })}
					</span>{/if}
				{#if q.note}<span class="gloss">{pick(q.note, noteLanguage)}</span>{/if}
			{/if}
		</p>

		<div class="dock">
			{#if run.answered}
				<Button variant="primary" wide onclick={next}>
					{run.index + 1 >= run.questions.length ? t('scripts.run.finish') : t('scripts.run.next')}
				</Button>
			{:else if q.mode === 'type'}
				<Button variant="primary" wide disabled={typed.trim() === ''} onclick={() => answer(typed)}>
					{t('scripts.run.check')}
				</Button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.run {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		max-width: 34rem;
		min-height: calc(100dvh - 10rem);
	}

	.line {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
	}

	.prompt {
		display: flex;
		flex: 1;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-2);
		min-height: 12rem;
		text-align: center;
	}

	/* Writing and typing need the room below: the prompt stays one line high. */
	.prompt.compact {
		flex: none;
		flex-direction: row;
		flex-wrap: wrap;
		min-height: 0;
	}

	.compact .shown {
		font-size: var(--font-size-xxl);
	}

	.ask,
	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.shown {
		font-size: calc(3 * var(--font-size-xxl));
		line-height: 1;
		overflow-wrap: anywhere;
	}

	/* The forms mode (#711): the letter in the Cyrillic serif's true italic (т drawn as m) or the handwriting face
	   (#713), set inline from cyrillicStack. */
	.shown.italic {
		font-style: italic;
	}

	.hint.keys {
		font-size: var(--font-size-s);
	}

	.typed {
		display: grid;
		gap: var(--space-2);
	}

	.feedback {
		min-height: 1.5rem;
		margin: 0;
		font-weight: var(--weight-bold);
	}

	.feedback.bad {
		color: var(--readable-bad);
	}

	.gloss {
		display: block;
		font-weight: var(--weight-regular);
		color: var(--readable-muted);
	}

	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		padding-block: var(--space-2) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}

	.dock:empty {
		display: none;
	}

	.done {
		display: flex;
		flex: 1;
		flex-direction: column;
	}

	.score {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: auto;
		padding-top: var(--space-4);
	}
</style>
