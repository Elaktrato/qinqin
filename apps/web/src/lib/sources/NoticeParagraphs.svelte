<script lang="ts">
	// The paragraphs of a pack's or a credit's notice, links kept (notice.ts), and the lines that point to an earlier
	// note holding the paragraphs this one shares (PackNotes).
	import Msg from '#lib/ui/Msg.svelte';
	import SourceText from '#lib/sources/SourceText.svelte';
	import type { NoticeParagraph } from '#lib/sources/notice.ts';

	let {
		list,
		lang,
		sharedWith = []
	}: { list: NoticeParagraph[]; lang: string; sharedWith?: { id: string; name: string }[] } = $props();
</script>

{#each list as paragraph, i (i)}
	<p>
		{#each paragraph.parts as part, j (j)}{#if part.type === 'link'}<a href={part.href} rel="noreferrer"
					><SourceText value={part.text} {lang} /></a
				>{:else}<SourceText value={part.text} {lang} />{/if}{/each}
	</p>
{/each}
{#each sharedWith as shared (shared.id)}
	<p class="shared">
		<Msg key="sources.shared" args={{ name: shared.name }}
			>{#snippet link(text: string)}<a href={`#${shared.id}`}>{text}</a>{/snippet}</Msg
		>
	</p>
{/each}

<style>
	p {
		margin: 0.4rem 0 0;
		overflow-wrap: anywhere;
	}

	p:first-child {
		margin-top: 0;
	}

	/* Text links stay recognisable without colour (#106): accent text and an
	   underline; forced colours keep the underline and the system link colour. */
	a {
		color: var(--reading-accent);
		text-decoration: underline;
		text-underline-offset: 0.15em;
	}

	@media (forced-colors: active) {
		a {
			color: LinkText;
		}
	}
</style>
