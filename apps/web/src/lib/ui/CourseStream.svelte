<script lang="ts">
	// The course stream (v0.11.0 design §7, Course board): the roadmap's path as a stream — a wide band in the soft
	// accent with a dotted accent line along it — from above the first step through each step and on past the last.
	// It does not move. Decorative: the steps themselves carry the names.
	//
	// API: <CourseStream points width height />
	//   points         the middle of each step, top to bottom, in the stream's units
	//   width, height  the stream's box (drawn at that size; the caller places it behind the steps). In a narrower
	//                  container (a 320px window, WCAG 1.4.10 Reflow) it squeezes sideways, the strokes keep their width
	import { streamPath, type Point } from './water';

	let { points, width, height }: { points: readonly Point[]; width: number; height: number } = $props();

	const d = $derived(streamPath(points));
</script>

<svg
	class="course-stream"
	{width}
	{height}
	viewBox="0 0 {width} {height}"
	preserveAspectRatio="none"
	aria-hidden="true"
	focusable="false"
>
	{#if d}
		<path class="band" {d} stroke-width="26" stroke-linecap="round" vector-effect="non-scaling-stroke" />
		<path
			class="dots"
			{d}
			stroke-width="2"
			stroke-linecap="round"
			stroke-dasharray="2 14"
			vector-effect="non-scaling-stroke"
		/>
	{/if}
</svg>

<style>
	.course-stream {
		display: block;
		max-width: 100%;
		overflow: visible;
	}
	path {
		fill: none;
	}
	.band {
		stroke: var(--accent-14);
	}
	.dots {
		stroke: var(--accent);
		opacity: 0.5;
	}
</style>
