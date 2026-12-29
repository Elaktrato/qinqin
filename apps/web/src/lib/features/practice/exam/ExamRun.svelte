<script lang="ts">
	// The exam (#659): the session look of a drill (close, progress line, count) with the clock; the part and question
	// type as the accent tag; the paper's instruction; the stem; the choices as a radio list, a bank item's questions
	// as its options' marks, a typed answer as a field (an answer can be changed, and nothing says right or wrong
	// until the end). A text (or a bank) and all its questions are one screen: the text beside them on a wide screen,
	// above them on a phone, never shown twice. Back / Next dock at the bottom; the
	// question list in a sheet; a check page before handing in. When the time is up the exam is handed in as it stands.
	import { onDestroy } from 'svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import {
		Button,
		ConfirmSheet,
		Field,
		IconButton,
		InlineChoice,
		ProgressLine,
		RadioList,
		ResultHead,
		SectionHeading,
		Sheet,
		StateNote,
		Tag
	} from '#lib/ui/index.ts';
	import ExamStem from './ExamStem.svelte';
	import { plainText, rubyReading } from './stem';
	import ExamPassage from './ExamPassage.svelte';
	import ExamBank from './ExamBank.svelte';
	import ExamQuestionGrid from './ExamQuestionGrid.svelte';
	import { questionsOf } from './exam';
	import { choiceMark, choiceStyle, examTitle, instructionOf, sectionLabel, typeLabel } from './labels';
	import { SECTIONS } from './pack';
	import { clockText, screensOf, secondsLeft, type RunningExam } from './running';
	import { useFocusFrame } from '#lib/frame/focusFrame.svelte.ts';

	// A task flow: the frame's top and bottom bars step aside while it is on screen (design review 2026-12-29).
	useFocusFrame();

	let {
		exam,
		lang,
		busy,
		error,
		onchange,
		onhandin,
		onleave
	}: {
		exam: RunningExam;
		/** The studied language: the stems' and texts' `lang`. */
		lang: string;
		busy: boolean;
		error: string;
		onchange: (exam: RunningExam) => void;
		onhandin: (exam: RunningExam) => void;
		onleave: () => void;
	} = $props();

	const screens = $derived(screensOf(exam.items));
	const all = $derived(questionsOf(exam.items).map(({ item, q }, n) => ({ item, q, n })));
	let index = $state(0);
	let reviewing = $state(false);
	const screen = $derived(screens[Math.min(index, screens.length - 1)]);
	const current = $derived(Array.from({ length: screen.count }, (_, i) => screen.first + i));
	const hasText = $derived(screen.item.texts.length > 0 || screen.item.bank !== undefined);
	const marks = $derived(choiceStyle(exam.scoring));
	const answered = $derived(all.filter(({ q }) => Object.hasOwn(exam.answers, q.id)).length);
	const open = $derived(all.length - answered);
	const flaggedCount = $derived(all.filter(({ q }) => exam.flagged.includes(q.id)).length);
	const last = $derived(index >= screens.length - 1);
	const countText = $derived(
		screen.count > 1
			? t('practice.exam.run.countRange', {
					from: screen.first + 1,
					to: screen.first + screen.count,
					total: all.length
				})
			: t('practice.exam.run.count', { n: screen.first + 1, total: all.length })
	);
	const instruction = $derived(
		instructionOf(exam.instructions[screen.item.type] ?? {}, lang, getLanguage(), exam.translated)
	);
	const sections = $derived(SECTIONS.filter((s) => all.some(({ item }) => item.section === s)));
	const gridOf = (s: string) => all.filter(({ item }) => item.section === s).map(({ q, n }) => ({ id: q.id, n }));

	let listOpen = $state(false);
	let leaveOpen = $state(false);
	let handInOpen = $state(false);

	// The clock counts down from the exam's minutes; at 0 the exam is handed in once.
	let now = $state(Date.now());
	const tick = setInterval(() => (now = Date.now()), 1000);
	onDestroy(() => clearInterval(tick));
	const left = $derived(secondsLeft(exam, now));
	const low = $derived(left < 5 * 60);
	let timeUp = false;
	$effect(() => {
		if (left === 0 && !timeUp) {
			timeUp = true;
			onhandin(exam);
		}
	});

	const optionsOf = (choices: readonly string[]) =>
		choices.map((c, i) => ({
			value: String(i),
			label: t('practice.exam.run.choice', { n: choiceMark(i, marks), choice: plainText(c) }),
			...(rubyReading(c) !== '' ? { sub: rubyReading(c) } : {})
		}));
	const marksOf = (choices: readonly string[]) =>
		choices.map((_, i) => ({ value: String(i), label: choiceMark(i, marks) }));
	const screenOf = (n: number) =>
		Math.max(
			0,
			screens.findIndex((s) => n >= s.first && n < s.first + s.count)
		);

	function answer(id: string, value: string) {
		onchange({ ...exam, answers: { ...exam.answers, [id]: Number(value) } });
	}
	// A typed answer; an emptied field leaves the question open.
	function write(id: string, value: string) {
		const answers = { ...exam.answers };
		if (value.trim() === '') delete answers[id];
		else answers[id] = value;
		onchange({ ...exam, answers });
	}
	function toggleFlag(id: string) {
		const flagged = exam.flagged.includes(id) ? exam.flagged.filter((f) => f !== id) : [...exam.flagged, id];
		onchange({ ...exam, flagged });
	}
	function goScreen(n: number) {
		index = n;
		reviewing = false;
		listOpen = false;
		window.scrollTo(0, 0);
	}
	function next() {
		if (last) reviewing = true;
		else index += 1;
		window.scrollTo(0, 0);
	}
	function handIn() {
		if (open > 0) handInOpen = true;
		else onhandin(exam);
	}
