<script lang="ts">
	// Test double for PlayButton: a plain button that shows what it was given (its accessible name, its clips and
	// its language), so a test can check which value a play button sits beside and which clips it plays.
	import type { AudioClip } from '#lib/api/audio.ts';

	let { clips, lang, label }: { clips: AudioClip[]; lang: string; label?: string } & Record<string, unknown> =
		$props();
</script>

<button
	type="button"
	class="play"
	aria-label={label}
	data-clips={clips.map((clip) => clip.url).join(' ')}
	data-lang={lang}
></button>
