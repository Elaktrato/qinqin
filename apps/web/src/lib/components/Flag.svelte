<script lang="ts">
	import { flagFor, languageLabel } from '#lib/languages/index.ts';

	// Hand-drawn, deliberately simple flags: emoji flags do not render on
	// Windows, and third-party flag art would raise licensing questions.
	// The flag is labelled with the language name, never the country.
	// `decorative` hides the flag from assistive tech when the language
	// name is already printed next to it.
	let { code, size = 16, decorative = false }: { code: string; size?: number; decorative?: boolean } = $props();

	const kind = $derived(flagFor(code));
	const label = $derived(languageLabel(code));

	/** star returns a five-pointed star polygon centred at (cx, cy). */
	function star(cx: number, cy: number, r: number, rotation = 0): string {
		const points: string[] = [];
		for (let i = 0; i < 10; i++) {
			const radius = i % 2 === 0 ? r : r * 0.382;
			const angle = ((rotation - 90 + i * 36) * Math.PI) / 180;
			points.push(`${(cx + radius * Math.cos(angle)).toFixed(2)},${(cy + radius * Math.sin(angle)).toFixed(2)}`);
		}
		return points.join(' ');
	}

	const bigStar = star(5, 5, 3);

	/** sunStar returns the Malaysian flag's fourteen-pointed star centred at (cx, cy). */
	function sunStar(cx: number, cy: number, r: number): string {
		const points: string[] = [];
		for (let i = 0; i < 28; i++) {
			const radius = i % 2 === 0 ? r : r * 0.5;
			const angle = ((-90 + i * (360 / 28)) * Math.PI) / 180;
			points.push(`${(cx + radius * Math.cos(angle)).toFixed(2)},${(cy + radius * Math.sin(angle)).toFixed(2)}`);
		}
		return points.join(' ');
	}
	// Malaysia (#210): fourteen red and white stripes, a blue canton over the top eight with a yellow crescent and star.
	const stripe = 20 / 14;
	const malayStar = sunStar(10.6, (stripe * 8) / 2, 2.6);
	const smallStars = [star(10, 2, 1, 23), star(12, 4, 1, 46), star(12, 7, 1, 70), star(10, 9, 1, 21)];
</script>

<svg
	class="flag"
	data-flag={kind}
	role={decorative ? undefined : 'img'}
	aria-label={decorative ? undefined : label}
	aria-hidden={decorative ? 'true' : undefined}
	viewBox="0 0 30 20"
	width={Math.round(size * 1.5)}
	height={size}
