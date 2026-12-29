<script lang="ts">
	import type { SenseGroup, SenseView } from '#lib/api/types.ts';
	import { tick } from 'svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { languageName } from '#lib/i18n/format.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import { licenseUrl } from '#lib/sources/licenses.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Tag } from '#lib/ui/index.ts';
	import { meaningLanguageOf, entrySenses as ownView, orderByDictionary } from '#lib/workspace/dictionaryPrefs.ts';
	import { entrySenses, markLabel, pageGroups, scopeLabelKey, senseGlossLanguage } from './entrySenses';
	import { glossVariety } from './glossVariety';
	import { measureNote, shownGloss } from './cedictGloss';
	import { dialectLabels } from './dialect';
	import { parseSenseRich, richGlossesFor } from './richGloss';
	import { tagTitle } from './richView';
	import RichGloss from './RichGloss.svelte';
	import RichInfo from './RichInfo.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	const session = useSession();
	let {
		senses,
		senseGroups = [],
		language = ''
	}: {
		senses: SenseView[];
		/** The same senses with their part of speech, tags and xrefs. */
		senseGroups?: SenseGroup[];
		/** The word's language: "No meaning in … yet" names the workspace's meaning language for it (#721). */
		language?: string;
	} = $props();

	let revealed = $state(false);
	let section = $state<HTMLElement | null>(null);

	// The button vanishes once pressed: keep keyboard focus in the section.
	async function reveal(): Promise<void> {
		revealed = true;
		await tick();
		section?.querySelector<HTMLElement>('h2')?.focus();
	}

	// Every sense of the full entry, in the order of the sense display rule (#345, docs/contracts/senses): the
	// vulgar and derogatory ones last in their dictionary and marked, slang in place and marked. Dictionaries the current workspace
	// hides collapse behind a button.
	// The person's names and order of the dictionaries (#397, per workspace): their names on the groups, their
	// dictionaries first, the rest after; without an order of their own, the dictionaries in the interface language
	// first. Each gloss carries its dictionary's meaning language as its `lang`.
	const prefs = $derived(session.dictionaries.prefs(session.workspaces.current));
	// A gloss's `lang`: the sense's own glossLanguage (the answer names it), else its dictionary's from the installed
	// list; none when neither knows.
	const glossLangOf = (sense: { dictionaryId: number; glossLanguage?: string }): string | undefined => {
		const language = senseGlossLanguage(sense, (id) => prefs.glossLanguages.get(id));
		return language === undefined ? undefined : glossLang(language);
	};
	const page = $derived(
		pageGroups(
			entrySenses({ senses: ownView(senses, prefs), senseGroups: ownView(senseGroups, prefs) }),
			hiddenDictionaries(session.workspaces.current),
			revealed
		)
	);
	const groups = $derived(orderByDictionary(page.groups, prefs.order));
	// A word whose senses carry no meaning (#710: a Russian word of the language-only ru-words, no meaning pack of the
	// interface language installed) says so, never an empty section; an entry without senses shows nothing, as before.
	const noMeaning = $derived(groups.length === 0 && page.hiddenCount === 0 && senseGroups.length > 0);
	// The workspace's meaning language for the word (its first dictionary of the word's language), else the interface's.
	const meaningLanguage = $derived(
		languageName(
			(language === '' ? null : meaningLanguageOf(session.dictionaries.list, prefs, language)) ??
				getLanguage().split('-')[0] ??
				'en'
		)
	);

	interface AttributionPart {
		text: string;
		href: string | null;
	}

	// Attributions commonly carry a URL in parentheses; make it a link
	// while keeping the surrounding credit text intact.
	function attributionParts(text: string): AttributionPart[] {
		return text
			.split(/(https?:\/\/[^\s)]+)/)
			.filter((part) => part !== '')
			.map((part) => (/^https?:\/\//.test(part) ? { text: part, href: part } : { text: part, href: null }));
	}
</script>

{#if groups.length > 0}
	<section class="senses" bind:this={section} aria-label={t('entry.senses.title')}>
		{#each groups as group (group.dictionaryId)}
			{@const scopeKey = scopeLabelKey(group.units[0]?.of.scope)}
			<article class="dictionary" aria-labelledby={`meanings-${group.dictionaryId}`}>
				<SectionHeading
					id={`meanings-${group.dictionaryId}`}
					focusable
					text={t('entry.page.meaningsFrom', { dictionary: group.dictionaryName })}
				/>
				{#if scopeKey}<p class="scope"><Tag>{t(scopeKey)}</Tag></p>{/if}
				<ol class="glosses">
					{#each group.units as unit, u (u)}
						{@const rich = richGlossesFor(unit.of, unit.glosses)}
						{@const extra = parseSenseRich(unit.of.rich)}
						<!-- A meaning of a dialect (#1041, JMdict's "dial:ksb"): a label such as "Kansai dialect". -->
						{@const dialects = dialectLabels(unit.of.tags)}
						{#each unit.glosses as gloss, index (index)}
							{@const tree = rich[index]}
							<!-- A sense of Brazil (#745): its leading note's Brazil is a label in the interface language. -->
							{@const variety = tree ? null : glossVariety(gloss)}
							<li lang={glossLangOf(unit.of)}>
								{#if unit.mark}<span class="mark">
										<Tag>{markLabel(unit.mark)}</Tag>
									</span>{/if}{#if unit.of.corrected && unit.firstOfSense && index === 0}<span
										class="mark"
									>
										<Tag>
											{t(
												unit.of.corrected === 'group'
													? 'entry.corrections.correctedGroup'
													: 'entry.corrections.server'
											)}
										</Tag>
									</span>{/if}{#each dialects as dialect (dialect)}<span
										class="mark"
										lang={getLanguage()}
									>
										<Tag>{dialect}</Tag>
									</span>{/each}{#if variety?.brazil}<span class="mark" lang={getLanguage()}>
										<Tag>{t('entry.word.variety.brazil')}</Tag>
									</span>{/if}{#if unit.of.pos.length > 0}<span
										class="pos"
										title={tagTitle(unit.of.pos, extra.tagNotes)}
									>
										{unit.of.pos.join(', ')}
									</span>{/if}{#if tree}<span class="rich">
										<RichGloss nodes={tree} dictionaryId={group.dictionaryId} />
									</span>{:else}{@const measures = measureNote(gloss)}{#if measures}<span
											class="measures"
											lang={getLanguage()}
										>
											{t('practice.measureWords.title')}:
											<span lang={studyLang('zh')}>{measures.join(' · ')}</span>
										</span>{:else}{shownGloss(variety?.text ?? gloss)}{/if}{/if}
								{#if index === 0 && unit.firstOfSense}<RichInfo
										info={extra.info}
										lang={session.workspaces.current?.language}
									/>{/if}
							</li>
						{/each}
					{/each}
				</ol>
				{#if group.license || group.attribution}
					<p class="source">
						{#if group.license}
							{@const href = licenseUrl(group.license)}
							<span class="license">
								{#if href}<a {href} target="_blank" rel="noopener noreferrer">
										{group.license}
									</a>{:else}{group.license}{/if}
							</span>
						{/if}
						{#if group.license && group.attribution}<span class="separator">·</span>{/if}
						{#each attributionParts(group.attribution) as part, index (index)}
							{#if part.href}
								<a href={part.href} target="_blank" rel="noreferrer">{part.text}</a>
							{:else}
								{part.text}
							{/if}
						{/each}
					</p>
				{/if}
			</article>
		{/each}
		{#if page.allHidden}
			<p class="hidden-note">{t('entry.senses.hiddenShown')}</p>
		{:else if page.hiddenCount > 0}
			<button type="button" class="reveal" onclick={reveal}>
				{t('entry.senses.showHidden', { count: page.hiddenCount })}
			</button>
		{/if}
	</section>
{:else if noMeaning}
	<section class="senses" aria-label={t('entry.senses.title')}>
		<p class="hidden-note">{t('entry.senses.noMeaning', { language: meaningLanguage })}</p>
	</section>
{/if}

<style>
	/* The heading keeps its 1rem step to the scope tag or the list (SectionHeading); the tag keeps 1rem to the list. */
	.scope {
		margin: 0 0 var(--space-4);
	}
	.senses {
		display: grid;
		gap: var(--space-4);
	}

	.measures {
		color: var(--readable-muted);
	}
	.glosses {
		margin: 0;
		padding-inline-start: 1.4em;
		display: grid;
		gap: var(--space-1);
	}

	.mark {
		margin-inline-end: var(--space-2);
	}

	.pos {
		margin-inline-end: var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.rich {
		overflow-wrap: anywhere;
	}

	.source {
		margin: var(--space-2) 0 0;
		font-size: 0.75rem;
		color: var(--readable-muted);
	}

	.separator {
		margin: 0 0.25rem;
	}

	.hidden-note {
		margin: 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.reveal {
		min-height: 44px;
		margin-top: 0.5rem;
		padding: 0;
		border: none;
		background: none;
		color: var(--reading-accent);
		font: inherit;
		font-size: 0.85rem;
		text-decoration: underline;
		cursor: pointer;
	}

	.source a {
		color: inherit;
	}
</style>
