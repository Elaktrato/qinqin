<script lang="ts">
	// The pitch lines of stage 1 (#213): the model's line and the learner's, on the model's time line, in semitones
	// around each speaker's own median. Static (nothing moves, so reduced motion needs nothing); the caller names it
	// for screen readers (`label`), since what to say depends on the screen (#359).
	import type { LinePoint } from './compare';

	let {
		learner,
		model = null,
		label,
		marks = []
	}: {
		learner: readonly LinePoint[];
		model?: readonly LinePoint[] | null;
		/** The accessible name: what is shown and how it compares, in words. */
		label: string;
		/** Syllable or mora boundaries, in seconds on the same time line. */
		marks?: readonly number[];
	} = $props();

	const WIDTH = 300;
	const HEIGHT = 120;
	const PAD = 8;

	const all = $derived([...(model ?? []), ...learner]);
	const span = $derived(Math.max(1e-3, ...all.map((p) => p.time)));
	const values = $derived(all.flatMap((p) => (p.st === null ? [] : [p.st])));
	// At least ±6 semitones, so a nearly flat line looks flat rather than magnified.
	const top = $derived(Math.max(6, ...values.map((v) => Math.abs(v))));

	const x = (t: number) => PAD + (t / span) * (WIDTH - 2 * PAD);
	const y = (st: number) => HEIGHT / 2 - (st / top) * (HEIGHT / 2 - PAD);

	/** An SVG path with a break wherever the line is unvoiced. */
	function path(points: readonly LinePoint[]): string {
		let d = '';
		let open = false;
		for (const p of points) {
			if (p.st === null) {
				open = false;
				continue;
			}
			d += `${open ? 'L' : 'M'}${x(p.time).toFixed(1)} ${y(p.st).toFixed(1)}`;
			open = true;
		}
		return d;
	}
</script>

<svg class="pitch-lines" viewBox="0 0 {WIDTH} {HEIGHT}" role="img" aria-label={label} preserveAspectRatio="none">
	<line class="mid" x1={PAD} x2={WIDTH - PAD} y1={HEIGHT / 2} y2={HEIGHT / 2} />
	{#each marks as m (m)}<line class="mark" x1={x(m)} x2={x(m)} y1={PAD} y2={HEIGHT - PAD} />{/each}
	{#if model}<path class="model" data-line="model" d={path(model)} />{/if}
	<path class="learner" data-line="learner" d={path(learner)} />
</svg>

<style>
	.pitch-lines {
		display: block;
		width: 100%;
		height: 7.5rem;
		overflow: visible;
	}
	path,
	line {
		fill: none;
		vector-effect: non-scaling-stroke;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.mid {
		stroke: var(--hair);
		stroke-width: 1;
	}
	.mark {
		stroke: var(--hair);
		stroke-width: 1;
		stroke-dasharray: 2 3;
	}
	.model {
		stroke: var(--readable-muted);
		stroke-width: 2;
		stroke-dasharray: 5 4;
	}
	.learner {
		stroke: var(--accent);
		stroke-width: 3;
	}
</style>
