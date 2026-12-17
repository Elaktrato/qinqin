<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { formatDate } from '#lib/i18n/format.ts';
	import { onDestroy, onMount, untrack } from 'svelte';
	import { aiErrorView, type AiErrorView } from './aiErrors';
	import { answeredBy } from './answeredBy';
	import Button from '#lib/ui/Button.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { requestSuggestions } from './api';
	import type { AiGate } from './editorLogic';
	import { loadProviderNames } from './providerNames';
	import { pollForReview } from './reviewPoll';
	import { getSuggestions } from './store';
	import type { Suggestions } from './types';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	let {
		workspaceId,
		gate,
		onstart,
		title = t('journal.ideas.title'),
		studyLang,
		explanationLang
	}: {
		workspaceId: number;
		gate: AiGate;
		onstart: (title: string) => void;
		title?: string;
		studyLang?: string;
		explanationLang?: string;
	} = $props();

	const ws = untrack(() => workspaceId);
	// The gate's hint (AI off on the server, no key) describes the disabled Get ideas, as the editor's buttons do.
	const uid = $props.id();
	const hintId = `${uid}-hint`;
	const aborter = new AbortController();
	onDestroy(() => aborter.abort());

	let suggestions = $state<Suggestions | null>(null);
	let busy = $state(false);
	let status = $state('');
	let failure = $state<AiErrorView | null>(null);

	let names = $state<Map<string, string> | null>(null);
	const providerName = $derived(
		suggestions?.provider && names ? (names.get(suggestions.provider) ?? suggestions.provider) : undefined
	);

	onMount(() => {
		void loadProviderNames(session.caches.providerNames).then((m) => (names = m));
		getSuggestions(ws).then(
			(s) => (suggestions = s),
			() => {}
		);
	});

	async function ask(): Promise<void> {
		if (busy || !gate.enabled) return;
		busy = true;
		failure = null;
		status = t('journal.ideas.looking');
		const since = suggestions?.createdAt ?? '';
		try {
			suggestions = await requestSuggestions(ws, aborter.signal);
			status = t('journal.ideas.ready');
		} catch (err) {
			if (aborter.signal.aborted) return;
			const view = aiErrorView(err, 'ideas');
			if (view.poll) {
				status = t('journal.ideas.waiting');
				const late = await pollForReview(() => getSuggestions(ws), since, {
					signal: aborter.signal
				});
				if (aborter.signal.aborted) return;
				if (late) {
					suggestions = late;
					status = t('journal.ideas.ready');
					busy = false;
					return;
				}
			}
			status = '';
			failure = view;
		} finally {
			busy = false;
		}
	}

	function when(iso: string): string {
		const d = new Date(iso);
		return Number.isNaN(d.getTime()) ? '' : formatDate(d);
	}
</script>

<!-- #362 part 2 (JournalEditor board "Ideas"): the section heading with Get ideas as its quiet action, each idea its
     title, prompt and the words to try as one line, and Start an entry as quiet text. Not shown at all while the
     learner's AI switch is off (gate.off). -->
{#if !gate.off}<section class="ideas" aria-labelledby="ideas-heading">
		<SectionHeading id="ideas-heading" text={title}>
			{#snippet actions()}
				<Button
					variant="plain"
					onclick={ask}
					disabled={busy || !gate.enabled}
					aria-describedby={gate.hint ? hintId : undefined}
				>
					{busy ? t('journal.ideas.working') : t('journal.ideas.get')}
				</Button>
			{/snippet}
		</SectionHeading>
		{#if gate.hint}
			<p id={hintId} class="hint">
				{gate.hint}{#if gate.settingsLink}
					{' '}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
			</p>
		{/if}
		<div class="live" aria-live="polite">{status}</div>
		{#if failure}
			<p class="error" role="alert">
				{failure.text}
				{#if failure.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
			</p>
		{/if}

		{#if suggestions && suggestions.items.length > 0}
			<p class="hint">
				{t('journal.ideas.from', { date: when(suggestions.createdAt) })}{#if suggestions.model}
					· {answeredBy(suggestions.model, providerName)}{/if}
			</p>
			<ul>
				{#each suggestions.items as item, i (i)}
					<li>
						<h3 lang={studyLang}>{item.title}</h3>
						<p class="prompt" lang={explanationLang}>{item.prompt}</p>
						{#if item.words.length > 0}
							<p class="words">
								<span class="words-label">{t('journal.ideas.words')}</span>
								<span lang={studyLang}>{item.words.join(' · ')}</span>
							</p>
						{/if}
						<Button variant="plain" onclick={() => onstart(item.title)}>
							{t('journal.ideas.start')}
							<span class="sr">: {item.title}</span>
						</Button>
					</li>
				{/each}
			</ul>
		{:else if suggestions}
			<p class="hint">{t('journal.ideas.none')}</p>
		{/if}
	</section>{/if}

<style>
	.hint {
		margin: var(--space-1) 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.live {
		min-height: 1.4em;
	}

	.ideas > ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.ideas > ul > li {
		display: grid;
		justify-items: start;
		gap: var(--space-1);
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}

	h3 {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-strong);
		overflow-wrap: anywhere;
	}

	.prompt,
	.words {
		margin: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.words-label {
		font-weight: var(--weight-strong);
		color: var(--text);
	}

	.words-label::after {
		content: ' ';
	}

	.error {
		color: var(--readable-bad);
	}

	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
