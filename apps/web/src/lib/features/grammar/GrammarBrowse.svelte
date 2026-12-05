<script lang="ts">
	import { NOTEBOOK_HREF } from '#lib/notebook/href.ts';
	import { t } from '#lib/i18n/index.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { browseView, shortLevelName, topicsOf } from './browse';
	import { topicLabel } from './topics';
	import { grammarHref } from './route';
	import { loadReview, type ReviewData } from './review/review';
	import type { Scheme } from '#lib/api/types.ts';
	import { Button, Chip, Section, Select } from '#lib/ui/index.ts';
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
		void Promise.all([loadReview(session, ws, now), getSchemes().catch(() => [] as Scheme[])]).then(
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
	const view = $derived(data === null ? null : browseView(data.packs, schemes, data.progress, data.states, now, topic));
	const levels = $derived(view?.levels ?? []);
	const anchor = (id: string) => `grammar-level-${id}`;
	const toReview = $derived(data === null ? 0 : data.round.due + data.round.new);
	// The soonest review of an installed learned point (when nothing is due).
	const nextReview = $derived.by(() => {
		let min: number | null = null;
		for (const s of data?.states.values() ?? []) {
			if (!data!.titles.has(s.point)) continue;
			const at = Date.parse(s.due);
			if (min === null || at < min) min = at;
		}
		return min;
	});
	const learned = $derived(nextReview !== null);
</script>

<div class="page-body grammar">
	<h1>
		{t('grammar.title')}{#if workspace}<span class="lang"> · {languageLabel(workspace.language)}</span>{/if}
	</h1>

	{#if workspace === null}
		<p>{t('grammar.chooseWorkspace')}</p>
	{:else if error}
		<p class="error" role="alert">{error}</p>
	{:else if data === null}
		<p role="status">{t('common.loading')}</p>
	{:else if levels.length === 0 && topic === ''}
		<p>
			<Msg key="grammar.none">{#snippet link(text: string)}<a href="/sources">{text}</a>{/snippet}</Msg>
		</p>
	{:else}
		<p><a href={NOTEBOOK_HREF}>{t('study.notebook.link')}</a></p>
		{#if learned}
			<Section title={t('grammar.review.title')}>
				{#if toReview > 0}
					<p class="due-line">{t('grammar.review.dueCount', { count: toReview })}</p>
					<div class="actions"><Button variant="primary" href={grammarHref({ view: 'review' })}>{t('grammar.review.start')}</Button></div>
				{:else}
					<p class="due-line">{t('grammar.review.nextDue', { when: formatDate(nextReview!) })}</p>
				{/if}
			</Section>
		{/if}
		{#if topicOptions.length > 1}
			<div class="topic"><Select label={t('grammar.browse.topic')} bind:value={topic} options={topicOptions} /></div>
		{/if}
		{#if levels.length > 1}
			<nav class="jump" aria-label={t('grammar.browse.levels')}>
				{#each levels as level (level.id)}<a href={`#${anchor(level.id)}`}>{shortLevelName(level.name)}</a>{/each}
			</nav>
		{/if}
		{#each levels as level (level.id)}
			<Section>
				<h2 class="level" id={anchor(level.id)}>
					{level.name}
					{#each level.badges as badge (badge)}<Chip>{badge}</Chip>{/each}
				</h2>
				{#each level.groups as group (group.packId)}
					{#if level.groups.length > 1}<h3 class="pack">{group.packName}</h3>{/if}
					<ul class="lessons">
						{#each group.lessons as lesson (lesson.id)}
							<li>
								<a class="lesson" href={grammarHref({ view: 'lesson', pack: group.packId, lesson: lesson.id })}>
									<span class="done" aria-hidden="true">{lesson.progress ? '✓' : ''}</span>
									<span class="text">
										<span class="title">{lesson.title}</span>
										<span class="summary">{lesson.summary}</span>
										{#if lesson.samePoint}
											<span class="same">{t('grammar.browse.sameAs', { title: lesson.samePoint.title, level: lesson.samePoint.level })}</span>
										{/if}
										{#if lesson.review}
											<span class="status" class:due={lesson.review.due}>
												{lesson.review.due
													? t('grammar.review.rowDue')
													: t('grammar.review.rowNext', { when: formatDate(lesson.review.dueAt) })}
												· {lesson.review.lastReviewed
													? t('grammar.review.rowLast', { when: formatDate(lesson.review.lastReviewed) })
													: t('grammar.review.rowLearned', { when: formatDate(lesson.review.learnedAt) })}
											</span>
										{/if}
									</span>
									{#if lesson.progress}
										<span class="score">
											<span class="visually-hidden">{`${t('grammar.bestScore')} `}</span>{lesson.progress.best}/{lesson.progress
												.total}
										</span>
									{/if}
								</a>
								{#if lesson.also.length > 0}
									<p class="also">
										<span class="also-label">{t('grammar.browse.alsoIn', { pack: lesson.also[0].packName })}</span>
										{#each lesson.also as other (other.packId + ':' + other.id)}
											<a href={grammarHref({ view: 'lesson', pack: other.packId, lesson: other.id })}
												>{#if other.progress}<span aria-hidden="true">✓ </span><span class="visually-hidden"
														>{`${t('grammar.browse.done')} `}</span
													>{/if}{other.title}</a
											>
										{/each}
									</p>
								{/if}
							</li>
						{/each}
					</ul>
				{/each}
			</Section>
		{/each}
		<Section>
			{#each view?.credits ?? [] as credit (credit.packId)}
				<p class="credits">{credit.packName}: {credit.license} · {credit.attribution}</p>
			{/each}
		</Section>
	{/if}
</div>

<style>
		/* No second page container: .page-body owns the column (#106). */
	.lang {
		font-weight: var(--weight-regular);
		color: var(--readable-muted);
	}

	.level {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin-block: 0 var(--space-1);
		font-size: var(--font-size-l);
		scroll-margin-top: var(--space-6);
	}

	/* The topic filter (#373): one field, never wider than the column. */
	.topic {
		max-width: 20rem;
	}

	/* The jump links to each level: a long list on a phone (OpenJLPT plan, Task B). */
	.jump {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
	}

	.jump a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
	}

	.pack {
		margin-block: var(--space-3) 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}

	.same {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	/* The same point in a later pack, inside the row it shares (no row of its own). */
	.also {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		column-gap: var(--space-3);
		margin: 0;
		padding-inline-start: calc(1.25rem + var(--space-3));
		padding-block-end: var(--space-1);
		font-size: var(--font-size-s);
	}

	.also-label {
		color: var(--readable-muted);
	}

	.also a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		overflow-wrap: anywhere;
	}

	/* Points are hairline rows, not cards (#106). */
	.lessons {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.lessons li + li {
		border-top: 1px solid var(--hair);
	}

	.lesson {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		min-height: var(--hit);
		padding-block: var(--space-2);
		color: inherit;
		text-decoration: none;
	}

	.lesson:hover .title {
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}

	.lesson:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.done {
		width: 1.25rem;
		color: var(--good);
		font-weight: var(--weight-strong);
		text-align: center;
	}

	.text {
		display: grid;
		flex: 1;
		min-width: 0;
	}

	.title {
		font-weight: var(--weight-medium);
	}

	.summary {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.status {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.status.due {
		color: var(--text);
		font-weight: var(--weight-medium);
	}

	.due-line {
		margin-block: 0 var(--space-2);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.score {
		font-variant-numeric: tabular-nums;
		font-weight: var(--weight-medium);
	}

	.credits {
		margin-block: 0 var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
