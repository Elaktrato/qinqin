<script lang="ts">
	// One course on the courses overview (overview.ts): its picture — or, until it has one, its mark in large type on
	// a tinted band —, its title, its one line and where the learner is. The whole card is one link to the roadmap,
	// named by the title (a heading, so a screen reader can jump between courses) and described by the rest. Until the
	// learner's place is known (loading, or offline with nothing held) the card names no action.
	import { formatNumber } from '#lib/i18n/format.ts';
	import { t } from '#lib/i18n/index.ts';
	import type { CourseCardModel } from './overview';

	let { card }: { card: CourseCardModel } = $props();

	const uid = $props.id();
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

<a
	class="card"
	class:base={card.kind === 'base'}
	href={card.href}
	aria-labelledby="{uid}-title"
	aria-describedby="{uid}-more"
	data-testid="course-card"
>
	<span class="art" aria-hidden="true">
		{#if card.picture !== null}
			<img src={card.picture} alt="" loading="lazy" />
		{:else}
			<span class="mark" lang={card.markLang}>{card.mark}</span>
		{/if}
	</span>
	<div class="body">
		<h3 class="title" id="{uid}-title">{card.title}</h3>
		<span class="more" id="{uid}-more">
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
			{#if action}<span class="action">{action}</span>{/if}
		</span>
	</div>
</a>

<style>
	.card {
		display: flex;
		flex-direction: column;
		min-width: 0;
		border: 1px solid var(--hair);
		border-radius: var(--radius-large);
		background: var(--panel);
		color: var(--text);
		text-decoration: none;
		overflow: hidden;
	}
	.card:hover .title {
		color: var(--accent);
	}
	.card:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.base {
		border-color: var(--accent);
	}
	.art {
		display: grid;
		place-items: center;
		aspect-ratio: 16 / 9;
		background: color-mix(in srgb, var(--accent) 10%, var(--panel));
		overflow: hidden;
	}
	.art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.mark {
		padding: 0 var(--space-3);
		font-size: var(--font-size-xxl);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
		text-align: center;
		overflow-wrap: anywhere;
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-3);
	}
	.more {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.title {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-bold);
	}
	.about,
	.units {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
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
		margin-top: var(--space-2);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
	}
</style>
