<script lang="ts">
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import ToneText from '#lib/aids/ToneText.svelte';
	import { articlesOf, genderOf, nounArticles } from '#lib/aids/genders.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { languageName } from '#lib/i18n/format.ts';
	import { readingLang } from '#lib/i18n/lang.ts';
	import { tick } from 'svelte';
	import type { LookupResult } from '#lib/api/types.ts';
	import { partitionSenses } from '#lib/workspace/dictionaryVisibility.ts';
	import { dictionaryPrefs, lookupSenses } from '#lib/workspace/dictionaryPrefs.ts';
	import AddToStudyButtons from './AddToStudyButtons.svelte';
	import type { BookPlace } from './useLookup.svelte';
	import { MasteryRing, TagList } from '#lib/ui/index.ts';
	import { existingApp } from '#lib/context/context.ts';
	import { loadStudyHistory, onStudyChange } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { scheduleFor } from '#lib/studycore/scheduler.ts';
	import { stageLabel } from '#lib/stages/stages.ts';
	import { popupStudy, popupTags, reviewsOfCards, type PopupStudy } from './popupStudy';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import {
		dictionaryLabelShown,
		dictionaryNames,
		firstVisible,
		hasCjk,
		joinForms,
		moreLabel,
		otherForms,
		parseXref,
		popupIpa,
		popupStress,
		readingLine,
		rubyReading,
		senseChips,
		shownSenses,
		articleShown
	} from './entryDisplay';
	import { SENSES_VISIBLE, visibleCount } from './showMore';
	import { foldedMark, markLabel, senseGlossLanguage } from '#lib/entry/entrySenses.ts';
	import RichGloss from '#lib/entry/RichGloss.svelte';
	import RichInfo from '#lib/entry/RichInfo.svelte';
	import EntryPitch from '#lib/aids/EntryPitch.svelte';
	import StressedText from '#lib/components/StressedText.svelte';

	// One dictionary entry of a lookup popup. Text that Shift+hover can look
	// up (cross-reference headwords, glosses with Han or kana, rich ones of a
	// monolingual dictionary included) is marked
	// data-scan with the lookup language `lang`; plain English glosses, xref
	// readings and sense numbers are not. `textLang` is the lang attribute
	// of CJK text (zh-Hans/zh-Hant pick glyphs, as in the reader text).
	// `study` shows the add-to-study buttons (absent: no workspace to add to).
	let {
		result,
		lang,
		textLang,
		study,
		hidden = new Set<number>(),
		first = false
	}: {
		result: LookupResult;
		lang: string;
		textLang: string;
		study?: {
			workspaceId: number;
			paragraph: string | null;
			/** The paragraph's place in a library book (#280); null outside one. */
			place?: BookPlace | null;
			/** Whether the automatic sentence saving may run (absent: true; the browser add-on: false). */
			autoSave?: boolean;
			hold: (on: boolean) => void;
			/** The word-state line of an entry (word highlighting on), else absent. */
			stateLine?: ((entryId: number) => string) | null;
		};
		/** Ids of dictionaries the workspace hides; their senses sit behind a button. */
		hidden?: ReadonlySet<number>;
		/** The first result of the root popup (the lookup history's hint). */
		first?: boolean;
	} = $props();

	const ruby = $derived(rubyReading(result, lang));
	// A German noun is shown with its article (das Abteil), from its article lines; a noun of two genders names both
	// (der/das Gehalt), each meaning keeping its own line below.
	const leadArticle = $derived(
		profileOf(lang).genderAid === 'article' && articlesOf(result.term).length === 0
			? nounArticles(result.readings).join('/')
			: ''
	);
	// Russian (#719): the headword with its stress, an inflected form's stressed spellings with their forms.
	const stress = $derived(popupStress(result, lang));
	// Hidden romanisation (#284): the popup and the phone sheet show no hidden reading.
	const roman = useRomanisation();
	const reading = $derived(readingLine(result, lang, roman.shows));
	// A Portuguese word's IPA (#745), in the IPA face (its `-fonipa` lang).
	const ipa = $derived(popupIpa(result, lang));
	const forms = $derived(otherForms(result));
	// The ring and the deck count (#362, design §12): from the book's workspace study history, refreshed when it
	// changes (the Deck action adds the card). Nothing without a workspace to study in.
	// Optional: an entry shown without a session (a test, a static page) has no ring.
	const session = existingApp()?.session ?? null;
	// The person's names and order of the dictionaries in the book's workspace (#397): the first meaning comes from
	// their first dictionary; a dictionary they keep out of lookups is left out (shown on the full entry).
	const own = $derived.by((): LookupResult => {
		const list = session?.workspaces.list ?? [];
		const ws = list.find((w) => w.id === study?.workspaceId) ?? session?.workspaces.current ?? null;
		return {
			...result,
			senses: lookupSenses(result.senses, session?.dictionaries.prefs(ws) ?? dictionaryPrefs(ws))
		};
	});
	// A plain gloss's `lang`: the sense's glossLanguage (the lookup names it), else its dictionary's from the installed
	// list; none when neither knows (an offline record kept before the meaning language was).
	const glossLangOf = (sense: { dictionaryId: number; glossLanguage?: string }): string | undefined =>
		senseGlossLanguage(sense, (id) => session?.dictionaries.glossLanguage(id));
	const sources = $derived(dictionaryNames(own));
	let known = $state<PopupStudy>({ mastery: null, decks: 0 });
	$effect(() => {
		const ws = study?.workspaceId;
		const looked = { entryId: result.entryId, kind: result.kind, term: result.term };
		known = { mastery: null, decks: 0 };
		if (ws === undefined || session === null) return;
		let stale = false;
		const load = (): void => {
			loadStudyHistory(session.study, ws).then(
				(data) => {
					if (stale) return;
					const clock = contextForData(session.zone, data, ws).clock;
					const w = activeWeights(data);
					const ids = new Set(data.cards.map((c) => c.id));
					const reviews = reviewsOfCards(data.reviews, ids);
					const byCard = new Map<string, typeof reviews>();
					for (const r of reviews) byCard.set(r.payload.cardId, [...(byCard.get(r.payload.cardId) ?? []), r]);
					const now = new Date();
					known = popupStudy(looked, data.cards, (id) => {
						const history = byCard.get(id);
						return history === undefined ? null : scheduleFor(id, history, now, w, clock);
					});
				},
				() => {
					if (!stale) known = { mastery: null, decks: 0 };
				}
			);
		};
		load();
		const off = onStudyChange(session.study, (changed) => {
			if (changed === ws) load();
		});
		return () => {
			stale = true;
			off();
		};
	});
	// A form named with its stress (below the word) is not named again as a tag.
	const tags = $derived(
		popupTags(stress && stress.forms.length > 0 ? { ...result, reasons: [] } : result, known.decks)
	);
	const allSenses = $derived(shownSenses(own));
	const partition = $derived(partitionSenses(allSenses, hidden));
	let revealed = $state(false);
	let sensesList = $state<HTMLOListElement | null>(null);

	// The button vanishes once pressed: keep keyboard focus on the list, every sense shown (no second button to press).
	async function reveal(): Promise<void> {
		revealed = true;
		steps = Math.ceil(allSenses.length / SENSES_VISIBLE);
		await tick();
		sensesList?.focus();
	}
	const senses = $derived(revealed ? allSenses : partition.shown);
	// The top dictionary's senses first, at most three; the lower dictionaries in the person's order behind "more"
	// (#503). Vulgar and derogatory senses come last and never show before "more" (#345, #789, docs/contracts/senses).
	let steps = $state(0);
	const visible = $derived(visibleCount(senses.length, firstVisible(senses), steps * SENSES_VISIBLE));
	const more = $derived(senses.length - visible);
	// "More" names the strongest mark of the folded senses it hides (#789: "Show 2 more senses · vulgar").
	const hiddenMark = $derived(foldedMark(senses.slice(visible)));
	const shown = $derived(senses.slice(0, visible));