</script>

<div class="exam" class:wide={hasText && !reviewing}>
	<div class="top">
		<IconButton icon="close" label={t('practice.exam.run.leave')} onclick={() => (leaveOpen = true)} />
		<div class="line">
			<ProgressLine
				label={t('practice.exam.run.progress', { answered, total: all.length })}
				value={answered}
				max={all.length}
			/>
		</div>
		<span class="count" aria-hidden="true">{countText}</span>
		<span
			class="clock"
			class:low
			role="timer"
			aria-label={t('practice.exam.run.timeLeft', { time: clockText(left) })}
		>
			{clockText(left)}
		</span>
	</div>

	{#if reviewing}
		<div class="review">
			<ResultHead
				title={t('practice.exam.run.checkTitle')}
				line={open === 0
					? t('practice.exam.run.allAnswered')
					: t('practice.exam.run.openLine', { open, flagged: flaggedCount })}
			/>
			{#each sections as s (s)}
				<SectionHeading text={sectionLabel(s)} level={2} />
				<ExamQuestionGrid
					questions={gridOf(s)}
					answers={exam.answers}
					flagged={exam.flagged}
					onpick={(n) => goScreen(screenOf(n))}
				/>
			{/each}
			<p class="legend">
				<span class="key done"></span>
				{t('practice.exam.run.legendAnswered')}
				<span class="key"></span>
				{t('practice.exam.run.legendOpen')}
				<span class="key flag"></span>
				{t('practice.exam.run.legendFlagged')}
			</p>
			{#if error}<StateNote kind="error" text={error} />{/if}
			<div class="dock static">
				<Button variant="primary" wide {busy} onclick={handIn}>{t('practice.exam.run.handIn')}</Button>
				<Button variant="plain" onclick={() => goScreen(screens.length - 1)}>
					{t('practice.exam.run.backToQuestions')}
				</Button>
			</div>
		</div>
	{:else}
		<!-- The page's title (the check screen's is its result head): where a screen reader starts the outline. -->
		<h1 class="visually-hidden">{examTitle(exam.level, exam.mode, exam.part)}</h1>
		<div class="kind">
			<Tag tone="accent">{sectionLabel(screen.item.section)}</Tag>
			<span class="type">{typeLabel(screen.item.type)}</span>
		</div>
		{#if instruction.text}
			<p class="instruction" lang={instruction.lang}>{instruction.text}</p>
		{/if}

		<div class="body">
			{#if hasText}
				<div class="text">
					{#if screen.item.texts.length > 0}<ExamPassage texts={screen.item.texts} {lang} />{/if}
					{#if screen.item.bank !== undefined}<ExamBank bank={screen.item.bank} {lang} {marks} />{/if}
				</div>
			{/if}
			<div class="question">
				{#each screen.item.questions as q, i (q.id)}
					{@const n = screen.first + i}
					<div class="item" class:sep={i > 0}>
						{#if screen.count > 1}
							<div class="item-head">
								<span class="qn">{t('practice.exam.run.question', { n: n + 1 })}</span>
								<IconButton
									icon="flag"
									size="s"
									label={exam.flagged.includes(q.id)
										? t('practice.exam.run.flaggedN', { n: n + 1 })
										: t('practice.exam.run.flagN', { n: n + 1 })}
									pressed={exam.flagged.includes(q.id)}
									onclick={() => toggleFlag(q.id)}
								/>
							</div>
						{/if}
						{#if q.stem.trim()}
							<ExamStem text={q.stem} {lang} size={hasText ? 'm' : 'l'} />
						{:else if screen.item.type === 'paragraph-order'}
							<p class="place">{t('practice.exam.run.place', { n: i + 1 })}</p>
						{/if}
						{#if q.accept !== undefined}
							<div class="typed">
								<Field
									label={t('practice.exam.run.typed', { n: n + 1 })}
									hideLabel
									{lang}
									value={typeof exam.answers[q.id] === 'string' ? String(exam.answers[q.id]) : ''}
									oninput={(e) => write(q.id, e.currentTarget.value)}
									autocomplete="off"
									autocapitalize="off"
									spellcheck={false}
									maxlength={20}
								/>
							</div>
						{:else if screen.item.bank !== undefined}
							<div class="marks">
								<InlineChoice
									label={t('practice.exam.run.answers', { n: n + 1 })}
									hideLabel
									value={Object.hasOwn(exam.answers, q.id) ? String(exam.answers[q.id]) : ''}
									options={marksOf(q.choices)}
									onchange={(v) => answer(q.id, v)}
								/>
							</div>
						{:else}
							<div {lang} class="choices">
								<RadioList
									label={t('practice.exam.run.answers', { n: n + 1 })}
									value={Object.hasOwn(exam.answers, q.id) ? String(exam.answers[q.id]) : ''}
									options={optionsOf(q.choices)}
									onchange={(v) => answer(q.id, v)}
								/>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>

		<div class="dock">
			<div class="row">
				{#if screen.count === 1}
					{@const id = screen.item.questions[0].id}
					<IconButton
						icon="flag"
						label={exam.flagged.includes(id) ? t('practice.exam.run.flagged') : t('practice.exam.run.flag')}
						pressed={exam.flagged.includes(id)}
						onclick={() => toggleFlag(id)}
					/>
				{/if}
				<IconButton icon="contents" label={t('practice.exam.run.all')} onclick={() => (listOpen = true)} />
				<span class="grow"></span>
				<Button disabled={index === 0} onclick={() => goScreen(index - 1)}>
					{t('practice.exam.run.back')}
				</Button>
				<Button variant="primary" onclick={next}>
					{last ? t('practice.exam.run.check') : t('practice.exam.run.next')}
				</Button>
			</div>
		</div>
	{/if}
</div>

<Sheet bind:open={listOpen} label={t('practice.exam.run.all')} title={t('practice.exam.run.all')}>
	{#each sections as s (s)}
		<SectionHeading text={sectionLabel(s)} level={3} />
		<ExamQuestionGrid
			questions={gridOf(s)}
			answers={exam.answers}
			flagged={exam.flagged}
			{current}
			onpick={(n) => goScreen(screenOf(n))}
		/>
	{/each}
	<div class="sheet-end">
		<Button wide onclick={() => ((reviewing = true), (listOpen = false))}>
			{t('practice.exam.run.checkAndHandIn')}
		</Button>
	</div>
</Sheet>

<ConfirmSheet
	bind:open={leaveOpen}
	title={t('practice.exam.run.leaveTitle')}
	text={t('practice.exam.run.leaveText')}
	confirmLabel={t('practice.exam.run.leaveConfirm')}
	onconfirm={onleave}
/>

<ConfirmSheet
	bind:open={handInOpen}
	title={t('practice.exam.run.handInOpenTitle', { open })}
	text={t('practice.exam.run.handInOpenText')}
	confirmLabel={t('practice.exam.run.handIn')}
	onconfirm={() => onhandin(exam)}
/>

<style>
	.exam {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 40rem;
		min-height: calc(100dvh - 8rem);
		margin: 0 auto;
		padding: var(--space-6) var(--space-5) 0;
	}
	.exam.wide {
		max-width: 68rem;
	}
	.top {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		color: var(--readable-muted);
		max-width: 40rem;
		width: 100%;
		margin: 0 auto;
	}
	.line {
		flex: 1;
		min-width: 0;
	}
	.count,
	.clock {
		min-width: 3rem;
		text-align: end;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.clock {
		min-width: 4rem;
		color: var(--text);
	}
	.clock.low {
		color: var(--readable-bad);
	}
	.kind {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		flex-wrap: wrap;
	}
	.type {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.instruction {
		margin: 0;
		font-size: var(--font-size-s);
		line-height: 1.8;
	}
	.instruction:lang(ja),
	.instruction:lang(zh) {
		font-family: var(--font-hanzi);
	}
	.body {
		display: grid;
		gap: var(--space-5);
	}
	.wide .body {
		grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
		align-items: start;
	}
	.text {
		display: grid;
		gap: var(--space-4);
	}
	.wide .text {
		position: sticky;
		top: calc(var(--safe-top) + var(--space-4));
	}
	.question {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}
	.item {
		display: grid;
		gap: var(--space-3);
	}
	.item.sep {
		padding-top: var(--space-4);
		border-top: 1px solid var(--line);
	}
	.item-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: calc(-1 * var(--space-2));
	}
	.place {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.qn {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.choices :global(.label) {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
		font-weight: var(--weight-regular);
		line-height: 1.6;
	}
	.typed {
		max-width: 12rem;
		font-family: var(--font-hanzi);
	}
	.choices :global([aria-checked='true'] .label) {
		font-weight: var(--weight-bold);
	}
	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		margin-top: auto;
		padding: var(--space-3) 0 calc(var(--space-5) + var(--bottom-safe-pad));
		background: var(--panel);
		display: grid;
		justify-items: center;
		gap: var(--space-2);
	}
	.dock.static {
		position: static;
	}
	.row {
		display: flex;
		/* Back and Next move to a line of their own where the screen is too narrow for one row (320 px, longer
		   labels in other interface languages) instead of pushing the page wider (WCAG 1.4.10). */
		flex-wrap: wrap;
		justify-content: flex-end;
		align-items: center;
		gap: var(--space-2);
		width: 100%;
	}
	.grow {
		flex: 1;
	}
	.review {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		flex: 1;
	}
	.legend {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.key {
		display: inline-block;
		width: 0.9rem;
		height: 0.9rem;
		border-radius: var(--radius);
		border: 1px solid var(--line);
		margin-inline-start: var(--space-2);
	}
	.key.done {
		background: var(--accent);
		border-color: var(--accent);
	}
	.key.flag {
		border-color: var(--warn);
		border-width: 2.5px;
	}
	.sheet-end {
		margin-top: var(--space-4);
	}
	@media (max-width: 719.98px) {
		.exam {
			padding: var(--space-4) var(--space-3) 0;
		}
		.wide .body {
			grid-template-columns: 1fr;
		}
		.wide .text {
			position: static;
		}
	}
</style>
