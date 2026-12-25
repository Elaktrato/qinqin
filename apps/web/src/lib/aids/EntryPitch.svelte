<script lang="ts">
	import { primaryLanguage } from '#lib/languages/primary.ts';
	// The pitch-accent lines of an entry (#281): asked once per entry per session (lib/pitch/cache.ts) when the
	// Pitch-accent lines aid is on and the word is Japanese; nothing is drawn otherwise, for a reading no pitch pack
	// has, or on a failed request (offline included). The layout never waits for it. `reading` keeps one reading
	// (a card pinned to it, #346).
	import type { ReadingPitch } from '#lib/pitch/answer.ts';
	import { pitchFor } from '#lib/pitch/cache.ts';
	import { readingKey } from '#lib/pitch/pitch.ts';
	import PitchAccentLine from './PitchAccentLine.svelte';
	import { useVisualAids } from './useAids';

	let {
		entryId,
		language,
		reading = null
	}: { entryId: number; /** The entry's language tag. */ language: string; reading?: string | null } = $props();
	const view = useVisualAids();
	let pitch = $state<ReadingPitch[]>([]);

	const japanese = $derived(primaryLanguage(language) === 'ja');
	const shown = $derived(reading ? pitch.filter((r) => readingKey(r.reading) === readingKey(reading)) : pitch);

	$effect(() => {
		const id = entryId;
		const cache = view.pitch;
		if (!view.aids.pitchAccent || !japanese || cache === null) {
			pitch = [];
			return;
		}
		pitch = cache.peek(id) ?? [];
		let live = true;
		void pitchFor(cache, id).then((p) => {
			if (live) pitch = p;
		});
		return () => {
			live = false;
		};
	});
</script>

<PitchAccentLine readings={shown} />