</script>

<!-- One entry (Reader board): the word and its reading with the mastery ring at the end, the tags (level first,
     at most three, "+n"), the numbered meanings, the dictionaries they come from, the actions. Entries are
     separated by hairlines, never boxed. -->
<article class="entry">
	<header>
		<span class="word">
			<span class="term" lang={textLang}>
				{#if leadArticle}<span class="lead-article">{leadArticle}</span>{' '}{/if}{#if ruby}<ruby>
						{result.term}<rt>{ruby}</rt>
					</ruby>{:else if stress}<StressedText text={result.term} stressed={stress.head} />{:else}<GenderWord
						text={result.term}
						gender={genderOf(lang, result.readings)}
					/>{/if}
			</span>
			{#if reading}<span class="reading accent" lang={textLang}>{reading}</span>{/if}
			{#if ipa}<span class="reading accent" lang={readingLang('ipa', lang)}>{ipa}</span>{/if}
			{#if stress && stress.spellings.length > 0}<span class="reading accent" lang={textLang}>
					{#each stress.spellings as spelling, i (i)}{#if i > 0}{' · '}{/if}<StressedText
							text={result.term}
							stressed={spelling}
						/>{/each}
				</span>{/if}
			{#if stress && stress.forms.length > 0}<span class="inflected">
					{#each stress.forms as form, i (i)}{#if i > 0}{' · '}{/if}<span lang={textLang}>
							<StressedText text={result.matched} stressed={form.text} />
						</span>{#if form.reason}{' '}<span class="reason">{form.reason}</span>{/if}{/each}
				</span>{/if}
			{#if forms.length > 0}<span class="forms" lang={textLang}>{joinForms(forms, lang)}</span>{/if}
		</span>
		{#if known.mastery}
			<!-- A character's ring opens its stats (#399, as the character map's cells do); a word's opens its entry. -->
			<MasteryRing
				value={known.mastery.value}
				stage={known.mastery.stage}
				href={Array.from(result.term).length === 1
					? `/entry/${Number(result.entryId)}/stats`
					: `/entry/${Number(result.entryId)}`}
				label={t(Array.from(result.term).length === 1 ? 'reader.entry.masteryStats' : 'reader.entry.mastery', {
					term: result.term,
					percent: known.mastery.value,
					stage: stageLabel(known.mastery.stage)
				})}
			/>
		{/if}
	</header>

	{#key result.entryId}<EntryPitch entryId={Number(result.entryId)} language={lang} />{/key}

	{#if tags.length > 0}<TagList {tags} label={t('reader.entry.tags')} />{/if}

	{#if senses.length === 0 && result.senses.length > 0}
		<!-- A word whose senses carry no meaning (#710, a Russian word without a meaning pack) says so. -->
		<p class="hidden-note">
			{t('entry.senses.noMeaning', { language: languageName(getLanguage().split('-')[0] ?? 'en') })}
		</p>
	{:else if senses.length > 0}
		<ol class="senses" bind:this={sensesList} tabindex="-1">
			{#each shown as sense, i (i)}
				<li>
					<!-- Once senses of several dictionaries show, each dictionary's first one names it (#503). -->
					{#if dictionaryLabelShown(shown, i)}<span class="pos dictionary">{sense.dictionaryName}</span>{/if}
					<!-- A noun whose meanings differ in gender or plural names each meaning's article line (Gehalt). -->
					{#if articleShown(shown, i) && sense.article}<span class="article" lang={textLang}>
							<ToneText type="article" value={sense.article} />
						</span>{/if}
					{#if sense.scopeKey}<span class="pos scope">{t(sense.scopeKey)}</span>{/if}
					{#if sense.correctedKey}<span class="pos corrected">{t(sense.correctedKey)}</span>{/if}
					{#if sense.mark}<span class="pos mark">{markLabel(sense.mark)}</span>{/if}
					{#each senseChips(sense) as chip, c (c)}<span class="pos">{chip}</span>{/each}
					<!-- Separators are expressions: Svelte trims literal whitespace at block edges. -->
					{#each sense.glosses as gloss, g (g)}
						{#if g > 0}{'; '}{/if}
						{#if sense.richGlosses[g] && hasCjk(gloss)}<span
								class="rich scan"
								data-scan={lang}
								lang={textLang}
							>
								<RichGloss nodes={sense.richGlosses[g] ?? []} dictionaryId={sense.dictionaryId} />
							</span>{:else if sense.richGlosses[g]}<span class="rich">
								<RichGloss nodes={sense.richGlosses[g] ?? []} dictionaryId={sense.dictionaryId} />
							</span>{:else if hasCjk(gloss)}<span class="scan" data-scan={lang} lang={textLang}>
								{gloss}
							</span>{:else}<span lang={glossLangOf(sense)}>{gloss}</span>{/if}
					{/each}
					{#if sense.info.length > 0}<RichInfo info={sense.info} lang={textLang} />{/if}
					{#if sense.xrefs.length > 0}
						<span class="xrefs">
							{`${t('reader.entry.seeAlso')} `}
							<!-- One line: whitespace between these nodes would show before the commas. -->
							{#each sense.xrefs.map(parseXref) as xref, x (x)}{#if x > 0}{', '}{/if}<span
									class="scan"
									data-scan={lang}
									lang={textLang}
								>
									{xref.headword}
								</span>{#if xref.reading}{' '}<span lang={textLang}>
										{`(${xref.reading})`}
									</span>{/if}{#if xref.senseNo}{` ${t('reader.entry.senseNo', { n: xref.senseNo })}`}{/if}{/each}
						</span>
					{/if}
				</li>
			{/each}
		</ol>
		{#if more > 0}
			<button type="button" class="more" onclick={() => (steps += 1)}>
				{moreLabel(more, 'sense')}{#if hiddenMark}{' · '}{markLabel(hiddenMark)}{/if}
			</button>
		{/if}
		{#if partition.allHidden}
			<p class="hidden-note">{t('reader.entry.allHidden')}</p>
		{:else if !revealed && partition.hidden.length > 0}
			<button type="button" class="more reveal" onclick={reveal}>
				{t('reader.entry.showHidden', { count: partition.hidden.length })}
			</button>
		{/if}
	{/if}
	{#if sources.length > 0 || result.matched !== result.term}
		<p class="source">
			{sources.join(' · ')}{#if result.matched !== result.term}{#if sources.length > 0}&ensp;·&ensp;{/if}{t(
					'reader.entry.matched'
				)}
				<span lang={textLang}>{result.matched}</span>{/if}
		</p>
	{/if}
	{#if study}
		<AddToStudyButtons
			{result}
			workspaceId={study.workspaceId}
			paragraph={study.paragraph}
			place={study.place ?? null}
			autoSave={study.autoSave ?? true}
			hold={study.hold}
			stateLine={study.stateLine ? study.stateLine(result.entryId) : null}
			{first}
		/>
	{/if}
</article>

<style>
	.entry {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-3) 0;
	}

	.entry + :global(.entry) {
		border-top: 1px solid var(--hair);
	}

	header {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-2);
	}

	.word {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-width: 0;
	}

	.term {
		font-family: var(--font-hanzi);
		/* The study text size (#234). */
		font-size: calc(var(--font-size-xxl) * var(--study-scale, 1));
		font-weight: var(--weight-strong);
		line-height: 1.15;
	}

	/* A Japanese word's reading is ruby (Task 9: reading --reading-accent,
	   weight 500); the plain reading line is the Chinese path. */
	rt {
		font-size: 0.5em;
		font-weight: var(--weight-medium);
		color: var(--reading-accent);
	}

	/* The reading in the readable accent (design §9). */
	.reading.accent {
		color: var(--reading-accent);
		font-size: var(--font-size-l);
		font-weight: var(--weight-strong);
	}

	.forms,
	.source,
	.reason {
		color: var(--readable-muted);
	}

	/* An inflected Russian form with its stress (#719): the form in the study text, the forms it is muted. */
	.inflected {
		font-size: var(--font-size-m);
	}

	.lead-article {
		font-weight: 400;
		color: var(--readable-muted);
	}
	/* A meaning's own article line, set apart from the chips: it is part of the word, not a tag. */
	.article {
		margin-inline-end: var(--space-2);
		font-weight: 600;
	}
	.pos {
		margin-inline-end: var(--space-1);
		color: var(--readable-muted);
		font-size: var(--font-size-xs);
	}
	.mark,
	.dictionary {
		font-weight: var(--weight-medium);
	}

	.source {
		margin: 0;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
	}

	.senses {
		margin: 0;
		padding-inline-start: 1.2em;
		display: grid;
		gap: 2px;
		font-size: var(--font-size-m);
		line-height: var(--line-body);
	}

	.xrefs {
		color: var(--readable-muted);
		font-style: italic;
	}

	/* Shift+hover looks these up: a faint dotted underline shows where. */
	.scan {
		text-decoration: underline dotted var(--line);
		text-underline-offset: 0.2em;
	}

	.more {
		justify-self: start;
		padding: 0;
		border: none;
		background: none;
		color: var(--reading-accent);
		font: inherit;
		font-size: var(--font-size-xs);
		cursor: pointer;
		text-decoration: underline;
	}

	.hidden-note {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.reveal {
		display: block;
		min-height: var(--hit);
	}
</style>
