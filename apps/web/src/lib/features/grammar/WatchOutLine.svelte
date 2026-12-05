<script lang="ts">
	// The watch-out line of a grammar point (#375): the learner's own journal corrections that
	// match the point, each linked to its entry. Shown only in a workspace of the lesson's language
	// with the journal switched on, and only when something matches; nothing at all when nothing
	// matches, offline or when the request fails (the lesson does not depend on it). The quote and
	// the correction are the learner's text and the model's: plain text only. No romanisation.
	import { t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { journalHref } from '#lib/features/journal/route.ts';
	import { loadWatchOut, type WatchOut, type WatchOutItem } from './watchOut';

	let { pack, lessonId, language, textLang }: { pack: string; lessonId: string; language: string; textLang: string } =
		$props();

	const session = useSession();
	const primary = (code: string) => code.toLowerCase().split('-')[0];
	const journalOn = $derived(
		session.features.status === 'ready' && session.features.list.find((s) => s.id === 'journal')?.enabled !== false
	);
	const workspaceId = $derived(
		session.workspaces.current && language !== '' && primary(session.workspaces.current.language) === primary(language)
			? session.workspaces.current.id
			: null
	);

	let data = $state<WatchOut | null>(null);

	$effect(() => {
		const ws = workspaceId;
		data = null;
		if (ws === null || !journalOn) return;
		let cancelled = false;
		void loadWatchOut(ws, pack, lessonId).then(
			(answer) => {
				if (!cancelled && session.alive) data = answer;
			},
			() => {
				// The line is extra: a failure shows the lesson without it.
			}
		);
		return () => {
			cancelled = true;
		};
	});

	function entryName(item: WatchOutItem): string {
		const title = item.title.trim() || t('journal.untitled');
		return item.date ? t('grammar.watchOut.entry', { title, date: formatDay(item.date) }) : title;
	}
</script>

{#if data && data.items.length > 0}
	<aside class="watch-out" aria-labelledby="grammar-watch-out">
		<h2 id="grammar-watch-out">{t('grammar.watchOut.title')}</h2>
		<p class="intro">{t('grammar.watchOut.intro')}</p>
		<ul>
			{#each data.items as item (item.entryId + ':' + item.annotationId)}
				<li>
					<p class="fix">
						<Msg key="grammar.watchOut.fix" args={{ quote: item.quote, correction: item.correction }}>
							{#snippet quote(text: string)}<span class="quote" lang={textLang}>{text}</span>{/snippet}
							{#snippet correction(text: string)}<span class="correction" lang={textLang}>{text}</span>{/snippet}
						</Msg>
					</p>
					<a href={journalHref({ view: 'entry', id: item.entryId })}>{entryName(item)}</a>
				</li>
			{/each}
		</ul>
		{#if data.more > 0}
			<p class="more">{t('grammar.watchOut.more', { count: data.more })}</p>
		{/if}
	</aside>
{/if}

<style>
	/* The current design: a rule in the warning colour, as the pattern has one in the accent (#106); no box. */
	.watch-out {
		margin-block: 0 var(--space-4);
		padding-inline-start: var(--space-3);
		box-shadow: inset 2px 0 0 var(--warn);
	}

	h2 {
		margin-block: 0 var(--space-1);
		font-size: var(--font-size-m);
	}

	.intro,
	.more {
		margin-block: 0 var(--space-1);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	li + li {
		margin-top: var(--space-2);
	}

	.fix {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.quote {
		text-decoration: line-through;
		text-decoration-color: var(--readable-muted);
	}

	.correction {
		font-weight: var(--weight-medium);
	}

	a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}

	a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
