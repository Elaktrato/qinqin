<script lang="ts">
	// The conversation partner's start page (#185): what it sends and to whom,
	// the start form (an optional topic, from the journal's topic ideas or
	// typed, and a level) and the open conversations. Without AI (gate.off: the
	// switch off or no AI key) only the conversations started before show, to
	// read. Logic: talk.ts, conversations.ts.
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { formatDate } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { Button, Field, InlineChoice, PageHead, Row, SectionHeading, StateNote } from '#lib/ui/index.ts';
	import IdeasPanel from '../IdeasPanel.svelte';
	import type { AiGate } from '../editorLogic';
	import { entryTitle } from '../editorLogic';
	import { journalHref } from '../route';
	import { LEVELS, LIMITS, listConversations, startConversation } from './conversations';
	import { defaultLevel, levelLabel, startBody, turnErrorText } from './talk';
	import { ApiError } from '#lib/api/client.ts';
	import type { ConversationSummary, Level } from './types';

	let {
		workspaceId,
		gate,
		studyLang,
		explanationLang = 'en'
	}: { workspaceId: number; gate: AiGate; studyLang: string; explanationLang?: string } = $props();

	let list = $state<ConversationSummary[] | null>(null);
	let listError = $state('');
	let topic = $state('');
	let level = $state<Level>('beginner');
	// The learner's own pick wins over the default the list gives.
	let levelPicked = $state(false);
	let starting = $state(false);
	let startError = $state('');

	const levelOptions = LEVELS.map((value) => ({ value, label: levelLabel(value) }));

	$effect(() => {
		const ws = workspaceId;
		listConversations(ws).then(
			(found) => {
				list = found;
				if (!levelPicked) level = defaultLevel(found);
			},
			() => (listError = t('journal.talk.listFailed'))
		);
	});

	async function start(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (starting) return;
		starting = true;
		startError = '';
		try {
			const body = startBody(topic, level);
			const c = await startConversation(workspaceId, body.topic, body.level);
			await goto(journalHref({ view: 'conversation', id: c.id }));
		} catch (err) {
			startError =
				err instanceof ApiError && err.code === 'conversation_limit'
					? turnErrorText(err)
					: errorText(err, t('journal.talk.startFailed'));
		} finally {
			starting = false;
		}
	}
</script>

<!-- #362 part 2 (TalkStart board): the head, the intro, the level as an underline choice, the topic and Start as the
     one primary, the topic ideas, your conversations as rows. -->
<div class="talk">
	<PageHead
		title={t('journal.talk.title')}
		back={journalHref({ view: 'list' })}
		backLabel={t('journal.list.allEntries')}
	/>
	{#if !gate.off}
		<p class="intro">{t('journal.talk.intro')}</p>

		<form class="start" onsubmit={start} aria-labelledby="talk-start">
			<SectionHeading id="talk-start" text={t('journal.talk.startHeading')} />
			<InlineChoice
				label={t('journal.talk.levelLabel')}
				bind:value={level}
				options={levelOptions}
				onchange={() => (levelPicked = true)}
			/>
			<Field
				label={t('journal.talk.topic')}
				bind:value={topic}
				hint={t('journal.talk.topicHint')}
				maxlength={LIMITS.topicRunes}
				lang={studyLang}
			/>
			<Button variant="primary" wide type="submit" disabled={starting}>
				{starting ? t('journal.talk.starting') : t('journal.talk.start')}
			</Button>
			{#if startError}<p class="error" role="alert">{startError}</p>{/if}
			<p class="privacy">
				{t('journal.talk.privacy', { messages: LIMITS.contextMessages, words: LIMITS.wordSample })}
			</p>
		</form>
	{/if}

	<!-- The ideas panel is its own section, named by its own heading. -->
	<div class="ideas">
		<IdeasPanel
			{workspaceId}
			{gate}
			onstart={(title) => (topic = entryTitle(title))}
			title={t('journal.talk.ideasHeading')}
			{studyLang}
			{explanationLang}
		/>
	</div>

	<section aria-labelledby="talk-open">
		<SectionHeading id="talk-open" text={t('journal.talk.openHeading')} />
		{#if listError}
			<StateNote kind="error" layout="inline" text={listError} />
		{:else if list === null}
			<p role="status">{t('common.loading')}</p>
		{:else if list.length === 0}
			<p class="hint">{t('journal.talk.none')}</p>
		{:else}
			<ul class="open">
				{#each list as c (c.id)}
					<li>
						<Row
							label={c.topic || t('journal.talk.untitled')}
							lang={c.topic ? studyLang : undefined}
							sub={`${levelLabel(c.level)} · ${t('journal.talk.messages', { count: c.messageCount })} · ${formatDate(c.updatedAt)}`}
							href={journalHref({ view: 'conversation', id: c.id })}
						/>
					</li>
				{/each}
			</ul>
		{/if}
	</section>
</div>

<style>
	.talk {
		display: grid;
		gap: var(--space-5);
		max-width: 44rem;
	}
	.intro,
	.privacy,
	.hint {
		margin: 0;
	}
	.privacy,
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.start {
		display: grid;
		gap: var(--space-3);
	}
	/* The gap and the heading's margin make its 1rem step to the choice. */
	.start > :global(.section-heading) {
		margin-bottom: var(--space-1);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.open {
		margin: 0;
		padding: 0;
		list-style: none;
	}
</style>
