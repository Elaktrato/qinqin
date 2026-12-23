<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { formatNumber, languageName } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { grammarLanguagePatch } from './explanation';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { browseView, pointGlyph, topicsOf } from './browse';
	import { topicLabel } from './topics';
	import { grammarHref } from './route';
	import { loadReview, type ReviewData } from './review/review';
	import type { Scheme } from '#lib/api/types.ts';
	import {
		Button,
		PageHead,
		PointRow,
		SearchField,
		SectionHeading,
		Select,
		Skeleton,
		StateNote
	} from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	const workspace = $derived(session.workspaces.current);

	// The packs, each lesson's progress and each learned point's review (#181), read together.
	let data = $state.raw<ReviewData | null>(null);
	let schemes = $state<Scheme[]>([]);
	let error = $state('');
	let seq = 0;
	const now = Date.now();
	// The chosen topic (#373); another workspace starts with every lesson.
	let topic = $state('');

	$effect(() => {
		const ws = workspace;
		if (ws === null) return;
		const mine = ++seq;
		data = null;
		error = '';
		topic = '';
		void Promise.all([
			loadReview(session, ws, now),
			getSchemes(session.caches.schemeList).catch(() => [] as Scheme[])
		]).then(
			([d, s]) => {
				if (mine !== seq) return;
				data = d;
				schemes = s;
			},
			() => {
				if (mine === seq) error = t('grammar.loadFailed');
			}
		);
	});

	// The topic filter (#373): the tags the installed lessons carry, by label; '' shows every lesson.
	const topicOptions = $derived.by(() => {
		const tags = data === null ? [] : topicsOf(data.packs);
		const options = tags.map((tag) => ({ value: tag, label: topicLabel(tag) }));
		options.sort((a, b) => a.label.localeCompare(b.label));
		return [{ value: '', label: t('grammar.browse.allTopics') }, ...options];
	});
	// The explanation language (#766): shown when the lessons of the workspace's language come in more than one; the
	// choice is the workspace's (settings key grammarLanguage) and the list reloads with it.
	const languageOptions = $derived(
		(data?.languages ?? []).map((code) => ({ value: code, label: languageName(code) }))
	);
	let languageError = $state('');
	async function chooseLanguage(code: string): Promise<void> {
		const ws = workspace;
		if (ws === null || code === data?.language) return;
		languageError = '';
		try {
			await session.workspaces.setSettings(ws.id, grammarLanguagePatch(code));
		} catch (err) {
			languageError = errorText(err, t('settings.saveFailed'));
		}
	}
	// The search (#360, Grammar board): titles and summaries.
	let search = $state('');
	const view = $derived(
		data === null ? null : browseView(data.packs, schemes, data.progress, data.states, now, topic, search)
	);
	const levels = $derived(view?.levels ?? []);
	const anyLessons = $derived((data?.packs ?? []).some((p) => (p.lessons ?? []).length > 0));
	const toReview = $derived(data === null ? 0 : data.round.due + data.round.new);
	const lang = $derived(studyLang(workspace?.language) ?? workspace?.language);
</script>

<div class="page-body grammar">
	<PageHead title={t('grammar.title')} back="/study">
		{#snippet actions()}
			{#if toReview > 0}
				<Button variant="plain" href={grammarHref({ view: 'review' })}>
					{t('grammar.browse.review', { count: toReview })}
				</Button>
			{/if}
		{/snippet}
	</PageHead>

	{#if workspace === null}
		<StateNote kind="no-workspace" text={t('grammar.chooseWorkspace')} />
	{:else if error}
		<StateNote kind="error" text={error} />
	{:else if data === null}
		<Skeleton count={6} />
	{:else if !anyLessons}
		<StateNote kind="empty" title={t('grammar.browse.emptyTitle')}>
			<Msg key="grammar.none">{#snippet link(text: string)}<a href="/sources">{text}</a>{/snippet}</Msg>
		</StateNote>
	{:else}
		<div class="filters">
			<SearchField
				label={t('grammar.browse.search')}
				placeholder={t('grammar.browse.searchPlaceholder')}
				bind:value={search}
			/>
			{#if languageOptions.length > 1}
				<div class="topic">
					<Select
						label={t('grammar.browse.explainedIn')}
						value={data.language ?? ''}
						options={languageOptions}
						error={languageError || undefined}
						onchange={(e) => void chooseLanguage(e.currentTarget.value)}
					/>
				</div>
			{/if}
			{#if topicOptions.length > 1}
				<div class="topic">
					<Select label={t('grammar.browse.topic')} bind:value={topic} options={topicOptions} />
				</div>
			{/if}
		</div>
		{#if levels.length === 0}
			<p class="none" role="status">{t('grammar.browse.noMatch')}</p>
		{/if}
		{#each levels as level (level.id)}
			<section class="level" aria-labelledby="grammar-level-{level.id}">
				<SectionHeading id="grammar-level-{level.id}" text={level.name}>
					{#snippet actions()}
						<span class="count">
							{#each level.badges as badge (badge)}<span class="badge">{badge}</span>{/each}
							{t('grammar.browse.learned', {
								learned: formatNumber(level.learned),
								total: formatNumber(level.total)
							})}
						</span>
					{/snippet}
				</SectionHeading>
				{#each level.groups as group (group.packId)}
					{#if level.groups.length > 1}<h3 class="pack">{group.packName}</h3>{/if}
					<ul class="lessons">
						{#each group.lessons as lesson (lesson.id)}
							{@const mark = pointGlyph(lesson.title, lesson.summary)}
							<li>
								<!-- Stacked (#491): the pattern, its meaning, the note; a check once a lesson run is finished. -->
								<PointRow
									href={grammarHref({ view: 'lesson', pack: group.packId, lesson: lesson.id })}
									pattern={mark.glyph ?? mark.label}
									lang={mark.glyph ? lang : undefined}
									meaning={mark.glyph ? mark.label : undefined}
									note={lesson.samePoint
										? t('grammar.browse.sameAs', {
												title: lesson.samePoint.title,
												level: lesson.samePoint.level
											})
										: undefined}
									value={lesson.review?.due ? t('grammar.browse.due') : undefined}
									tone="accent"
									done={lesson.progress ? t('grammar.browse.lessonDone') : undefined}
								/>
							</li>
						{/each}
					</ul>
				{/each}
			</section>
		{/each}
		<footer class="credits">
			{#each view?.credits ?? [] as credit (credit.packId)}
				<p>{credit.packName}: {credit.license} · {credit.attribution}</p>
			{/each}
		</footer>
	{/if}
</div>

<style>
	.filters {
		display: grid;
		gap: var(--space-2);
	}
	.topic {
		max-width: 20rem;
	}
	.none {
		color: var(--readable-muted);
	}
	.count {
		display: inline-flex;
		align-items: baseline;
		gap: var(--space-2);
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.pack {
		margin: var(--space-3) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.lessons {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.credits {
		margin-top: var(--space-5);
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.credits p {
		margin: 0;
	}
</style>
