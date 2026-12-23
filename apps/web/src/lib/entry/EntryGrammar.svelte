<script lang="ts">
	// The entry page's Grammar section: the grammar lessons that name the word among their key words
	// (docs/contracts/grammar/README.md "Key words"), each a link to the lesson. Shown while the Grammar feature is on.
	import { t } from '#lib/i18n/index.ts';
	import type { GrammarLink } from '#lib/api/types.ts';
	import { grammarHref } from '#lib/features/grammar/route.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { oneLessonEach } from '#lib/features/grammar/explanation.ts';
	import { explanationPrefs } from '#lib/features/grammar/review/review.ts';
	import { useSession } from '#lib/context/context.ts';

	let { lessons, language }: { lessons: readonly GrammarLink[]; language: string } = $props();
	const session = useSession();
	// One link per lesson (#766): of a lesson in several explanation languages, the workspace's.
	const shown = $derived(
		oneLessonEach(
			lessons,
			explanationPrefs(session, { language, settings: session.workspaces.current?.settings ?? {} })
		)
	);
</script>

<section class="section grammar" aria-labelledby="grammar-heading">
	<SectionHeading id="grammar-heading" text={t('entry.grammar.heading')} />
	<ul class="grammar-list">
		{#each shown as lesson (lesson.point)}
			<li>
				<a href={grammarHref({ view: 'lesson', pack: lesson.pack, lesson: lesson.lesson })}>{lesson.title}</a>
			</li>
		{/each}
	</ul>
	<p class="grammar-note">{t('entry.grammar.note')}</p>
</section>

<style>
	.grammar-list {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.grammar-list a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.grammar-note {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
