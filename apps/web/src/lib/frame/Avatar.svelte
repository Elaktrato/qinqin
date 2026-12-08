<script lang="ts">
	// A person's face with their profile picture (#189): loads the picture file
	// through the session's avatar cache and hands it to the library face
	// (lib/ui/Face), which shows the letter until it is there, or for good when
	// it fails to load or to show. Without a session or a picture: the letter.
	//
	// API: <Avatar name size? src? alt? tint? />  (src: the picture's API path)
	import { avatarObjectUrl } from '#lib/api/avatar.ts';
	import { existingApp } from '#lib/context/context.ts';
	import Face from '#lib/ui/Face.svelte';
	import { AVATAR_PX, avatarSrc, type AvatarSize } from './avatarImage';

	let {
		name,
		size = 'm',
		src = null,
		alt = '',
		tint
	}: { name: string; size?: AvatarSize; src?: string | null; alt?: string; tint?: number } = $props();

	const session = existingApp()?.session ?? null;

	const file = $derived(
		src ? avatarSrc(src, AVATAR_PX[size], typeof window === 'undefined' ? 1 : window.devicePixelRatio) : null
	);

	let shown = $state<string | null>(null);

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

<Face {name} {size} {alt} {tint} picture={shown} />
