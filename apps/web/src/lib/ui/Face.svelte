<script lang="ts">
	// A face (v0.11.0 design §5, §9; was frame/Avatar): a person's profile
	// picture (#189) when there is one and it has loaded, else the name's first
	// letter (800) in a circle on a soft tint — one of four tint pairs per theme,
	// chosen from the name so a person keeps theirs — also when the picture fails
	// to load or to show. Decorative by default: the control around it carries
	// the name; `alt` names it where it stands alone.
	//
	// API: <Face name size? src? alt? tint? />
	//   size  'xs' 26 | 's' 28 | 'm' 32 (default) | 'l' 36 | 'xl' 52 | 'xxl' 96 px
	//   tint  0–3, else from the name (faceTint)
	import { avatarObjectUrl } from '$lib/api/avatar';
	import { existingApp } from '$lib/context/context';
	import { AVATAR_PX, avatarSrc, type AvatarSize } from '$lib/frame/avatarImage';
	import { faceTint } from './faceTint';

	let {
		name,
		size = 'm',
		src = null,
		alt = '',
		tint
	}: { name: string; size?: AvatarSize; src?: string | null; alt?: string; tint?: number } = $props();

	const tintIndex = $derived(((tint ?? faceTint(name)) % 4 + 4) % 4);

	const session = existingApp()?.session ?? null;

	// The first user-perceived character (a grapheme: a letter with its
	// combining marks, a flag, a ZWJ emoji), else the first code point where
	// Intl.Segmenter is missing. Upper-cased only when that keeps it one
	// character long (ß would become SS).
	function firstGrapheme(text: string): string | undefined {
		if (typeof Intl.Segmenter === 'function') {
			for (const { segment } of new Intl.Segmenter(undefined, { granularity: 'grapheme' }).segment(text)) return segment;
			return undefined;
		}
		return Array.from(text)[0];
	}

	function upper(char: string): string {
		const up = char.toLocaleUpperCase();
		return up.length === char.length ? up : char;
	}

	const initial = $derived(upper(firstGrapheme(name.trim()) ?? '?'));
	const file = $derived(
		src ? avatarSrc(src, AVATAR_PX[size], typeof window === 'undefined' ? 1 : window.devicePixelRatio) : null
	);

	let shown = $state<string | null>(null);
	let broken = $state<string | null>(null);

	$effect(() => {
		const want = file;
		shown = null;
		if (want === null || session === null) return;
		let live = true;
		avatarObjectUrl(session.caches.avatars, want).then(
			(url) => {
				if (live) shown = url;
			},
			() => undefined // the letter stays
		);
		return () => {
			live = false;
		};
	});
</script>

<span
	class="avatar face {size} tint-{tintIndex}"
	aria-hidden={alt ? undefined : 'true'}
	role={alt ? 'img' : undefined}
	aria-label={alt || undefined}
	>{#if shown && shown !== broken}<img src={shown} alt="" onerror={() => (broken = shown)} />{:else}{initial}{/if}</span
>

<style>
	.avatar {
		display: inline-grid;
		place-items: center;
		flex: none;
		width: 2rem;
		height: 2rem;
		overflow: hidden;
		border-radius: 50%;
		background: var(--face-tint);
		color: var(--face-ink);
		font-size: 0.8125rem;
		font-weight: var(--weight-heavy);
		line-height: 1;
	}
	/* Four tint pairs per theme from the chart series (tokens only): a soft wash of the series on the page, and the
	   series pulled toward the text colour for the letter (Face.contrast.test.ts measures 4.5:1). */
	.tint-0 {
		--face-tint: color-mix(in srgb, var(--chart-1) 16%, var(--panel));
		--face-ink: color-mix(in srgb, var(--chart-1) 20%, var(--text));
	}
	.tint-1 {
		--face-tint: color-mix(in srgb, var(--chart-2) 16%, var(--panel));
		--face-ink: color-mix(in srgb, var(--chart-2) 20%, var(--text));
	}
	.tint-2 {
		--face-tint: color-mix(in srgb, var(--chart-3) 16%, var(--panel));
		--face-ink: color-mix(in srgb, var(--chart-3) 20%, var(--text));
	}
	.tint-3 {
		--face-tint: color-mix(in srgb, var(--chart-4) 16%, var(--panel));
		--face-ink: color-mix(in srgb, var(--chart-4) 20%, var(--text));
	}
	.xs {
		width: 1.625rem;
		height: 1.625rem;
		font-size: 0.6875rem;
	}
	.s {
		width: 1.75rem;
		height: 1.75rem;
		font-size: var(--font-size-label);
	}
	.l {
		width: 2.25rem;
		height: 2.25rem;
		font-size: var(--font-size-s);
	}
	.xl {
		width: 3.25rem;
		height: 3.25rem;
		font-size: 1.3125rem;
	}
	.xxl {
		width: 6rem;
		height: 6rem;
		font-size: 2.5rem;
	}
	img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	@media (forced-colors: active) {
		.avatar {
			border: 1px solid CanvasText;
		}
	}
</style>
