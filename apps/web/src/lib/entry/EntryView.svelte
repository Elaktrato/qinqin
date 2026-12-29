<script lang="ts">
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import { genderOf } from '#lib/aids/genders.ts';
	import { hasInWordReadings, isInWordReading, profileOf, soundsAsWritten } from '#lib/languages/profiles.ts';
	import { stressedSpellings } from '#lib/languages/stress.ts';
	import StressedText from '#lib/components/StressedText.svelte';
	import Msg from '#lib/ui/Msg.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { getEntryAudio, type AudioResolution } from '#lib/api/audio.ts';
	import { getCharsUnderRadical, getEntry } from '#lib/api/entries.ts';
	import { getEntryOrOffline, isOfflineCopy } from '#lib/offline/fallback.ts';
	import Anatomy from '#lib/aids/Anatomy.svelte';
	import CharacterOrigin from '#lib/aids/CharacterOrigin.svelte';
	import EntryPicture from '#lib/aids/EntryPicture.svelte';
	import EntryPitch from '#lib/aids/EntryPitch.svelte';
	import SayIt from '#lib/speaking/SayIt.svelte';
	import WordMap from '#lib/aids/WordMap.svelte';
	import { chineseScript } from '#lib/features/practice/lookAlikes/sets.ts';
	import AddToStudy from '#lib/entry/AddToStudy.svelte';
	import EntryEditForm from '#lib/entry/EntryEditForm.svelte';
	import Readings from '#lib/entry/Readings.svelte';
	import Senses from '#lib/entry/Senses.svelte';
	import { creditLine, headwordClips, readingClips } from '#lib/audio/button.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import ShareButton from '#lib/entry/ShareButton.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { entryShareText } from '#lib/entry/shareText.ts';
	import { viewPayload } from '#lib/events/eventPayloads.ts';
	import { loadEntryExtras } from '#lib/entry/extras.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import EntryCorrections from '#lib/corrections/EntryCorrections.svelte';
	import { joinForms, otherForms } from '#lib/features/reader/entryDisplay.ts';
	import Tag from '#lib/ui/Tag.svelte';
	import MasteryRing from '#lib/ui/MasteryRing.svelte';
	import TagList from '#lib/ui/TagList.svelte';
	import type { TreePart } from '#lib/ui/partsTree.ts';
	import { fetchCharacters } from '#lib/api/characters.ts';
	import { fetchComponents } from '#lib/api/components.ts';
	import { search } from '#lib/api/search.ts';
	import type { SearchHit } from '#lib/api/types.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { setKnownMark } from '#lib/studycore/commands/keyed.ts';
	import { entryRing, NOT_STUDIED, type RingValue } from './entryMastery';
	import { partsTreeOf } from './partsTreeOf';
	import { relatedWords, wordsStartingWith, wordsWithHanja } from './related';
	import { confusionLanguage, loadConfusions, type Confusion } from '#lib/features/practice/lookAlikes/confused.ts';
	import { entryDeckState } from './decks';
	import { getEntryRanks } from '#lib/api/frequency.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiMark } from '#lib/api/examples.ts';
	import { StateNote, Notice } from '#lib/ui/index.ts';
	import { EntrySentences } from './entrySentences.svelte';
	import { EntryLoad, type EntryLoadState } from './entryLoad.svelte';
	import { KnownMark } from './knownMark.svelte';
	import { entryTags, variantText } from './entryLabels';
	import { loadProviderNames } from '#lib/features/journal/providerNames.ts';
	import CharacterParts from './CharacterParts.svelte';
	import EntryConfusions from './EntryConfusions.svelte';
	import EntryExamples from './EntryExamples.svelte';
	import EntryNotes from './EntryNotes.svelte';
	import EntryRadical from './EntryRadical.svelte';
	import EntryInflection from './EntryInflection.svelte';
	import WordFacts from './WordFacts.svelte';
	import EntryRelated from './EntryRelated.svelte';
	import EntryFamilies from './EntryFamilies.svelte';
	import EntrySimilar from './EntrySimilar.svelte';
	import { sameLanguage } from '#lib/workspace/dictionaryPrefs.ts';
	import EntrySayings from './EntrySayings.svelte';
	import EntryCollocations from './EntryCollocations.svelte';
	import KoreanFacts from './KoreanFacts.svelte';
	import KoreanSections from './KoreanSections.svelte';
	import EntryGrammar from './EntryGrammar.svelte';
	import { GRAMMAR_ID, PRACTICE_ID, featureEnabled } from '#lib/features/index.ts';
	import EntryStrokes from './EntryStrokes.svelte';
	import WordCharacters from './WordCharacters.svelte';

	const session = useSession();
	// The words shown under a character (the server's prefix matches).
	const WORDS_WITH_MAX = 6;
	const app = useApp();

	let {
		entryId: requestedId,
		headingLevel = 1,
		recordView = true,
		focusOnLoad = false,
		backHref = '/search',
		ontitle,
		onstate
	}: {
		entryId: number | null;
		headingLevel?: 1 | 2;
		recordView?: boolean;
		/** Where the not-found state links back (the search detail keeps its query). */
		backHref?: string;
		/** A phone navigation focuses the entry heading once the entry is on screen. */
		focusOnLoad?: boolean;
		ontitle?: (written: string) => void;
		/** The load's state, so the route's document title can follow it. */
		onstate?: (state: EntryLoadState) => void;
	} = $props();

	// The entry, its load state and its optional sections (entryLoad.svelte.ts).
	const view = new EntryLoad({
		// Offline (#455): the dictionaries kept on this device answer, with the person's corrections overlay.
		fetch: (id) =>
			getEntryOrOffline(id, (entryId) => session.offlineDictionaries.entry(entryId, app.auth.user?.id ?? null)),
		extras: (loaded) => loadEntryExtras(loaded, { chars: getCharsUnderRadical, entry: getEntry }),
		ontitle: (written) => ontitle?.(written),
		onstate: (state) => onstate?.(state)
	});
	const entry = $derived(view.entry);
	// Russian stress (#719): one stressed spelling is drawn in the heading; several (variants, homographs in one entry)
	// are listed under it, none drawn. The stress is never a reading row of its own.
	const stressSpellings = $derived(
		entry && hasInWordReadings(entry.language) ? stressedSpellings(entry.written, entry.readings) : []
	);
	// A Korean pronunciation is a row only where the sound differs from the spelling (학교 [학꾜], not 나무; K7).
	// A Korean word's origin, level, forms and related words (plan K8; ko-words attrs).
	const korean = $derived(entry !== null && profileOf(entry.language).code === 'ko');
	const rowReadings = $derived(
		entry ? entry.readings.filter((r) => !isInWordReading(r.type) && !soundsAsWritten(r, entry.written)) : []
	);
	// The other written forms (事 on the entry shown as こと); search-only ones never.
	const alsoWritten = $derived(entry ? otherForms({ forms: entry.forms ?? [], term: entry.written }, Infinity) : []);
	let rank = $state<number | null>(null);
	let inDecks = $state(0);
	// #361: the entry's mastery ring, the person's known mark, a character's parts tree and its words.
	let ring = $state<RingValue | null>(null);
	const knownMark = new KnownMark({
		set: (ws, id, known) => setKnownMark(session.study, ws, id, known),
		shown: () => view.entry?.id ?? null
	});
	let tree = $state.raw<TreePart[]>([]);
	let wordsWith = $state.raw<SearchHit[]>([]);
	// The entry a view event was already recorded for, so a re-render
	// or a workspace arriving late never double-counts one visit.
	let viewedEntry = $state<number | null>(null);

	// The entry's recordings (signed-in users only; the device voice needs none).
	let audio = $state<AudioResolution | null>(null);

	// AI examples (#186): provider names for the "AI-written" label.
	let providerNames = $state<ReadonlyMap<string, string>>(new Map());
	$effect(() => {
		if (entry?.sentences.some((s) => aiMark(s.ai) !== null)) {
			void loadProviderNames(session.caches.providerNames).then((m) => (providerNames = m));
		}
	});

	// The example sentences' actions (entrySentences.svelte.ts): they read and replace the entry shown here.
	const sentenceActions = new EntrySentences(
		{
			get entry() {
				return view.entry;
			},
			set entry(next) {
				view.entry = next;
			},
			get heading() {
				return headingEl;
			}
		},
		session
	);

	// The word heading, so a phone navigation can move focus into the entry.
	let headingEl = $state<HTMLElement | null>(null);
	$effect(() => {
		if (!focusOnLoad || entry === null || headingEl === null) return;
		headingEl.focus();
	});

	function retry(): void {
		const id = requestedId;
		if (id !== null) void view.load(id);
	}

	const editing = $derived(page.url.searchParams.get('edit') === '1');

	// Cancel drops ?edit=1 without a round trip or a scroll jump. The
	// entry effect keys on the id only, so the view is not refetched.
	function closeEditor(): void {
		const id = requestedId;
		if (id === null) return;
		void goto(`/entry/${id}`, { replace: true, reset: false });
	}

	// The route param is the source of truth: loading it also makes
	// navigating between entries refetch instead of showing stale data.
	$effect(() => {
		const id = requestedId;
		if (id === null) {
			view.none();
			return;
		}
		void view.load(id);
	});

	const audioSettings = $derived(readAudioSettings(session.workspaces.current?.settings));
	const headClips = $derived(headwordClips(audio));
	const audioFor = $derived(entry ? readingClips(audio, entry.readings) : null);
	const related = $derived(entry ? relatedWords(entry) : []);
	// The Grammar section (the lessons naming the word) follows the Grammar feature switch.
	const grammarOn = $derived(
		session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, session.features.list)
	);
	const practiceOn = $derived(
		session.features.status === 'ready' && featureEnabled(PRACTICE_ID, session.features.list)
	);
	// Look-alike characters (#228): the bundled sets, in the workspace's script when it reads the entry's language.
	let confusions = $state<Confusion[]>([]);
	$effect(() => {
		const written = entry?.written ?? '';
		const language = entry === null ? '' : confusionLanguage(entry.language, session.workspaces.current?.language);
		confusions = [];
		if (written === '' || language === '') return;
		let live = true;
		void loadConfusions(written, language).then((found) => {
			if (live) confusions = found;
		});
		return () => {
			live = false;
		};
	});
	const strokeChar = $derived(
		entry?.kind === 'character' ? entry.written : (view.chosenChar ?? entry?.characters?.[0]?.written ?? null)
	);
	// The credit of every recording this page can play.
	const credit = $derived(creditLine([...headClips, ...(audio?.syllables ?? []).flatMap((slot) => slot ?? [])]));

	// Load the recordings once the entry is known; a failure just means no audio.
	$effect(() => {
		const id = entry?.id ?? null;
		audio = null;
		if (id === null || !app.auth.token) return;
		void getEntryAudio(session.caches.audio, id).then(
			(r) => {
				if (entry?.id === id) audio = r;
			},
			() => {}
		);
	});

	// Frequency rank and deck count are optional extras: failures leave them out.
	$effect(() => {
		const current = entry;
		rank = null;
		if (!current || !app.auth.token) return;
		void getEntryRanks(current.language, [current.id]).then(
			(r) => {
				if (entry?.id === current.id) rank = r.ranks.find((x) => x.id === current.id)?.rank ?? null;
			},
			() => {}
		);
	});

	function refreshDecks(): void {
		const current = entry;
		const workspace = session.workspaces.current?.id;
		if (!current || workspace === undefined) return;
		void getStudyData(session.study, workspace, { force: true }).then(
			(data) => {
				if (entry?.id === current.id) inDecks = entryDeckState(data, current.id).inDecks;
			},
			() => {}
		);
	}

	$effect(() => {
		const current = entry;
		const workspace = session.workspaces.current?.id;
		inDecks = 0;
		if (!current || workspace === undefined) return;
		void getStudyData(session.study, workspace).then(
			(data) => {
				if (entry?.id !== current.id) return;
				const state = entryDeckState(data, current.id);
				inDecks = state.inDecks;
				knownMark.known = state.known;
			},
			() => {}
		);
	});

	// The ring: the word's card or the character's mastery (lib/entry/entryMastery); signed in with a workspace.
	$effect(() => {
		const current = entry;
		const ws = session.workspaces.current?.id;
		ring = null;
		if (!current || ws === undefined || !app.auth.token) return;
		ring = NOT_STUDIED;
		let live = true;
		void loadStudyHistory(session.study, ws).then(
			(history) => {
				if (!live || entry?.id !== current.id) return;
				ring = entryRing(history, session.zone, ws, session.deps.now(), current);
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	function toggleKnown(): void {
		const current = entry;
		const ws = session.workspaces.current?.id;
		if (!current || ws === undefined) return;
		void knownMark.toggle(ws, current.id);
	}

	// A character: the parts tree (two levels) and the words that start with it; a Hanja of a language that keeps them
	// in the word's origin (profile hanja, Korean): the words written with it.
	$effect(() => {
		const current = entry;
		tree = [];
		wordsWith = [];
		if (!current || current.kind !== 'character') return;
		let live = true;
		void Promise.all([
			fetchComponents(session.caches.components, current.language),
			fetchCharacters(session.caches.characters, current.language)
		]).then(
			([components, universe]) => {
				if (live) tree = partsTreeOf(current.written, components.chars, universe.chars);
			},
			() => {}
		);
		void search(current.language, current.written, { kind: 'word' }).then(
			(hits) => {
				if (!live) return;
				wordsWith = profileOf(current.language).hanja
					? wordsWithHanja(hits, WORDS_WITH_MAX)
					: wordsStartingWith(hits, current.written, WORDS_WITH_MAX);
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const tags = $derived(entry ? entryTags(entry, rank, inDecks) : []);

	// Record the visit once the entry and the workspace are both known:
	// the shell may still be loading workspaces when the entry lands.
	$effect(() => {
		if (!recordView) return;
		const viewed = entry?.id ?? null;
		const workspace = session.workspaces.current?.id ?? null;
		if (viewed === null || workspace === null || viewedEntry === viewed) return;
		viewedEntry = viewed;
		void session.events.record('view', workspace, viewPayload(viewed));
	});
</script>

<div class="entry-view">
	{#if view.loading}
		<p class="hint" aria-live="polite">{t('entry.page.loading')}</p>
	{:else if view.notFound}
		<StateNote
			kind="not-found"
			level={headingLevel === 1 ? 1 : 2}
			title={t('entry.page.notFound')}
			text={t('entry.page.notFoundText')}
			action={{ label: t('entry.page.backToSearch'), href: backHref }}
		/>
	{:else if view.error}
		<StateNote
			kind="error"
			level={headingLevel === 1 ? 1 : 2}
			text={view.error}
			action={{ label: t('common.action.retry'), onclick: retry }}
		/>
	{:else if entry}
		{#if isOfflineCopy(entry)}
			<Notice title={t('entry.offline.title')} text={t('entry.offline.text')} />
		{/if}
		<header class="head" class:with-ring={ring !== null}>
			{#if ring}
				<div class="ring">
					<MasteryRing
						value={ring.value}
						stage={ring.stage}
						caption={ring.stage === 'none' && knownMark.known ? t('entry.known.ring') : undefined}
						href={entry.kind === 'character' ? `/entry/${entry.id}/stats` : undefined}
					/>
				</div>
			{/if}
			<!-- The word, its other forms and readings sit beside the ring's column, so a long readings line wraps
			     before the ring and its stage label instead of running under them. -->
			<div class="title">
				<div class="word-line">
					<svelte:element
						this={headingLevel === 1 ? 'h1' : 'h2'}
						class="written"
						bind:this={headingEl}
						tabindex="-1"
						lang={studyLang(entry.language)}
					>
						<GenderWord
							text={entry.written}
							stressed={stressSpellings.length === 1 ? stressSpellings[0] : null}
							gender={genderOf(entry.language, entry.readings, entry.attrs)}
							language={entry.language}
						/>
					</svelte:element>
					{#each entry.variants as variant (variant.id)}
						<a class="variant" href={`/entry/${variant.id}`} lang={studyLang(entry.language)}>
							{variant.written} <small>{variantText(entry, variant)}</small>
						</a>
					{/each}
				</div>
				{#if alsoWritten.length > 0}
					<p class="also-written">
						<Msg key="entry.page.alsoWritten" args={{ forms: joinForms(alsoWritten, entry.language) }}>
							{#snippet forms(text: string)}<span lang={studyLang(entry?.language)}>
									{text}
								</span>{/snippet}
						</Msg>
					</p>
				{/if}
				{#if stressSpellings.length > 1}
					<p class="stress-spellings" lang={studyLang(entry.language)}>
						{#each stressSpellings as spelling, i (i)}{#if i > 0}{' · '}{/if}<StressedText
								text={entry.written}
								stressed={spelling}
							/>{/each}
					</p>
				{/if}
				<WordFacts
					language={entry.language}
					attrs={entry.attrs}
					word={stressSpellings.length === 1 ? stressSpellings[0] : entry.written}
				/>
				{#if korean}<KoreanFacts language={entry.language} attrs={entry.attrs} />{/if}
				<div class="reads">
					<Readings
						readings={rowReadings}
						audioFor={audioFor ?? undefined}
						word={entry.written}
						lang={entry.language}
						language={entry.language}
						deviceVoice={audioSettings.deviceVoice}
					/>
					<PlayButton
						clips={headClips}
						speakText={entry.written}
						lang={entry.language}
						deviceVoice={audioSettings.deviceVoice}
						label={entry.written}
					/>
				</div>
			</div>
			{#key entry.id}<EntryPitch entryId={entry.id} language={entry.language} />{/key}
			<!-- Say it (#136): shadow the word; nothing kept, nothing counted. -->
			{#key entry.id}<SayIt
					text={entry.written}
					language={entry.language}
					readings={entry.readings}
					entryId={entry.id}
				/>{/key}
			{#if credit}<p class="credit">{credit}</p>{/if}
			<div class="chips">
				<TagList {tags} max={4} label={t('entry.tags.label')} />
				{#if entry.language !== session.workspaces.current?.language}
					<Tag>{languageLabel(entry.language)}</Tag>
				{/if}
			</div>
			{#key entry.id}<EntryPicture entryId={entry.id} size={8} />{/key}
			<!-- The entry's actions are icons with tooltips (owner request 2026-12-09): the + adds to a deck in the
			     accent, the check marks it known (the accent when it is), then edit and share. -->
			<div class="actions">
				<AddToStudy
					onadded={refreshDecks}
					entryId={entry.id}
					written={entry.written}
					sentenceId={entry.sentences?.[0]?.id}
					kind={entry.kind}
				/>
				{#if session.workspaces.current && app.auth.token}
					<IconButton
						icon="check"
						label={t('entry.known.mark')}
						pressed={knownMark.known}
						disabled={knownMark.busy}
						aria-busy={knownMark.busy}
						onclick={() => toggleKnown()}
					/>
				{/if}
				{#if !editing}
					<IconButton icon="edit" label={t('entry.page.edit')} href={`/entry/${entry.id}?edit=1`} />
				{/if}
				<ShareButton icon text={entryShareText(entry)} label={t('entry.page.shareLabel')} />
			</div>
			{#if knownMark.error}<p class="example-error" role="alert">{knownMark.error}</p>{/if}
		</header>

		{#if editing}
			{#key entry.id}
				<EntryEditForm {entry} onSaved={(updated) => view.saved(updated)} onCancel={closeEditor} />
			{/key}
		{:else}
			<div class="columns">
				<!-- On a phone the page reads in learning order (design review 2026-12-29): meanings, the characters with
				     their strokes, examples, related words, then notes and corrections; the groups below say where. -->
				<div class="main">
					<div class="group meanings">
						{#key entry.id}<Senses
								senses={entry.senses}
								senseGroups={entry.senseGroups}
								language={entry.language}
							/>{/key}
						<EntryInflection
							attrs={entry.attrs}
							language={entry.language}
							word={stressSpellings.length === 1 ? stressSpellings[0] : entry.written}
						/>
						{#if korean}<KoreanSections
								language={entry.language}
								attrs={entry.attrs}
								word={entry.written}
							/>{/if}
					</div>
					<EntryExamples {entry} {sentenceActions} {providerNames} />
					<div class="group late">
						{#key entry.id}<EntryCorrections {entry} />{/key}
					</div>
					{#key entry.id}<CharacterOrigin
							entryId={entry.id}
							written={entry.written}
							language={entry.language}
						/>{/key}
					{#key entry.id}<WordMap
							entryId={entry.id}
							{entry}
							{confusions}
							hant={chineseScript(session.workspaces.current?.language ?? entry.language) === 'Hant'}
						/>{/key}
					{#if related.length > 0}<EntryRelated words={related} language={entry.language} />{/if}
					{#key entry.id}<EntryFamilies entryId={entry.id} language={entry.language} />{/key}
					<EntrySimilar
						written={entry.written}
						language={confusionLanguage(entry.language, session.workspaces.current?.language)}
						practice={practiceOn &&
							sameLanguage(entry.language, session.workspaces.current?.language ?? '')}
					/>
					{#key entry.id}<EntrySayings entryId={entry.id} language={entry.language} />{/key}
					{#key entry.id}<EntryCollocations entryId={entry.id} language={entry.language} />{/key}
					{#if grammarOn && entry.grammar && entry.grammar.length > 0}<EntryGrammar
							lessons={entry.grammar}
							language={entry.language}
						/>{/if}
				</div>
				<aside class="side">
					<div class="group chars">
						{#if entry.characters && entry.characters.length > 0}
							<WordCharacters characters={entry.characters} language={entry.language} />
						{/if}
						<CharacterParts
							written={entry.written}
							kind={entry.kind}
							language={entry.language}
							{tree}
							words={wordsWith}
						/>
						{#if strokeChar !== null && entry.kind !== 'character'}
							<Anatomy
								char={strokeChar}
								language={entry.language}
								radical={entry.kind === 'character' ? view.radicalWritten : ''}
							/>
						{/if}
						{#if profileOf(entry.language).strokes && strokeChar !== null}
							<EntryStrokes {entry} char={strokeChar} onpick={(c) => (view.chosenChar = c)} />
						{/if}
					</div>
					{#if confusions.length > 0}
						<EntryConfusions {confusions} written={entry.written} language={entry.language} />
					{/if}
					{#if !editing && session.workspaces.current}
						<EntryNotes
							workspaceId={session.workspaces.current.id}
							entryId={entry.id}
							language={entry.language}
						/>
					{/if}
					<EntryRadical {entry} radicalWritten={view.radicalWritten} chars={view.chars} />
				</aside>
			</div>
		{/if}
	{/if}
</div>

<style>
	.hint {
		margin-top: 1.5rem;
		color: var(--readable-muted);
	}

	.head {
		display: grid;
		gap: var(--space-2);
		padding-bottom: var(--space-4);
		box-shadow: inset 0 -1px 0 var(--hair);
	}

	/* The ring sits at the end of the head, beside the word (Entry and Character boards): in a column of its own
	   next to the title block, so neither the word nor the readings run under the ring or its stage label. */
	.head.with-ring {
		grid-template-columns: minmax(0, 1fr) auto;
	}
	.head.with-ring > :global(*) {
		grid-column: 1 / -1;
	}
	.head.with-ring > .title {
		grid-column: 1;
		grid-row: 1;
	}
	.head.with-ring > .ring {
		grid-column: 2;
		grid-row: 1;
		align-self: start;
	}
	.title {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}
	.word-line {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
	}

	.written {
		margin: 0;
		/* The study text size (#234); a headword this large grows at most 1.5×. */
		font-size: calc(3.5rem * min(var(--study-scale, 1), 1.5));
		font-weight: var(--weight-regular);
		line-height: 1.05;
		/* Give the written form room without letting a long word overflow. */
		overflow-wrap: anywhere;
	}

	.variant {
		color: var(--readable-muted);
		font-size: 1.25rem;
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.variant small {
		font-size: var(--font-size-label);
	}

	.also-written {
		margin: 0;
		color: var(--readable-muted);
	}

	.stress-spellings {
		margin: 0;
		font-size: var(--font-size-l);
		color: var(--reading-accent);
	}

	.reads {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.credit {
		margin: 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}

	/* One line on a phone: the study status, then the icons close together (44px targets need no gap). */
	.actions {
		display: flex;
		align-items: center;
		gap: 0;
		min-width: 0;
	}

	.entry-view {
		container-type: inline-size;
	}

	.columns {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		align-items: start;
		margin-top: var(--space-4);
	}

	.example-error {
		margin: 0;
		color: var(--readable-bad);
	}

	.main,
	.side {
		min-width: 0;
		display: grid;
		gap: var(--space-4);
		align-content: start;
	}

	.group {
		display: grid;
		gap: var(--space-4);
		min-width: 0;
	}
	.group:empty {
		display: none;
	}

	/* A phone: one column in learning order. The two columns' sections become one list; the meanings come first, then
	   the characters and their strokes, then the examples and the rest of the main column, then the side's notes and
	   confusions, the corrections last. */
	@container (max-width: 47.99rem) {
		.columns {
			display: flex;
			flex-direction: column;
			gap: var(--space-4);
		}
		.main,
		.side {
			display: contents;
		}
		.main > :global(*) {
			order: 2;
		}
		.main > .meanings,
		.side > .chars {
			order: 1;
		}
		.side > :global(*) {
			order: 3;
		}
		.main > .late {
			order: 4;
		}
	}

	@container (min-width: 48rem) {
		.columns {
			grid-template-columns: minmax(0, 1fr) 17rem;
		}
		.side {
			box-shadow: inset 1px 0 0 var(--hair);
			padding-inline-start: var(--space-4);
		}
	}
</style>
