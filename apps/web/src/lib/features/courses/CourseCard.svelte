<script lang="ts">
	// One course on the courses overview (overview.ts), a compact row (design review 2026-12-29): its picture — or,
	// until it has one, its mark on a tinted tile —, its title, its one line and where the learner is; the base course
	// is a boxed card with its action as a button, the others a list row with a chevron. The whole card is one link to the roadmap,
	// named by all the text it shows (the title first, a heading so a screen reader can jump between courses), so a
	// spoken command that names any of it finds the link (WCAG 2.5.3). Until the
	// learner's place is known (loading, or offline with nothing held) the card names no action.
	import { formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import type { CourseCardModel } from './overview';

	let { card }: { card: CourseCardModel } = $props();

	const action = $derived(
		card.status === 'continue'
			? t('courses.overview.continue')
			: card.status === 'done'
				? t('courses.overview.done')
				: card.status === 'start'
					? t('courses.overview.start')
					: ''
	);
</script>

<a class="card" class:base={card.kind === 'base'} href={card.href} data-testid="course-card">
	<span class="art" aria-hidden="true">
		{#if card.picture !== null}
			<img src={card.picture} alt="" loading="lazy" />
		{:else}
			<span class="mark" lang={card.markLang}>{card.mark}</span>
		{/if}
	</span>
	<div class="body">
		<h3 class="title">{card.title}</h3>
		<span class="more">
			{#if card.about}<span class="about">{card.about}</span>{/if}
			{#if card.units !== null && card.status === 'continue'}
				<span class="progress">
					<span class="units">
						{t('courses.overview.progress', {
							done: formatNumber(card.units.done),
							total: card.units.total
						})}
					</span>
					<span class="bar" aria-hidden="true">
						<span style:width="{card.units.total > 0 ? (card.units.done / card.units.total) * 100 : 0}%"
						></span>
					</span>
				</span>
			{/if}
			{#if action && card.kind === 'base'}<span class="action">{action}</span>{/if}
		</span>
	</div>
	{#if card.kind !== 'base'}
		<span class="chevron" aria-hidden="true"><Icon name="forward" size="s" /></span>
		{#if action}<span class="visually-hidden">{action}</span>{/if}
	{/if}
</a>

<style>
	.card {
		display: grid;
		grid-template-columns: 3.5rem minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--space-3);
		min-width: 0;
		padding: var(--space-3) 0;
		border-bottom: 1px solid var(--hair);
		color: var(--text);
		text-decoration: none;
	}
	.card:hover .title {
		color: var(--accent);
	}
	.card:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	/* The base course: one boxed card, a larger tile and its action as a button. */
	.base {
		grid-template-columns: 4.5rem minmax(0, 1fr);
		padding: var(--space-3);
		border: 1px solid var(--accent);
		border-radius: var(--radius-large);
		background: var(--panel);
	}
	.art {
		display: grid;
		place-items: center;
		aspect-ratio: 1;
		border-radius: var(--radius);
		background: color-mix(in srgb, var(--accent) 10%, var(--panel));
		overflow: hidden;
	}
	.art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.mark {
		padding: 0 var(--space-1);
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
		line-height: 1.15;
		color: var(--readable-muted);
		text-align: center;
		overflow-wrap: anywhere;
	}
	.base .mark {
		font-size: var(--font-size-m);
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: 0.125rem;
		min-width: 0;
	}
	.more {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-bold);
	}
	.about,
	.units {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	/* A row's line stays one line; the base card has room for its whole line. */
	.card:not(.base) .about {
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.progress {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin-top: var(--space-1);
	}
	.bar {
		height: 6px;
		/* a token larger than half the height: the line's ends stay round */
		border-radius: var(--radius);
		background: var(--hair);
		overflow: hidden;
	}
	.bar > span {
		display: block;
		height: 100%;
		background: var(--accent);
	}
	.action {
		justify-self: start;
		align-self: flex-start;
		margin-top: var(--space-2);
		padding: var(--space-2) var(--space-4);
		border-radius: 999px;
		background: var(--accent);
		color: var(--on-accent);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.chevron {
		display: inline-flex;
		color: var(--readable-muted);
	}
</style>
