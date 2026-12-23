<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { exampleReadingLang, exampleReadingText } from '#lib/i18n/lang.ts';
	import { tick } from 'svelte';
	import { segmentBatch } from '#lib/api/segment.ts';
	import { loadTokens } from '#lib/exercises/wordSalad.ts';
	import WordSaladBoard from '#lib/features/flashcards/cards/WordSaladBoard.svelte';
	import ClozeChoice from '#lib/features/grammar/ClozeChoice.svelte';
	import { buildExercises, clozeParts, firstTry, type Exercise } from './exercises';
	import { loadDisplayLesson, type DisplayLesson } from './lessonData';
	import { sourceOf } from './explanation';
	import { loadProgress, progressKey, recordRun } from './progress';
	import { isLearned } from '#lib/studycore/grammarReview.ts';
	import { grammarHref } from './route';
	import { Button, PageHead, ProgressLine, ResultHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { pointGlyph } from './browse';
	import type { Progress } from './types';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	const session = useSession();
	// (attempt 0 keeps the plain lesson seed; a retry shuffles anew)

	let { pack, lessonId }: { pack: string; lessonId: string } = $props();

	let data = $state<DisplayLesson | null>(null);
	let status = $state<'loading' | 'ready' | 'missing' | 'error'>('loading');

	$effect(() => {
		let cancelled = false;
		status = 'loading';
		void loadDisplayLesson(pack, lessonId).then(
			(result) => {
				if (cancelled) return;
				data = result;
				results = [];
				index = 0;
				status = result === null ? 'missing' : 'ready';
			},
			() => {
				if (!cancelled) status = 'error';
			}
		);
		return () => {
			cancelled = true;
		};
	});

	const language = $derived(data?.view.pack.language ?? '');
	// Hidden romanisation (#284): an example's reading line follows the workspace's switches.
	const roman = useRomanisation();
	const textLang = $derived(data?.textLang ?? '');
	let attempt = $state(0);
	const exercises = $derived<Exercise[]>(
		data ? buildExercises(data.lesson, attempt === 0 ? data.lesson.id : `${data.lesson.id}:${attempt}`) : []
	);
	let index = $state(0);
	// Per exercise: unset while open, then right on the first try or not. A new run (the lesson loaded, Retry) starts
	// with none, set where the run starts, never by an effect (#490, below).
	let results = $state<(boolean | null)[]>([]);
	let nextButton = $state<HTMLElement | undefined>(undefined);
	let instruction = $state<HTMLElement | null>(null);
	let saved = $state<Progress | null>(null);
	let saveError = $state('');

	const current = $derived<Exercise | null>(exercises[index] ?? null);
	const answered = $derived(results[index] !== null && results[index] !== undefined);
	const finished = $derived(exercises.length > 0 && index >= exercises.length);
	const score = $derived(results.filter((r) => r === true).length);

	// Word order needs the sentence cut into tiles: loaded per exercise, and the tiles of another exercise never show.
	// No effect writes state the view reads while it runs (#490): when one did (`tokens = null` as the exercise
	// changed, the results reset as the run changed), Svelte re-ran the view's blocks eagerly inside the flush, and
	// the word-order board of the exercise just left, already on its way out, reconciled its tiles once more and threw
	// ("Cannot read properties of undefined (reading 'e')"): SvelteKit's bare 500 page instead of the result.
	let cut = $state<{ key: string; tokens: string[] } | null>(null);
	const tokenKey = (ex: Exercise): string => `${attempt}:${index}:${ex.example.id}`;
	const tokens = $derived(
		current !== null && current.kind === 'order' && cut?.key === tokenKey(current) ? cut.tokens : null
	);
	$effect(() => {
		const ex = current;
		if (ex === null || ex.kind !== 'order') return;
		const key = tokenKey(ex);
		let cancelled = false;
		void loadTokens(language, ex.example.text, (l, t) => segmentBatch(l, t)).then((t) => {
			if (!cancelled) cut = { key, tokens: t };
		});
		return () => {
			cancelled = true;
		};
	});

	async function record(right: boolean): Promise<void> {
		results[index] = right;
		await tick();
		nextButton?.focus();
	}

	async function advance(): Promise<void> {
		index += 1;
		if (index >= exercises.length) {
			await saveResult();
			return;
		}
		// The button that was pressed is gone: hand focus to the new exercise.
		await tick();
		instruction?.focus();
	}

	async function saveResult(): Promise<void> {
		saved = null;
		saveError = '';
		const ws = session.workspaces.current;
		if (ws === null || data === null) return;
		// The progress before this run, replayed from the workspace's events (#277);
		// unreadable now (offline, no saved copy): this run starts it.
		// A lesson explained in another language is recorded under its source's point (#766).
		const source = sourceOf({ packId: pack, translationOf: data.view.pack.translationOf });
		const before = await loadProgress(session, ws.id).then(
			(map) => map.get(progressKey(source, lessonId)),
			() => undefined
		);
		try {
			// A run that cannot be sent now waits in the outbox and is sent later.
			saved = await recordRun(session, ws.id, source, lessonId, score, exercises.length, before);
		} catch {
			// Its workspace was deleted: the run is lost.
			saveError = t('grammar.practice.saveFailed');
		}
	}

	function retry(): void {
		attempt += 1;
		results = [];
		index = 0;
		saved = null;
		saveError = '';
	}

	// The best run before this one, for the line under the progress (GrammarPractice board, #360).
	let bestBefore = $state<Progress | null>(null);
	$effect(() => {
		const ws = session.workspaces.current;
		if (ws === null || data === null) return;
		const source = sourceOf({ packId: pack, translationOf: data.view.pack.translationOf });
		void loadProgress(session, ws.id).then(
			(map) => (bestBefore = map.get(progressKey(source, lessonId)) ?? null),
			() => (bestBefore = null)
		);
	});
	const best = $derived(saved ?? bestBefore);
	const headTitle = $derived(
		data === null
			? t('grammar.title')
			: t('grammar.practice.title', {
					point: pointGlyph(data.lesson.title, data.lesson.summary).glyph ?? data.lesson.title
				})
	);
	const lessonHref = $derived(grammarHref({ view: 'lesson', pack, lesson: lessonId }));

	const parts = $derived(
		current && current.kind === 'cloze' ? clozeParts(current.example.text, current.example.focus) : null
	);
</script>

<div class="page-body practice">
	<PageHead title={headTitle} back={lessonHref} backLabel={t('grammar.practice.backToLesson')} />

	{#if status === 'loading'}
		<Skeleton shape="text" count={4} />
	{:else if status === 'error'}
		<StateNote kind="error" text={t('grammar.lesson.loadFailed')} />
	{:else if status === 'missing' || data === null}
		<StateNote
			kind="not-found"
			text={t('grammar.lesson.gone')}
			action={{ label: t('grammar.lesson.backToLessons'), href: grammarHref({ view: 'browse' }) }}
		/>
	{:else if finished}
		<section class="done" aria-label={t('grammar.practice.result')}>
			<ResultHead
				level={2}
				title={isLearned(score, exercises.length)
					? t('grammar.practice.learnedTitle')
					: t('grammar.practice.doneTitle')}
				line={saved ? t('grammar.practice.best', { best: saved.best, total: saved.total }) : undefined}
				score={{
					value: score,
					max: exercises.length,
					text: t('grammar.practice.score', { score, total: exercises.length })
				}}
			/>
			<p class="score" role="status">{t('grammar.practice.score', { score, total: exercises.length })}</p>
			{#if isLearned(score, exercises.length)}
				<p class="learned">{t('grammar.practice.learned')}</p>
			{/if}
			{#if saveError}
				<p class="error" role="alert">{saveError}</p>
			{/if}
			<div class="actions">
				{#if data.view.next}
					<Button variant="primary" wide href={grammarHref({ view: 'lesson', pack, lesson: data.view.next })}>
						{t('grammar.practice.nextLesson')}
					</Button>
					<Button variant="plain" onclick={retry}>{t('grammar.practice.retry')}</Button>
				{:else}
					<Button variant="primary" wide onclick={retry}>{t('grammar.practice.retry')}</Button>
				{/if}
				<Button variant="plain" href={lessonHref}>{t('grammar.practice.backToLesson')}</Button>
			</div>
		</section>
	{:else if current === null}
		<StateNote
			kind="empty"
			title={t('grammar.practice.noneTitle')}
			text={t('grammar.practice.noExercises')}
			action={{ label: t('grammar.practice.backToLesson'), href: lessonHref }}
		/>
	{:else}
		<ProgressLine
			label={t('grammar.practice.progress', { n: index + 1, total: exercises.length })}
			value={index}
			max={exercises.length}
		/>
		<p class="progress" aria-live="polite">
			{t('grammar.practice.progress', { n: index + 1, total: exercises.length })}{#if best}
				· {t('grammar.practice.bestLine', { best: best.best, total: best.total })}{/if}
		</p>

		{#key `${attempt}:${index}`}
			{#if current.kind === 'cloze' && parts}
				<p class="instruction" tabindex="-1" bind:this={instruction}>{t('grammar.practice.cloze')}</p>
				<p class="translation">{current.example.translation}</p>
				<ClozeChoice
					before={parts.before}
					after={parts.after}
					choices={current.choices}
					answer={current.example.focus}
					language={textLang}
					onResult={(r) => void record(r.correct)}
				/>
			{:else if current.kind === 'order'}
				<p class="instruction" tabindex="-1" bind:this={instruction}>{t('grammar.practice.order')}</p>
				<p class="translation">{current.example.translation}</p>
				{#if tokens === null}
					<Skeleton shape="text" count={2} label={t('grammar.practice.preparing')} />
				{:else}
					<WordSaladBoard
						solution={tokens}
						seed={`${data.lesson.id}:${current.example.id}`}
						disabled={answered}
						language={textLang}
						onResult={(r) => void record(firstTry(r))}
					/>
				{/if}
			{/if}
		{/key}

		{#if answered}
			<section class="reveal" aria-label={t('grammar.practice.sentence')}>
				<p class="sentence" lang={textLang}>{current.example.text}</p>
				{#if roman.text(current.example.reading, language)}<p
						class="reading"
						lang={exampleReadingLang(current.example.reading, language)}
					>
						{exampleReadingText(current.example.reading, language)}
					</p>{/if}
			</section>
			<div class="dock">
				<Button variant="primary" wide bind:element={nextButton} onclick={() => void advance()}>
					{index + 1 >= exercises.length ? t('grammar.practice.finish') : t('grammar.practice.next')}
				</Button>
			</div>
		{/if}
	{/if}
</div>

<style>
	.progress,
	.reading,
	.learned {
		color: var(--readable-muted);
	}

	.progress {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-label);
	}

	.instruction:focus {
		outline: none;
	}

	.instruction {
		margin-block: var(--space-5) var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-bold);
	}

	.translation {
		margin-block: 0 var(--space-3);
		font-size: var(--font-size-l);
	}

	.reveal {
		margin-block: var(--space-2) var(--space-4);
	}

	.reveal p {
		margin: 0;
	}

	.sentence {
		font-size: var(--font-size-xl);
	}

	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		padding-block: var(--space-2) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}

	.done {
		display: flex;
		flex-direction: column;
		min-height: calc(100dvh - 10rem);
	}

	.score {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	.learned {
		margin: var(--space-2) 0 0;
		text-align: center;
	}

	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		margin-top: auto;
		padding-top: var(--space-4);
	}

	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
</style>
