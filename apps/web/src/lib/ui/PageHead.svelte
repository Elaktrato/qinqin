<script lang="ts">
	// The head of a page inside a place (v0.11.0 design §5, §8; Decks, DeckMine, Grammar, Scripts, LessonStart): a
	// 56px bar with the back link (a 44px chevron, named), the page's title (20px, 800: above a section heading's 17px) and its actions at the end —
	// quiet text links or IconButtons. With `big` the bar keeps only the back link and the actions, and the title
	// sits under it in 26px with an optional sub line (one deck: "600 words · 31 due now"). The title is the page's
	// h1 either way, so the outline and the screen reader start at it.
	//
	// API: <PageHead title back? backLabel? big? sub? focusable? actions? />
	//   back       the back link's href (none: no back link, the title starts the bar)
	//   backLabel  its accessible name (default "Back")
	//   onback     runs on the back link's click (it may cancel the navigation and go its own way)
	//   big        the title under the bar in the large size
	//   sub        a muted line under a big title
	//   kicker     with big, a line in the bar where the title would be ("Unit 4 · lesson 6"); not a heading
	//   lang       the title's language (a deck named in the studied language)
	//   focusable  the title takes script focus (tabindex="-1"), for a view change
	//   actions    a snippet at the end of the bar
	//   lead       with big, a snippet before the title and its sub line (a person's Face on a profile, #364)
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import IconButton from './IconButton.svelte';

	let {
		title,
		back,
		backLabel,
		onback,
		big = false,
		sub,
		kicker,
		lang,
		focusable = false,
		actions,
		lead
	}: {
		title: string;
		back?: string;
		backLabel?: string;
		onback?: (event: MouseEvent) => void;
		big?: boolean;
		sub?: string;
		kicker?: string;
		lang?: string;
		focusable?: boolean;
		actions?: Snippet;
		lead?: Snippet;
	} = $props();
</script>

<header class="page-head" class:big>
	<div class="bar" class:with-back={back !== undefined}>
		{#if back}<IconButton
				icon="back"
				label={backLabel ?? t('common.action.back')}
				href={back}
				tooltip={false}
				onclick={onback}
			/>{/if}
		{#if !big}<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<h1 class="title" {lang} tabindex={focusable ? -1 : undefined}>{title}</h1>{:else}<span class="grow kicker">
				{kicker ?? ''}
			</span>{/if}
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</div>
	{#if big}
		{#snippet heading()}
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<h1 class="title big-title" {lang} tabindex={focusable ? -1 : undefined}>{title}</h1>
			{#if sub}<p class="sub">{sub}</p>{/if}
		{/snippet}
		{#if lead}
			<div class="who">
				{@render lead()}
				<div class="who-text">{@render heading()}</div>
			</div>
		{:else}
			{@render heading()}
		{/if}
	{/if}
</header>

<style>
	.page-head {
		margin-bottom: var(--space-2);
	}
	.bar {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		min-height: 3.5rem;
	}
	.with-back {
		margin-inline-start: calc(-1 * var(--space-3));
	}
	.title {
		flex: 1;
		min-width: 0;
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		line-height: var(--line-tight);
		overflow-wrap: anywhere;
	}
	.title:focus {
		outline: none;
	}
	.grow {
		flex: 1;
	}
	.kicker {
		min-width: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-1);
		margin-inline-end: calc(-1 * var(--space-2));
	}
	.big-title {
		font-size: var(--font-size-xl);
	}
	.who {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.who-text {
		flex: 1;
		min-width: 0;
	}
	.sub {
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
</style>
