<script lang="ts">
	// The course stream (v0.11.0 design §7, Course board): the roadmap's path as a stream — a wide band in the soft
	// accent with a dotted accent line along it — from above the first step through each step and on past the last.
	// It does not move. Decorative: the steps themselves carry the names.
	//
	// API: <CourseStream points width height />
	//   points         the middle of each step, top to bottom, in the stream's units
	//   width, height  the stream's box (it is drawn at that size; the caller places it behind the steps)
	import { streamPath, type Point } from './water';

	let { points, width, height }: { points: readonly Point[]; width: number; height: number } = $props();

	const d = $derived(streamPath(points));
</script>

<svg class="course-stream" {width} {height} viewBox="0 0 {width} {height}" aria-hidden="true" focusable="false">
	{#if d}
		<path class="band" {d} stroke-width="26" stroke-linecap="round" />
		<path class="dots" {d} stroke-width="2" stroke-linecap="round" stroke-dasharray="2 14" />
	{/if}
</svg>

<style>
	.course-stream {
		display: block;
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
