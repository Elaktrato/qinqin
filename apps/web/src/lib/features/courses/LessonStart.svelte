<script lang="ts">
	// A lesson's start page (#360, LessonStart board): where it sits (unit · lesson n) in the bar, its name large with
	// what it brings (new words, a grammar point), YOU'LL LEARN (its words with their meaning, and its grammar point
	// as a row to the Grammar page), STEPS (its parts in order) and Start lesson as the one primary. The player shows
	// it before a lesson's run; tests and exams start at once.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang, type ScriptVariant } from '#lib/i18n/lang.ts';
	import { Button, PageHead, Row, SectionHeading } from '#lib/ui/index.ts';
	import { loadLesson } from '#lib/features/grammar/api.ts';
	import type { WordInfo } from './flow';
	import type { LessonPart } from './lessonStart';

	let {
		title,
		kicker,
		back,
		language,
		words,
		grammar = null,
		grammarPoint = null,
		parts,
		onstart,
		variant
	}: {
		title: string;
		kicker: string;
		back: string;
		language: string;
		words: readonly WordInfo[];
		grammar?: string | null;
		/** The grammar point the row links to: its lesson's title names the row (else "The grammar point"). */
		grammarPoint?: { packId: string; lessonId: string } | null;
		parts: readonly { part: LessonPart; count: number }[];
		onstart: () => void;
		variant?: ScriptVariant;
	} = $props();

	const PART_LABEL = {
		learn: 'courses.start.part.learn',
		choose: 'courses.start.part.choose',
		meet: 'courses.start.part.meet',
		characters: 'courses.start.part.characters',
		scripts: 'courses.start.part.scripts',
		grammar: 'courses.start.part.grammar',
		read: 'courses.start.part.read',
		say: 'courses.start.part.say',
		practise: 'courses.start.part.practise'
	} as const;

	const lang = $derived(studyLang(language, { variant }) ?? language);

	// The point's title ("The nasal vowels: an, in, on, un"), so the row says what the lesson teaches; while it loads,
	// or when it cannot, the row keeps its generic name.
	let grammarTitle = $state<string | null>(null);
	$effect(() => {
		const point = grammarPoint;
		grammarTitle = null;
		if (point === null) return;
		let live = true;
		loadLesson(point.packId, point.lessonId).then(
			(view) => {
				if (live) grammarTitle = view?.lesson.title || null;
			},
			() => undefined
		);
		return () => {
			live = false;
		};
	});
	const sub = $derived(
		[
			words.length > 0 ? t('courses.start.words', { count: words.length }) : '',
			grammar ? t('courses.start.grammar') : ''
		]
			.filter(Boolean)
			.join(' · ')
	);
</script>

<div class="lesson-start">
	<PageHead
		{title}
		{kicker}
		{back}
		backLabel={t('courses.player.backToCourse')}
		big
		sub={sub || undefined}
		focusable
	/>

	{#if words.length > 0 || grammar}
		<section aria-labelledby="lesson-start-learn">
			<SectionHeading id="lesson-start-learn" text={t('courses.start.learn')} />
			{#if words.length > 0}
				<ul class="words">
					{#each words as word (word.key)}
						<li>
							<span class="form" {lang}>{word.form}</span>
							{#if word.gloss}<span class="gloss">{word.gloss}</span>{/if}
						</li>
					{/each}
				</ul>
			{/if}
			{#if grammar}<Row href={grammar} label={grammarTitle ?? t('courses.start.grammarPoint')} />{/if}
		</section>
	{/if}

	{#if parts.length > 0}
		<section aria-labelledby="lesson-start-steps">
			<SectionHeading id="lesson-start-steps" text={t('courses.start.steps')} />
			<ol class="parts">
				{#each parts as item, i (item.part)}
					<li>
						<Row label={t(PART_LABEL[item.part])}>
							{#snippet lead()}<span class="n" aria-hidden="true">{i + 1}</span>{/snippet}
						</Row>
					</li>
				{/each}
			</ol>
		</section>
	{/if}

	<div class="dock">
		<Button variant="primary" wide onclick={onstart}>{t('courses.start.begin')}</Button>
	</div>
</div>

<style>
	.lesson-start {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		flex: 1;
	}
	.words {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-3) var(--space-2);
		list-style: none;
		margin: 0 0 var(--space-3);
		padding: 0;
	}
	.words li {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		text-align: center;
		min-width: 0;
	}
	.form {
		font-size: var(--font-size-xl);
		overflow-wrap: anywhere;
	}
	.gloss {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.parts {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.n {
		display: inline-block;
		min-width: var(--space-4);
		color: var(--accent);
		font-weight: var(--weight-heavy);
	}
	.dock {
		position: sticky;
		inset-block-end: var(--bottom-bar-space, 0px);
		margin-top: auto;
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}
</style>
