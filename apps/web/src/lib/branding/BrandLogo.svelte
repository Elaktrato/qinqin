<script lang="ts">
	// The server's logo (#339): fetched through the API client (the Android shell's pages come from the app, the
	// picture from the server) and shown from an object URL, revoked when it changes or the logo goes away.
	import { getLogo } from '#lib/api/branding.ts';

	let { path, size = 64, alt }: { path: string; size?: number; alt: string } = $props();

	let url = $state<string | null>(null);

	$effect(() => {
		const wanted = path;
		let made: string | null = null;
		let live = true;
		getLogo(wanted)
			.then((blob) => {
				if (!live) return;
				made = URL.createObjectURL(blob);
				url = made;
			})
			.catch(() => {
				if (live) url = null;
			});
		return () => {
			live = false;
			if (made !== null) URL.revokeObjectURL(made);
			url = null;
		};
	});
</script>

{#if url !== null}
	<img class="brand-logo" src={url} {alt} style:max-height="{size}px" style:max-width="{size * 4}px" />
{/if}

<style>
	.brand-logo {
		display: block;
		width: auto;
		height: auto;
		object-fit: contain;
	}
</style>
