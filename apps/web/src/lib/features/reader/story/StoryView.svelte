<script lang="ts">
	// A story from your due words (/reader/story, docs/contracts/story/): the words of the cards due next (pick.ts),
	// all ticked; the learner may untick some, picks a level and an optional topic, and their AI provider writes a
	// short graded story around them. It is kept as a library text of the workspace (source "story"), which then
	// opens in the reader. Writing needs an AI key (own or the server's) and the upload permission (#319).
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { EXAMPLE_LEVELS, type ExampleLevel } from '#lib/api/examples.ts';
	import { writeStory, type StoryWord } from '#lib/api/story.ts';
	import { useSession } from '#lib/context/context.ts';
	import { levelLabel } from '#lib/entry/examples/examples.ts';
	import { aiReady } from '#lib/features/aiReady.svelte.ts';
	import { getJournalSettings } from '#lib/features/journal/store.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button, CheckGrid, Field, PageHead, Select } from '#lib/ui/index.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { bookHref, LIBRARY_HREF } from '../route';
	import { initialUploadLanguage } from '../uploadLanguage';
	import { loadStoryWords } from './loadWords';
	import { MAX_STORY_TOPIC, MIN_STORY_WORDS } from './pick';

	const session = useSession();
	// A pinned reading shows beside its word unless the workspace hides that romanisation (#284).
	const romanisation = useRomanisation();
	const workspace = $derived(session.workspaces.current);
	const language = $derived(initialUploadLanguage(workspace?.language ?? null));
	const allowed = $derived(session.permissions.can('uploadTexts'));

	/** The AI switch is on and the learner has an AI key (aiReady): the page is offered only then. */
	const available = $derived(aiReady(session));
	/** The status is known: without AI the page goes back to the library (its tile is hidden there too). */
	const settled = $derived(session.ai.settled);
	/** null while the cards are read. */
	let words = $state<StoryWord[] | null>(null);
	let loadError = $state('');
	let chosen = $state<string[]>([]);
	let level = $state<ExampleLevel>('beginner');
	let topic = $state('');
	let busy = $state(false);
	let error = $state('');
	/** Cleared when the page goes away: a story that arrives later stays in the library, the learner stays put. */
	let alive = true;
	$effect(() => () => {
		alive = false;
	});

	const enough = $derived(chosen.length >= MIN_STORY_WORDS);
	const topicError = $derived(
		Array.from(topic.trim()).length > MAX_STORY_TOPIC
			? t('reader.story.topicTooLong', { max: MAX_STORY_TOPIC })
			: ''
	);

	$effect(() => {
		if (settled && !available) void goto(LIBRARY_HREF, { replaceState: true });
	});

	$effect(() => {
		const id = workspace?.id;
		if (id === undefined || !language) return;
		let live = true;
		words = null;
		loadError = '';
		loadStoryWords(session, id).then(
			(w) => {
				if (!live) return;
				words = w;
				chosen = w.map((x) => x.written);
			},
			(err) => {
				if (live) loadError = errorText(err, t('reader.story.loadFailed'));
			}
		);
		return () => {
			live = false;
		};
	});

	async function write(): Promise<void> {
		if (!workspace || !words || !enough || topicError) return;
		const workspaceId = workspace.id;
		busy = true;
		error = '';
		try {
			const explanationLanguage = await getJournalSettings(workspaceId).then(
				(s) => s.explanationLanguage,
				() => 'en'
			);
			const picked = words.filter((w) => chosen.includes(w.written));
			const story = await writeStory({ workspaceId, level, words: picked, topic, explanationLanguage });
			if (alive) await goto(bookHref(story.book.id));
		} catch (err) {
			error = errorText(err, t('reader.story.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<div class="page-body story">
	<PageHead title={t('reader.story.title')} back={LIBRARY_HREF} backLabel={t('reader.sources.back')}>
		{#snippet actions()}
			{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
		{/snippet}
	</PageHead>
	{#if !workspace}
		<p class="hint">{t('reader.sources.chooseWorkspace')}</p>
	{:else if !language}
		<p class="hint">{t('reader.library.unsupported')}</p>
	{:else if !allowed}
		<p class="hint">{t('groups.permissions.off.uploadTexts')}</p>
	{:else if loadError}
		<p class="error" role="alert">{loadError}</p>
	{:else if words === null || !available}
		<p class="hint" role="status">{t('reader.story.loading')}</p>
	{:else if words.length < MIN_STORY_WORDS}
		<p class="hint">{t('reader.story.tooFew', { min: MIN_STORY_WORDS })}</p>
	{:else}
		<p class="hint">{t('reader.story.intro')}</p>
		<CheckGrid
			label={t('reader.story.words')}
			bind:values={chosen}
			options={words.map((w) => ({
				value: w.written,
				label: w.written,
				lang: language,
				sub: romanisation.text(w.reading, language) || undefined
			}))}
		/>
		{#if !enough}<p class="hint" role="status">{t('reader.story.pickMore', { min: MIN_STORY_WORDS })}</p>{/if}
		<div class="choices">
			<Select
				label={t('reader.story.level')}
				bind:value={level}
				options={EXAMPLE_LEVELS.map((value) => ({ value, label: levelLabel(value) }))}
			/>
			<Field
				label={t('reader.story.topic')}
				hint={t('reader.story.topicHint')}
				error={topicError}
				bind:value={topic}
			/>
		</div>
		<Button {busy} disabled={busy || !enough || topicError !== ''} onclick={write}>
			{busy ? t('reader.story.writing') : t('reader.story.write')}
		</Button>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	{/if}
</div>

<style>
	.story {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.choices {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