>
	{#if !decorative}
		<title>{label}</title>
	{/if}
	{#if kind === 'cn'}
		<rect width="30" height="20" fill="#de2910" />
		<polygon points={bigStar} fill="#ffde00" />
		{#each smallStars as points, i (i)}
			<polygon {points} fill="#ffde00" />
		{/each}
	{:else if kind === 'jp'}
		<rect width="30" height="20" fill="#ffffff" />
		<circle cx="15" cy="10" r="6" fill="#bc002d" />
		<!-- The white field's edge: a full pixel at any size, firm enough that on a light panel the flag is not a lone
		     red dot (at 16 px a 0.2 hairline vanished). -->
		<rect
			x="0.5"
			y="0.5"
			width="29"
			height="19"
			fill="none"
			stroke="#000"
			stroke-opacity="0.35"
			stroke-width="1"
			vector-effect="non-scaling-stroke"
		/>
	{:else if kind === 'es'}
		<rect width="30" height="20" fill="#aa151b" />
		<rect y="5" width="30" height="10" fill="#f1bf00" />
	{:else if kind === 'de'}
		<rect width="30" height="20" fill="#000000" />
		<rect y="6.67" width="30" height="6.67" fill="#dd0000" />
		<rect y="13.33" width="30" height="6.67" fill="#ffce00" />
	{:else if kind === 'pt'}
		<!-- Portugal (#735): green at the hoist (2/5), red beyond, the armillary sphere and the shield on the line between,
		     simplified to a yellow ring and a white shield with a red border that still read at 16 px. -->
		<rect width="30" height="20" fill="#da291c" />
		<rect width="12" height="20" fill="#046a38" />
		<circle cx="12" cy="10" r="4.6" fill="none" stroke="#ffe900" stroke-width="1.5" />
		<path d="M10 7.6H14V10.6A2 2 0 0 1 10 10.6Z" fill="#ffffff" stroke="#da291c" stroke-width="0.9" />
	{:else if kind === 'lt'}
		<!-- Lithuania (#206): yellow, green and red bands of equal height. -->
		<rect width="30" height="6.67" fill="#fdb913" />
		<rect y="6.67" width="30" height="6.67" fill="#006a44" />
		<rect y="13.33" width="30" height="6.67" fill="#c1272d" />
	{:else if kind === 'it'}
		<!-- Italy: green, white and red bands of equal width, and a thin outline so the white band shows on white. -->
		<rect width="10" height="20" fill="#009246" />
		<rect x="10" width="10" height="20" fill="#ffffff" />
		<rect x="20" width="10" height="20" fill="#ce2b37" />
		<rect
			x="0.5"
			y="0.5"
			width="29"
			height="19"
			fill="none"
			stroke="#000"
			stroke-opacity="0.35"
			stroke-width="1"
			vector-effect="non-scaling-stroke"
		/>
	{:else if kind === 'fr'}
		<!-- France: blue, white and red bands of equal width, and a thin outline so the white band shows on white. -->
		<rect width="10" height="20" fill="#000091" />
		<rect x="10" width="10" height="20" fill="#ffffff" />
		<rect x="20" width="10" height="20" fill="#e1000f" />
		<rect
			x="0.5"
			y="0.5"
			width="29"
			height="19"
			fill="none"
			stroke="#000"
			stroke-opacity="0.35"
			stroke-width="1"
			vector-effect="non-scaling-stroke"
		/>
	{:else if kind === 'kr'}
		<!-- South Korea (#209): the white field, the red and blue taegeuk on the diagonal and the four black trigrams
		     (geon ☰ top left, gon ☷ bottom right, gam ☵ top right, ri ☲ bottom left), drawn in the flag's own
		     72 × 48 units; the white strokes break the bars. -->
		<rect width="30" height="20" fill="#ffffff" />
		<g transform="translate(15 10) scale({30 / 72})">
			<g transform="rotate(-56.31)">
				<path d="M-6-25H6M-6-22H6M-6-19H6M-6 19H6M-6 22H6M-6 25H6" stroke="#000000" stroke-width="2" />
				<path d="M0 17V27" stroke="#ffffff" stroke-width="1.2" />
				<circle r="12" fill="#cd2e3a" />
				<path d="M0-12A6 6 0 0 0 0 0A6 6 0 0 1 0 12A12 12 0 0 1 0-12Z" fill="#0047a0" />
			</g>
			<g transform="rotate(-123.69)">
				<path d="M-6-25H6M-6-22H6M-6-19H6M-6 19H6M-6 22H6M-6 25H6" stroke="#000000" stroke-width="2" />
				<path d="M0-23.5V-20.5M0 17V20.5M0 23.5V26.5" stroke="#ffffff" stroke-width="1.2" />
			</g>
		</g>
		<rect
			x="0.5"
			y="0.5"
			width="29"
			height="19"
			fill="none"
			stroke="#000"
			stroke-opacity="0.35"
			stroke-width="1"
			vector-effect="non-scaling-stroke"
		/>
	{:else if kind === 'my'}
		<rect width="30" height="20" fill="#ffffff" />
		{#each [0, 2, 4, 6, 8, 10, 12] as i (i)}
			<rect y={i * stripe} width="30" height={stripe} fill="#cc0001" />
		{/each}
		<rect width="15" height={stripe * 8} fill="#010066" />
		<circle cx="5.6" cy={(stripe * 8) / 2} r="3.9" fill="#ffcc00" />
		<circle cx="6.6" cy={(stripe * 8) / 2} r="3.3" fill="#010066" />
		<polygon points={malayStar} fill="#ffcc00" />
	{:else if kind === 'en'}
		<!-- A letter badge like Russian's, drawn as strokes (no font needed): the letters EN in an outline. -->
		<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
			<rect x="0.75" y="0.75" width="28.5" height="18.5" rx="3" stroke-width="1.4" />
			<path d="M13 4H8V16H13M8 10H12M17 16V4L22 16V4" stroke-width="1.8" />
		</g>
	{:else if kind === 'ya'}
		<!-- A letter badge, drawn as strokes (no font needed): the letter Я in an outline, in the text colour. -->
		<g fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
			<rect x="0.75" y="0.75" width="28.5" height="18.5" rx="3" stroke-width="1.4" />
			<path d="M18.6 4V16M18.6 4H14.6A3.2 3.2 0 0 0 14.6 10.4H18.6M15.6 10.4L12 16" stroke-width="1.8" />
		</g>
	{:else}
		<g fill="none" stroke="currentColor" stroke-width="1.4">
			<circle cx="15" cy="10" r="8.3" />
			<ellipse cx="15" cy="10" rx="3.6" ry="8.3" />
			<path d="M6.7 10h16.6" />
		</g>
	{/if}
</svg>

<style>
	.flag {
		display: inline-block;
		flex: none;
		vertical-align: middle;
		border-radius: 2px;
	}
</style>
