<script lang="ts">
	// The end of a session (v0.11.0 SessionDone board; #359): the done check (#357, still when the person's water
	// movement is off), "Done for now", how many cards in how many minutes and the streak, the XP line, HOW IT WENT
	// (the grade split of the session's log), today's goal when one is set, GAVE YOU TROUBLE (the cards graded Again or
	// Hard, each to its entry), what comes next with the new leeches, then the one primary (back where the session
	// was started) and the quiet follow-ups: ten more cards, practise the hard ones, change the last grade. The
	// numbers come from the session page (doneSummary.ts); this file only draws them.
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import Button from '#lib/ui/Button.svelte';
	import DoneCheck from '#lib/ui/DoneCheck.svelte';
	import GradeSplit from '#lib/ui/GradeSplit.svelte';
	import ProgressLine from '#lib/ui/ProgressLine.svelte';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import type { GradeCounts, TroubleRow } from '../session/doneSummary';

	let {
		line,
		xpLine,
		split,
		goal = null,
		trouble,
		next,
		leeches = 0,
		leechHref,
		notes,
		still = false,
		homeLabel,
		homeHref,
		onhome,
		onmore,
		onhard,
		onback
	}: {
		/** "20 cards in 14 minutes · day 24 of your streak". */
		line: string;
		/** "+86 XP · level 10, 62 % to 11 · daily bonus +20". */
		xpLine: string;
		/** The grade split of the session's answers; null: nothing was graded (a grammar-only session). */
		split: GradeCounts | null;
		goal?: { text: string; fraction: number } | null;
		trouble: TroubleRow[];
		/** "12 cards in 3 hours · 46 tomorrow" (without the leeches); empty: nothing to say. */
		next: string;
		leeches?: number;
		leechHref: string;
		/** Lines about the session's kind (practice only, grammar points, re-shows). */
		notes?: Snippet;
		still?: boolean;
		homeLabel: string;
		homeHref: string;
		onhome: (e: MouseEvent) => void;
		onmore: () => void;
		/** Practise the hard ones; absent without trouble. */
		onhard?: () => void;
		/** Change the last grade (Back); absent without a graded card. */
		onback?: () => void;
	} = $props();

	const splitItems = $derived(
		split === null
			? []
			: [
					{ tone: 'again' as const, label: t('study.grade.again'), count: split[1] },
					{ tone: 'hard' as const, label: t('study.grade.hard'), count: split[2] },
					{ tone: 'good' as const, label: t('study.grade.good'), count: split[3] },
					{ tone: 'easy' as const, label: t('study.grade.easy'), count: split[4] }
				]
	);
</script>

<div class="session-done">
	<div class="top">
		<DoneCheck {still} />
		<h1 class="title">{t('study.done.title')}</h1>
		<p class="line">{line}</p>
		<p class="xp">{xpLine}</p>
	</div>

	{#if split !== null}
		<section aria-labelledby="done-how">
			<SectionHeading id="done-how" text={t('study.done.how')} />
			<div class="split"><GradeSplit items={splitItems} /></div>
			{#if goal !== null}
				<div class="goal">
					<p class="goal-line">
						<span class="goal-name">{t('study.done.goal')}</span><span class="goal-text">{goal.text}</span>
					</p>
					<ProgressLine
						label={t('study.done.goal')}
						value={Math.round(goal.fraction * 100)}
						max={100}
						text={goal.text}
					/>
				</div>
			{/if}
		</section>
	{/if}

	{#if trouble.length > 0}
		<section aria-labelledby="done-trouble">
			<SectionHeading id="done-trouble" text={t('study.done.trouble')} />
			<ul class="trouble">
				{#each trouble as row (row.cardId)}
					<li>
						<Row
							label={row.word}
							lang={row.lang}
							sub={row.gloss}
							value={row.grade}
							tone="bad"
							href={row.href}
							chevron={false}
						/>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if next || leeches > 0}
		<p class="next" data-new-leeches={leeches > 0 ? '' : undefined}>
			{#if next}{t('study.done.next', { what: next })}{/if}{#if leeches > 0}{next ? ' · ' : ''}{t(
					'study.done.leeches',
					{
						count: leeches
					}
				)}, <a href={leechHref}>{t('study.done.leechesSee', { count: leeches })}</a>{/if}
		</p>
	{/if}
	{#if notes}<div class="notes">{@render notes()}</div>{/if}

	<div class="actions">
		<Button variant="primary" wide href={homeHref} onclick={onhome}>{homeLabel}</Button>
		<div class="links">
			<Button variant="plain" onclick={onmore}>{t('study.done.more', { count: formatNumber(10) })}</Button>
			{#if onhard}<Button variant="plain" onclick={onhard}>{t('study.done.hardOnes')}</Button>{/if}
			{#if onback}<Button variant="plain" onclick={onback}>{t('study.session.regrade.summaryBack')}</Button>{/if}
		</div>
	</div>
</div>

<style>
	.session-done {
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
		width: 100%;
		max-width: 34rem;
		min-height: calc(100dvh - var(--top-bar-space));
		margin: 0 auto;
		/* The actions end the page: clear of the phone's navigation bar (#483). */
		padding: var(--space-4) var(--space-5) calc(var(--space-5) + var(--bottom-safe-pad));
	}
	.top {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		text-align: center;
	}
	.title {
		margin: var(--space-2) 0 0;
		font-size: calc(var(--font-size-xl) * 1.0833);
		font-weight: var(--weight-heavy);
	}
	.line {
		margin: 0;
		color: var(--readable-muted);
		font-size: calc(var(--font-size-m) * 0.9375);
	}
	.xp {
		margin: var(--space-1) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.goal {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	.goal-line {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		font-size: var(--font-size-s);
	}
	.goal-name {
		font-weight: var(--weight-bold);
	}
	.goal-text {
		color: var(--readable-muted);
	}
	.trouble {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.trouble :global([lang]) {
		font-family: var(--font-hanzi);
	}
	.next {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.next a {
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		text-decoration: none;
	}
	.next a:hover {
		text-decoration: underline;
	}
	.notes {
		display: grid;
		gap: var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.notes :global(p) {
		margin: 0;
	}
	.actions {
		display: grid;
		gap: var(--space-1);
		margin-top: auto;
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 0 var(--space-5);
	}
</style>
