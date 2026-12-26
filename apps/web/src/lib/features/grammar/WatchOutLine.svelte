<script lang="ts">
	import { primaryLanguage } from '#lib/languages/primary.ts';
	// The watch-out line of a grammar point (#375; restyled for the GrammarPoint board, #360: a section heading, the
	// learner's own sentence struck through, the correction and the entry under it): the learner's own journal corrections that
	// match the point, each linked to its entry. Shown only in a workspace of the lesson's language
	// with the journal switched on, and only when something matches; nothing at all when nothing
	// matches, offline or when the request fails (the lesson does not depend on it). The quote and
	// the correction are the learner's text and the model's: plain text only. No romanisation.
	import { t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { useSession } from '#lib/context/context.ts';
	import { journalHref } from '#lib/features/journal/route.ts';
	import { loadWatchOut, type WatchOut, type WatchOutItem } from './watchOut';

	let { pack, lessonId, language, textLang }: { pack: string; lessonId: string; language: string; textLang: string } =
		$props();

	const session = useSession();
	const journalOn = $derived(
		session.features.status === 'ready' && session.features.list.find((s) => s.id === 'journal')?.enabled !== false
	);
	const workspaceId = $derived(
		session.workspaces.current &&
			language !== '' &&
			primaryLanguage(session.workspaces.current.language) === primaryLanguage(language)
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
	<section class="watch-out" aria-labelledby="grammar-watch-out">
		<SectionHeading id="grammar-watch-out" text={t('grammar.watchOut.title')} />
		<ul>
			{#each data.items as item (item.entryId + ':' + item.annotationId)}
				<li>
					<p class="quote" lang={textLang}>{item.quote}</p>
					<p class="fix">
						<Msg key="grammar.watchOut.fix" args={{ quote: item.quote, correction: item.correction }}>
							{#snippet quote(text: string)}<span lang={textLang}>{text}</span>{/snippet}
							{#snippet correction(text: string)}<span class="correction" lang={textLang}>
									{text}
								</span>{/snippet}
						</Msg>
						· <a href={journalHref({ view: 'entry', id: item.entryId })}>{entryName(item)}</a>
					</p>
				</li>
			{/each}
		</ul>
		{#if data.more > 0}
			<p class="more">{t('grammar.watchOut.more', { count: data.more })}</p>
		{/if}
	</section>
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	li {
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.quote {
		font-size: var(--font-size-l);
		text-decoration: line-through;
		text-decoration-color: var(--readable-muted);
	}

	.fix,
	.more {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.more {
		margin-top: var(--space-2);
	}

	.correction {
		color: var(--text);
		font-weight: var(--weight-bold);
	}

	a {
		overflow-wrap: anywhere;
	}

	a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
