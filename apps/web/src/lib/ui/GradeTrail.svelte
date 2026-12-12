<script lang="ts">
	// A card's last reviews as a trail of grade dots (v0.11.0 design §5, §9; CardDetail board): one 18px dot per
	// review, oldest first, in its grade's colour (--grade-again … --grade-easy). Never colour alone: each dot is a
	// list item named by its review ("Review 3: Good", given by the caller), shows that name on hover, and Again is a
	// ring rather than a filled dot, so a lapse stands out in any theme.
	//
	// API: <GradeTrail label reviews />
	//   label    the list's accessible name ("Last 12 reviews, oldest first")
	//   reviews  { grade: 1 | 2 | 3 | 4, name: string }[] — 1 Again, 2 Hard, 3 Good, 4 Easy
	let { label, reviews }: { label: string; reviews: readonly { grade: 1 | 2 | 3 | 4; name: string }[] } = $props();

	const GRADES = ['again', 'hard', 'good', 'easy'] as const;
</script>

<ul class="grade-trail" aria-label={label}>
	{#each reviews as review, i (i)}
		<li class="dot {GRADES[review.grade - 1]}" title={review.name}>
			<span class="visually-hidden">{review.name}</span>
		</li>
	{/each}
</ul>

<style>
	.grade-trail {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		list-style: none;
		margin: 0;
		padding: var(--space-2) 0 0;
	}
	.dot {
		width: 18px;
		height: 18px;
		box-sizing: border-box;
		border-radius: 50%;
	}
	.again {
		background: radial-gradient(circle closest-side, transparent 52%, var(--grade-again) 54%);
	}
	.hard {
		background: var(--grade-hard);
	}
	.good {
		background: var(--grade-good);
	}
	.easy {
		background: var(--grade-easy);
	}
	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	@media (forced-colors: active) {
		.hard,
		.good,
		.easy {
			background: CanvasText;
		}
		.again {
			forced-color-adjust: none;
			background: radial-gradient(circle closest-side, transparent 52%, CanvasText 54%);
		}
	}
</style>
