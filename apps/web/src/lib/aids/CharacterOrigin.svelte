<script lang="ts">
	// A character's origin (#230): how its shape came about, from the installed origins pack (Wiktionary's
	// "Glyph origin" sections, contract 74): its kind, its parts with their roles (linked to their own entries
	// when `links`), the explanation, and the Wiktionary page it comes from with the CC BY-SA credit. It draws
	// nothing when there is no origin, no pack, no session, or the request fails (offline included).
	import { getEntryOrigin } from '#lib/api/origins.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { mayHaveOrigin, originView, type OriginView } from '#lib/origins/answer.ts';
	import { licenseUrl } from '#lib/sources/licenses.ts';
	import Msg from '#lib/ui/Msg.svelte';

	let {
		entryId,
		written,
		language,
		heading = 2,
		links = true
	}: {
		entryId: number;
		/** The entry's headword. */
		written: string;
		language: string;
		/** Heading level of the title; null draws it as a label (inside a card). */
		heading?: 2 | 3 | null;
		/** Link the parts to their entries (off on a course card, which stays in its lesson). */
		links?: boolean;
	} = $props();

	const app = existingApp();
	const uid = $props.id();
	let view = $state<OriginView | null>(null);

	$effect(() => {
		const id = entryId;
		const entry = { written, language };
		const withLinks = links;
		view = null;
		if (!app?.auth.token || !mayHaveOrigin(entry.written)) return;
		let live = true;
		void getEntryOrigin(id).then(
			(origin) => {
				if (live && origin !== null) view = originView(origin, entry, { links: withLinks });
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const licenceHref = $derived(view ? licenseUrl(view.license) : null);
</script>

{#if view}
	<section class="origin" aria-labelledby="{uid}-t" data-testid="origin">
		{#if heading === null}<p id="{uid}-t" class="title">{t('entry.origin.title')}</p>
		{:else}<svelte:element this={`h${heading}`} id="{uid}-t" class="title">
				{t('entry.origin.title')}
			</svelte:element>{/if}
		<p class="kind">{t(view.kindKey)}</p>
		{#if view.shownFor}<p class="note">{t('entry.origin.shownFor', { char: view.shownFor })}</p>{/if}
		{#if view.components.length > 0}
			<ul class="parts" aria-label={t('entry.origin.parts')}>
				{#each view.components as part, i (i)}
					<li>
						{#if part.href}<a class="glyph" href={part.href} lang={studyLang(language)}>{part.char}</a>
						{:else}<span class="glyph" lang={studyLang(language)}>{part.char}</span>{/if}
						<small class="role">{t(part.roleKey)}</small>
						{#if part.gloss}<span class="gloss" lang={glossLang(undefined)}>{part.gloss}</span>{/if}
					</li>
				{/each}
			</ul>
		{/if}
		<p class="text" lang={glossLang(undefined)}>{view.text}</p>
		{#if view.otherLanguage}<p class="note">
				{t('entry.origin.otherLanguage', { language: languageLabel(view.otherLanguage) })}
			</p>{/if}
		<p class="credit">
			<Msg key="entry.origin.credit" args={{ license: view.license }}>
				{#snippet link(text: string)}<a href={view?.page} target="_blank" rel="noopener noreferrer">
						{text}
					</a>{/snippet}
				{#snippet licence(text: string)}{#if licenceHref}<a
							href={licenceHref}
							target="_blank"
							rel="noopener noreferrer"
						>
							{text}
						</a>{:else}{text}{/if}{/snippet}
			</Msg>
		</p>
	</section>
{/if}

<style>
	.origin {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}

	.origin p {
		margin: 0;
	}

	.title {
		margin: 0;
		font-size: var(--font-size-label);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}

	.kind {
		font-weight: var(--weight-medium);
	}

	.parts {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
	}

	.parts li {
		display: flex;
		align-items: baseline;
		gap: var(--space-1);
		min-width: 0;
	}

	.glyph {
		font-size: 1.5rem;
		line-height: 1.1;
		color: var(--text);
	}

	a.glyph {
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.role {
		color: var(--readable-muted);
	}

	.gloss {
		font-size: var(--font-size-label);
		overflow-wrap: anywhere;
	}

	.text {
		overflow-wrap: anywhere;
	}

	.note,
	.credit {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.credit a {
		color: inherit;
	}
</style>
