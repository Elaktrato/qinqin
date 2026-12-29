<script lang="ts">
	import { creditParts } from './creditParts';
	import { t } from '#lib/i18n/index.ts';
	import { exampleReadingLang, exampleReadingText } from '#lib/i18n/lang.ts';
	import PopupStackView from '#lib/features/reader/PopupStackView.svelte';
	import { LookupController } from '#lib/features/reader/useLookup.svelte.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { goto } from '$app/navigation';
	import { pointOf, sourceOf } from './explanation';
	import { loadDisplayLesson, type DisplayLesson } from './lessonData';
	import { browserReadingsStorage, loadReadings, saveReadings } from './readings';
	import { grammarHref } from './route';
	import {
		Button,
		PageHead,
		SectionHeading,
		Skeleton,
		StageBar,
		StateNote,
		TagList,
		type TagItem
	} from '#lib/ui/index.ts';
	import { grammarStage, stageLabel } from '#lib/stages/stages.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { grammarPoint } from '#lib/studycore/grammarRuns.ts';
	import { loadReview, pointStatus, type ReviewData } from './review/review';
	import { topicLabel } from './topics';
	import WatchOutLine from './WatchOutLine.svelte';
	import GrammarDiagram from '#lib/aids/GrammarDiagram.svelte';
	import SayIt from '#lib/speaking/SayIt.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	const session = useSession();

	let { pack, lessonId }: { pack: string; lessonId: string } = $props();
	const uid = $props.id();

	let data = $state<DisplayLesson | null>(null);
	let status = $state<'loading' | 'ready' | 'missing' | 'error'>('loading');
	let container = $state<HTMLElement | null>(null);
	let showReadings = $state(loadReadings(browserReadingsStorage()));

	$effect(() => saveReadings(browserReadingsStorage(), showReadings));

	$effect(() => {
		let cancelled = false;
		status = 'loading';
		void loadDisplayLesson(pack, lessonId).then(
			(result) => {
				if (cancelled) return;
				data = result;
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

	const lesson = $derived(data?.lesson ?? null);
	// One lookup paragraph per pattern line, body paragraph and example text,
	// in that order: data-p is the index into this list.
	const texts = $derived(lesson ? [...lesson.pattern, ...lesson.body, ...lesson.examples.map((e) => e.text)] : []);
	const bodyStart = $derived(lesson?.pattern.length ?? 0);
	const exampleStart = $derived(bodyStart + (lesson?.body.length ?? 0));
	const language = $derived(data?.view.pack.language ?? '');
	// Hidden romanisation (#284): an example's reading line follows the workspace's switches.
	const roman = useRomanisation();
	const textLang = $derived(data?.textLang ?? '');

	// Words are added to study in the current workspace only when it is the lesson's language.
	const studyWorkspaceId = $derived(
		session.workspaces.current && session.workspaces.current.language === language
			? session.workspaces.current.id
			: null
	);

	const lookup = new LookupController({
		container: () => container,
		lang: () => language,
		textLang: () => textLang,
		runsOf: (p) => [{ text: texts[p] ?? '' }],
		onLookup: (entryId) => recordLookup(session.lookups.recorder, studyWorkspaceId, { entryId, source: 'lesson' }),
		// The kept dictionaries answer when the server cannot be reached (#455).
		offline: session.offlineDictionaries.lookupFor(() => session.user)
	});
	$effect(() => lookup.attach());
	$effect(() => {
		void texts;
		lookup.close();
	});

	$effect(() => {
		const el = container;
		if (!el) return;
		return lookup.listen(el);
	});

	// The same point in other installed packs (sameAs, OpenJLPT plan Task B).
	const related = $derived(data?.view.related ?? []);
	// The lesson's key words (docs/contracts/grammar/README.md "Key words"), each linked to its dictionary entry when
	// the server found one (an offline copy has no entries: plain words).
	const keyWords = $derived(
		(lesson?.words ?? []).map((word) => ({
			word,
			entryId: data?.view.wordEntries?.find((w) => w.word === word)?.entryId ?? null
		}))
	);
	// The point's topics (#373): its own tags and those of the points it shares, as the server gives them.
	const topics = $derived(data?.view.tags ?? lesson?.tags ?? []);
	const practiceHref = $derived(grammarHref({ view: 'practice', pack, lesson: lessonId }));
	// The point's stage and review (#360, GrammarPoint board): read with the Grammar page's data, in a workspace of
	// the lesson's language; nothing is shown without it.
	let review = $state.raw<ReviewData | null>(null);
	$effect(() => {
		const ws = session.workspaces.current;
		review = null;
		if (ws === null || language === '' || ws.language !== language) return;
		let cancelled = false;
		void loadReview(session, ws).then(
			(r) => {
				if (!cancelled) review = r;
			},
			() => undefined
		);
		return () => {
			cancelled = true;
		};
	});
	// A lesson opened in another explanation language than the workspace's (a link from the notebook, a class, the
	// word page) opens in the workspace's (#766): the same lesson of the pack it sees.
	$effect(() => {
		if (review === null || data === null) return;
		const shown = review.lessons.get(
			pointOf({ packId: pack, translationOf: data.view.pack.translationOf }, lessonId)
		);
		if (shown !== undefined && shown.packId !== pack)
			void goto(grammarHref({ view: 'lesson', pack: shown.packId, lesson: shown.lessonId }), { replace: true });
	});
	// Progress and reviews are kept under the point of the pack a translation explains (#766).
	const key = $derived(
		grammarPoint(sourceOf({ packId: pack, translationOf: data?.view.pack.translationOf }), lessonId)
	);
	const stage = $derived(
		review === null ? null : grammarStage(review.progress.has(key), review.states.get(key) ?? null)
	);
	const reviewStatus = $derived(review === null ? null : pointStatus(review.states.get(key), Date.now()));
	const levelName = $derived(data?.view.pack.levels?.find((l) => l.id === lesson?.level)?.name ?? null);
	const tags = $derived<TagItem[]>([
		...(levelName ? [{ kind: 'level' as const, label: levelName }] : []),
		...topics.map((tag) => ({ kind: 'wordKind' as const, label: topicLabel(tag) }))
	]);
	const hasReadings = $derived(lesson?.examples.some((e) => roman.text(e.reading, language) !== '') ?? false);
</script>

<div class="page-body lesson">
	<PageHead title={lesson?.title ?? t('grammar.title')} back={grammarHref({ view: 'browse' })} big lang={textLang} />

	{#if status === 'loading'}
		<Skeleton shape="text" count={5} />
	{:else if status === 'error'}
		<StateNote kind="error" text={t('grammar.lesson.loadFailed')} />
	{:else if status === 'missing' || lesson === null || data === null}
		<StateNote
			kind="not-found"
			text={t('grammar.lesson.gone')}
			action={{ label: t('grammar.lesson.backToLessons'), href: grammarHref({ view: 'browse' }) }}
		/>
	{:else}
		<div bind:this={container}>
			{#if tags.length > 0}<div class="tags"><TagList {tags} label={t('grammar.lesson.topics')} /></div>{/if}
			{#if lesson.pattern.length > 0}
				<div class="pattern" lang={textLang} aria-label={t('grammar.lesson.pattern')}>
					{#each lesson.pattern as line, i (i)}
						<p data-p={i}><span data-r="0">{line}</span></p>
					{/each}
				</div>
			{/if}
			<p class="summary">{lesson.summary}</p>

			<div class="body">
				{#each lesson.body as paragraph, i (i)}
					<p data-p={bodyStart + i}><span data-r="0">{paragraph}</span></p>
				{/each}
			</div>

			<SectionHeading text={t('grammar.lesson.examples')}>
				{#snippet actions()}
					{#if hasReadings}
						<Button
							variant="plain"
							aria-pressed={!showReadings}
							onclick={() => (showReadings = !showReadings)}
						>
							{showReadings ? t('grammar.lesson.hideReadings') : t('grammar.lesson.showReadings')}
						</Button>
					{/if}
				{/snippet}
			</SectionHeading>
			<ul class="examples">
				{#each lesson.examples as example, i (example.id)}
					{@const at = example.focus ? example.text.indexOf(example.focus) : -1}
					<li>
						<p class="text" id="{uid}-ex-{i}" lang={textLang} data-p={exampleStart + i}>
							<span data-r="0">
								{#if at >= 0}{example.text.slice(0, at)}<span class="target">
										{example.focus}
									</span>{example.text.slice(at + example.focus.length)}{:else}{example.text}{/if}
							</span>
						</p>
						{#if showReadings && roman.text(example.reading, language)}<p
								class="reading"
								lang={exampleReadingLang(example.reading, language)}
							>
								{exampleReadingText(example.reading, language)}
							</p>{/if}
						<p class="translation">{example.translation}</p>
						<GrammarDiagram text={example.text} parts={example.diagram} lang={textLang} />
						<!-- Say it (#136): shadow the example; the voice is the model, nothing kept, nothing counted. -->
						<SayIt text={example.text} {language} describedBy="{uid}-ex-{i}" />
					</li>
				{/each}
			</ul>

			<!-- #375: your own journal corrections on this point. -->
			<WatchOutLine {pack} {lessonId} {language} {textLang} />
		</div>

		{#if keyWords.length > 0}
			<section class="key-words" aria-labelledby="grammar-key-words">
				<SectionHeading id="grammar-key-words" text={t('grammar.lesson.keyWords')} />
				<p class="key-word-row">
					{#each keyWords as kw (kw.word)}
						{#if kw.entryId !== null}
							<a href={`/entry/${kw.entryId}`} lang={textLang}>{kw.word}</a>
						{:else}
							<span lang={textLang}>{kw.word}</span>
						{/if}
					{/each}
				</p>
			</section>
		{/if}

		{#if related.length > 0}
			<section class="related" aria-labelledby="grammar-related">
				<SectionHeading id="grammar-related" text={t('grammar.lesson.related')} />
				<ul>
					{#each related as other (other.pack + ':' + other.lesson)}
						<li>
							<a href={grammarHref({ view: 'lesson', pack: other.pack, lesson: other.lesson })}>
								<span lang={textLang}>{other.title}</span>
							</a>
							<span class="related-pack">{other.packName}</span>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		<nav class="neighbours" aria-label={t('grammar.lesson.lessons')}>
			{#if data.view.prev}
				<a href={grammarHref({ view: 'lesson', pack, lesson: data.view.prev })}>
					{t('grammar.lesson.previous')}
				</a>
			{:else}<span></span>{/if}
			{#if data.view.next}
				<a href={grammarHref({ view: 'lesson', pack, lesson: data.view.next })}>{t('grammar.lesson.next')}</a>
			{/if}
		</nav>

		<footer class="credits">
			{data.view.pack.name} · {data.view.pack.license} ·
			{#each creditParts(data.view.pack.attribution) as part, i (i)}{#if 'href' in part}<a
						href={part.href}
						rel="noopener noreferrer"
						target="_blank"
					>
						{part.label}
					</a>{:else}{part.text}{/if}{/each}
		</footer>

		<div class="dock">
			{#if stage !== null && stage !== 'none'}
				<p class="stage">
					<span>
						{stageLabel(stage)}{#if reviewStatus}
							· {reviewStatus.due
								? t('grammar.lesson.dueNow')
								: t('grammar.lesson.nextReview', { when: formatDate(reviewStatus.dueAt) })}{/if}
					</span>
					<span class="stage-bar"><StageBar counts={{ [stage]: 1 }} label={stageLabel(stage)} /></span>
				</p>
			{:else}<span></span>{/if}
			<Button variant="primary" href={practiceHref}>{t('grammar.lesson.practice')}</Button>
		</div>

		<PopupStackView {lookup} {studyWorkspaceId} />
	{/if}
</div>

<style>
	.tags {
		margin-bottom: var(--space-3);
	}

	.summary {
		margin-block: 0 var(--space-2);
	}

	/* The pattern in the accent, bold (GrammarPoint board). */
	.pattern {
		margin-block: 0 var(--space-2);
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}

	.pattern p,
	.body p {
		margin: 0 0 var(--space-2);
		overflow-wrap: anywhere;
	}

	.examples {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.examples li {
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}

	.examples p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.text {
		font-size: var(--font-size-l);
	}

	.target {
		color: var(--reading-accent);
		font-weight: var(--weight-heavy);
	}

	.reading {
		color: var(--reading-accent);
		font-size: var(--font-size-s);
	}

	.translation {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}

	.key-word-row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin: 0;
		font-size: var(--font-size-m);
	}

	.key-word-row a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
	}

	.key-word-row a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.related ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.related li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-2);
		border-bottom: 1px solid var(--hair);
	}

	.related a,
	.neighbours a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		overflow-wrap: anywhere;
	}

	.related a:focus-visible,
	.neighbours a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.related-pack {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.neighbours {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		margin-top: var(--space-4);
	}

	.credits {
		margin-top: var(--space-3);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}

	/* The stage line and the one primary at the bottom (GrammarPoint board). */
	.dock {
		position: sticky;
		bottom: var(--bottom-bar-space, 0px);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		margin-top: var(--space-4);
		padding-block: var(--space-3) calc(var(--space-3) + var(--bottom-safe-pad));
		background: var(--panel);
	}

	.stage {
		display: grid;
		gap: var(--space-1);
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}

	.stage-bar {
		width: 4rem;
	}
</style>
