<script lang="ts">
	// A word map (#276): the word in the middle and one branch per kind of related word — words that share a
	// character, the dictionaries' cross-references, opposites, look-alike characters — each branch named and drawn
	// with its own line pattern (solid, dashed, dotted, double), so the kind is never told by colour. The words are
	// links: a compound to its page, any other to the search. "Show as text" prints the map as lines. No motion.
	// Readings follow the romanisation settings. Opt out: Settings > Study > Visual aids.
	// Rules: lib/aids/wordMap.ts, docs/contracts/aids/word-map.json.
	import { getCompounds } from '#lib/api/compounds.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, readingLang, studyLang } from '#lib/i18n/lang.ts';
	import type { Confusion } from '#lib/features/practice/lookAlikes/confused.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { Button } from '#lib/ui/index.ts';
	import { useVisualAids } from './useAids';
	import {
		branchName,
		buildWordMap,
		wordMapText,
		type CompoundGroup,
		type MapBranch,
		type WordMapInput
	} from './wordMap';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';

	let {
		entryId,
		entry,
		confusions = [],
		hant = false,
		preview = null
	}: {
		/** The entry whose compounds are asked for (null: none, as in the preview). */
		entryId: number | null;
		entry: WordMapInput['entry'];
		confusions?: readonly Confusion[];
		hant?: boolean;
		/** A fixed map drawn whatever the switch says (the Settings preview). */
		preview?: MapBranch[] | null;
	} = $props();

	const app = existingApp();
	const view = useVisualAids();
	const roman = useRomanisation();
	let compounds = $state<CompoundGroup[]>([]);
	let asText = $state(false);
	const uid = $props.id();

	$effect(() => {
		const id = entryId;
		compounds = [];
		if (preview !== null || id === null || !view.aids.wordMaps || !app?.session) return;
		let live = true;
		getCompounds(id).then(
			(found) => {
				if (live) compounds = found;
			},
			() => {
				// No compounds: the map shows what the page already has.
			}
		);
		return () => {
			live = false;
		};
	});

	const branches = $derived(
		preview ?? (view.aids.wordMaps ? buildWordMap({ entry, compounds, confusions, hant }) : [])
	);
	const lang = $derived(studyLang(entry.language));
	const hrefOf = (word: { text: string; entryId?: number }) =>
		word.entryId !== undefined ? `/entry/${word.entryId}` : `/search?q=${encodeURIComponent(word.text)}`;
</script>

{#if branches.length > 0}
	<section class="section word-map" aria-labelledby="{uid}-t" data-testid="word-map">
		<SectionHeading id="{uid}-t" text={t('study.aids.wordMap.title')} />
		<div class="map">
			<p class="hub" {lang}>{entry.written}</p>
			<ul class="branches">
				{#each branches as branch (branch.kind)}
					<li class="branch" data-kind={branch.kind}>
						<span class="name"><span class="line" aria-hidden="true"></span>{branchName(branch.kind)}</span>
						{#each branch.groups as group, g (g)}
							<div class="group">
								{#if group.char !== null}<span class="char">
										{t('study.aids.wordMap.charGroup', { char: group.char })}
									</span>{/if}
								<ul class="words">
									{#each group.words as word (word.text)}
										<li>
											<a href={hrefOf(word)}>
												<span class="word" {lang}>
													{word.text}
												</span>{#if word.reading && roman.shows(word.reading.type)}<span
														class="reading"
														lang={readingLang(word.reading.type, entry.language)}
													>
														{word.reading.value}
													</span>{/if}{#if word.gloss}<span
														class="gloss"
														lang={glossLang(undefined)}
													>
														{word.gloss}
													</span>{/if}
											</a>
										</li>
									{/each}
								</ul>
							</div>
						{/each}
					</li>
				{/each}
			</ul>
		</div>
		<Button variant="plain" aria-expanded={asText} onclick={() => (asText = !asText)}>
			{asText ? t('study.aids.wordMap.hideText') : t('study.aids.wordMap.showText')}
		</Button>
		{#if asText}
			<ul class="text-alt">
				{#each wordMapText(branches, roman.shows) as line, i (i)}<li>{line}</li>{/each}
			</ul>
		{/if}
	</section>
{/if}

<style>
	.word-map {
		display: grid;
		justify-items: start;
		gap: var(--space-1);
		max-width: 100%;
	}
	/* The heading's rule spans the column, as every other section's does. */
	.word-map > :global(.section-heading) {
		justify-self: stretch;
	}
	.map {
		max-width: 100%;
	}
	.hub {
		display: inline-block;
		margin: 0;
		padding: var(--space-1) var(--space-3);
		border: 1px solid var(--accent);
		border-radius: var(--radius);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-xl);
	}
	.branches {
		display: grid;
		gap: var(--space-2);
		margin: 0 0 0 var(--space-4);
		padding: var(--space-2) 0 0;
		list-style: none;
		border-inline-start: 1px solid var(--hair);
	}
	.branch {
		display: grid;
		gap: var(--space-1);
		padding-inline-start: var(--space-1);
		min-width: 0;
	}
	.name {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin-inline-start: calc(-1 * var(--space-1));
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	/* The branch's edge from the word: its line pattern is the kind's cue that is not a colour. */
	.line {
		flex: none;
		width: var(--space-4);
		height: 0;
		border-top: 3px solid var(--readable-muted);
	}
	[data-kind='related'] .line {
		border-top-style: dashed;
	}
	[data-kind='opposites'] .line {
		border-top-style: dotted;
	}
	[data-kind='lookalikes'] .line {
		border-top-style: double;
	}
	.group {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-2);
		padding-inline-start: calc(var(--space-4) + var(--space-2));
		min-width: 0;
	}
	.char {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.words {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
		min-width: 0;
	}
	.words a {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 0 var(--space-1);
		min-height: var(--hit);
		max-width: 100%;
		padding: 0 var(--space-2);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		color: var(--text);
		text-decoration: none;
		overflow-wrap: anywhere;
	}
	.words a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.word {
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
	}
	.reading,
	.gloss {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.text-alt {
		margin: 0;
		padding-inline-start: var(--space-4);
		font-size: var(--font-size-s);
		overflow-wrap: anywhere;
	}
	@media (forced-colors: active) {
		.line {
			border-top-color: CanvasText;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.word-map * {
			transition: none;
			animation: none;
		}
	}
</style>
