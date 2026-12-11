<script lang="ts">
	import { tick } from 'svelte';
	import { profileOf } from '#lib/languages/profiles.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import Msg from '#lib/ui/Msg.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError } from '#lib/api/client.ts';
	import { getEntryAudio, type AudioResolution } from '#lib/api/audio.ts';
	import { getCharsUnderRadical, getEntry } from '#lib/api/entries.ts';
	import { getEntryOrOffline, isOfflineCopy } from '#lib/offline/fallback.ts';
	import type { Entry, EntryBase, EntryDetail } from '#lib/api/types.ts';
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
	import Sentences from '#lib/entry/Sentences.svelte';
	import StrokePlayer from '#lib/entry/StrokePlayer.svelte';
	import { creditLine, headwordClips, readingClips } from '#lib/audio/button.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import ShareButton from '#lib/entry/ShareButton.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import { entryShareText } from '#lib/entry/shareText.ts';
	import { viewPayload } from '#lib/events/eventPayloads.ts';
	import { loadEntryExtras } from '#lib/entry/extras.ts';
	import ReadingText from '#lib/components/ReadingText.svelte';
	import { glossLang, readingLang, studyLang } from '#lib/i18n/lang.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { entryRadicalLinks } from '#lib/radicals/selection.ts';
	import EntryNote from '#lib/notes/EntryNote.svelte';
	import SharedNotes from '#lib/notes/SharedNotes.svelte';
	import EntryCorrections from '#lib/corrections/EntryCorrections.svelte';
	import { joinForms, otherForms } from '#lib/features/reader/entryDisplay.ts';
	import Tag from '#lib/ui/Tag.svelte';
	import MasteryRing from '#lib/ui/MasteryRing.svelte';
	import PartsTree from '#lib/ui/PartsTree.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import TagList from '#lib/ui/TagList.svelte';
	import WordRow from '#lib/ui/WordRow.svelte';
	import type { TagItem } from '#lib/ui/tags.ts';
	import type { TreePart } from '#lib/ui/partsTree.ts';
	import { fetchCharacters } from '#lib/api/characters.ts';
	import { fetchComponents } from '#lib/api/components.ts';
	import { search } from '#lib/api/search.ts';
	import type { SearchHit } from '#lib/api/types.ts';
	import { firstGloss } from '#lib/search/rowText.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import { contextForData } from '#lib/studycore/currentContext.ts';
	import { setKnownMark } from '#lib/studycore/commands/keyed.ts';
	import { masteryIndex, NOT_STUDIED, type RingValue } from './entryMastery';
	import { partsTreeOf } from './partsTreeOf';
	import { badgeScheme } from './badgeText';
	import { hiddenDictionaries } from '#lib/workspace/dictionaryVisibility.ts';
	import { relatedWords } from './related';
	import { confusionLanguage, loadConfusions, type Confusion } from '#lib/features/practice/lookAlikes/confused.ts';
	import { decksContaining } from './decks';
	import { variantLabel } from './variant';
	import { characterMeta } from './characterMeta';
	import { getEntryRanks } from '#lib/api/frequency.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import AiExamples from './examples/AiExamples.svelte';
	import ExampleActions from './examples/ExampleActions.svelte';
	import { aiLabel, generateErrorText } from './examples/examples';
	import { aiMark, deleteAiSentence, type ReportReason } from '#lib/api/examples.ts';
	import { addSentence as postSentence, removeSentence } from '#lib/api/entries.ts';
	import { addCard, deleteCards } from '#lib/features/flashcards/commands/cards.ts';
	import { saveBookSentence } from '#lib/features/reader/savedSentences.ts';
	import TranslationEditor from './TranslationEditor.svelte';
	import { Button, Notice, StateNote } from '#lib/ui/index.ts';
	import { removeOwnSentence } from './removeSentence';
	import type { Sentence } from '#lib/api/types.ts';
	import { loadProviderNames } from '#lib/features/journal/providerNames.ts';

	const session = useSession();
	// The words shown under a character (the server's prefix matches).
	const WORDS_WITH_MAX = 6;
	// Bumped when a shared mnemonic was copied into the note (#332): the note reloads.
	let noteVersion = $state(0);
	const roman = useRomanisation();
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
		onstate?: (state: 'loading' | 'ready' | 'notfound' | 'error') => void;
	} = $props();

	let entry = $state<Entry | null>(null);
	let chars = $state<EntryBase[]>([]);
	// The other written forms (事 on the entry shown as こと); search-only ones never.
	const alsoWritten = $derived(
		entry ? otherForms({ forms: entry.forms ?? [], term: entry.written }, Infinity) : []
	);
	// The radical's written form, once fetched; empty shows the id instead.
	let radicalWritten = $state('');
	let rank = $state<number | null>(null);
	let chosenChar = $state<string | null>(null);
	let inDecks = $state(0);
	// #361: the entry's mastery ring, the person's known mark, a character's parts tree and its words.
	let ring = $state<RingValue | null>(null);
	let known = $state(false);
	let knownBusy = $state(false);
	let knownError = $state('');
	let tree = $state.raw<TreePart[]>([]);
	let wordsWith = $state.raw<SearchHit[]>([]);
	let loading = $state(true);
	let notFound = $state(false);
	let error = $state('');
	// The entry a view event was already recorded for, so a re-render
	// or a workspace arriving late never double-counts one visit.
	let viewedEntry = $state<number | null>(null);

	// The entry's recordings (signed-in users only; the device voice needs none).
	let audio = $state<AudioResolution | null>(null);

	// AI examples (#186): provider names for the "AI-written" label, and the
	// last delete or report failure of a kept one.
	let providerNames = $state<ReadonlyMap<string, string>>(new Map());
	let exampleError = $state('');
	$effect(() => {
		if (entry?.sentences.some((s) => aiMark(s.ai) !== null)) {
			void loadProviderNames(session.caches.providerNames).then((m) => (providerNames = m));
		}
	});

	// After a kept or deleted AI example the entry is fetched again in the
	// background: the service worker's offline copy of the answer follows.
	function refreshOfflineCopy(id: number): void {
		void getEntry(id).catch(() => {});
	}

	function addSentence(sentence: Sentence): void {
		if (entry && sentence.entryId === entry.id) {
			entry = { ...entry, sentences: [...entry.sentences, sentence] };
			refreshOfflineCopy(entry.id);
			// Its study cards are planned from its sentences (#288): ask again.
			session.eligibility.forget(entry.id);
		}
	}

	// Removing an own sentence (#279) also tombstones its Word Salad cards in
	// every workspace of the entry's language; `remove` is the delete call.
	async function dropSentence(sentence: Sentence, remove: (entryId: number, sentenceId: number) => Promise<void>): Promise<void> {
		if (!entry) return;
		const language = entry.language;
		const { cardsLeft } = await removeOwnSentence(
			{
				remove,
				workspaces: session.workspaces.list.filter((w) => w.language === language).map((w) => w.id),
				cards: async (ws) => (await getStudyData(session.study, ws)).cards,
				deleteCards: (ws, ids) => deleteCards(session.study, ws, ids)
			},
			entry.id,
			sentence.id
		);
		if (cardsLeft) exampleError = t('entry.sentences.cardsLeft');
	}

	// Read the sentence (#184): an own sentence becomes a card of the current
	// workspace (its language must be the entry's); `readNote` says what happened.
	let readNote = $state('');
	async function makeReadCard(sentence: Sentence): Promise<void> {
		if (!entry) return;
		exampleError = '';
		readNote = '';
		const ws = session.workspaces.current;
		if (!ws || ws.language !== entry.language) {
			exampleError = t('entry.sentences.readNoWorkspace');
			return;
		}
		try {
			const out = await saveBookSentence(
				{
					cards: async (id) => (await getStudyData(session.study, id)).cards,
					getEntry,
					addSentence: postSentence,
					addCard: (id, entryId, opts) => addCard(session.study, id, entryId, opts)
				},
				{ workspaceId: ws.id, entryId: entry.id, entryKind: entry.kind, text: sentence.hanzi, kind: 'read' }
			);
			readNote =
				out.outcome === 'saved'
					? t('entry.sentences.readAdded')
					: out.outcome === 'already'
						? t('reader.study.readAlready')
						: out.outcome === 'savedNoCard'
							? t('reader.study.readSavedNoCard')
							: '';
		} catch (err) {
			exampleError = errorText(err, t('entry.sentences.readFailed'));
		}
	}

	/** A translation saved on the page (#184) replaces the sentence in the entry. */
	function translated(next: Sentence): void {
		if (!entry || next.entryId !== entry.id) return;
		entry = { ...entry, sentences: entry.sentences.map((s) => (s.id === next.id ? next : s)) };
		refreshOfflineCopy(entry.id);
	}

	async function removeOwn(sentence: Sentence): Promise<void> {
		if (!entry) return;
		exampleError = '';
		try {
			await dropSentence(sentence, removeSentence);
			entry = { ...entry, sentences: entry.sentences.filter((s) => s.id !== sentence.id) };
			refreshOfflineCopy(entry.id);
			session.eligibility.forget(entry.id);
			await tick();
			(document.getElementById('sentences-heading') ?? headingEl)?.focus();
		} catch (err) {
			exampleError = errorText(err, t('entry.sentences.removeFailed'));
		}
	}

	async function removeAiSentence(sentence: Sentence, reason?: ReportReason): Promise<void> {
		if (!entry) return;
		exampleError = '';
		try {
			await dropSentence(sentence, (entryId, sentenceId) => deleteAiSentence(entryId, sentenceId, reason));
			const aiIds = entry.sentences.filter((s) => aiMark(s.ai) !== null).map((s) => s.id);
			const index = aiIds.indexOf(sentence.id);
			entry = { ...entry, sentences: entry.sentences.filter((s) => s.id !== sentence.id) };
			refreshOfflineCopy(entry.id);
			session.eligibility.forget(entry.id);
			// The focus stays in the examples: the next AI example's first button,
			// else the AI examples heading, the examples heading or the word.
			await tick();
			const left = aiIds.filter((id) => id !== sentence.id);
			const next = left[Math.min(Math.max(index, 0), left.length - 1)];
			const button = next === undefined ? null : document.querySelector<HTMLElement>(`[aria-describedby="sentence-${next}"]`);
			(button ?? document.getElementById('ai-examples-heading') ?? document.getElementById('sentences-heading') ?? headingEl)?.focus();
		} catch (err) {
			exampleError = generateErrorText(err);
		}
	}

	// Guards against a slow earlier request overwriting a newer entry.
	let requestSeq = 0;

	// The word heading, so a phone navigation can move focus into the entry.
	let headingEl = $state<HTMLElement | null>(null);
	$effect(() => {
		if (!focusOnLoad || entry === null || headingEl === null) return;
		headingEl.focus();
	});

	async function load(id: number): Promise<void> {
		const seq = ++requestSeq;
		loading = true;
		notFound = false;
		error = '';
		entry = null;
		chars = [];
		radicalWritten = '';
		chosenChar = null;
		onstate?.('loading');
		try {
			// Offline (#455): the dictionaries kept on this device answer, with the person's corrections overlay.
			const loaded = await getEntryOrOffline(id, (entryId) => session.offlineDictionaries.entry(entryId, app.auth.user?.id ?? null));
			if (seq !== requestSeq) return;
			entry = loaded;
			ontitle?.(loaded.written);
			onstate?.('ready');
			// The optional sections must never blank the page: they load after
			// the entry is on screen and fall back to nothing on failure.
			void loadExtras(loaded, seq);
		} catch (err) {
			if (seq !== requestSeq) return;
			if (err instanceof ApiError && err.status === 404) {
				notFound = true;
				onstate?.('notfound');
			} else {
				error = errorText(err, t('entry.page.loadFailed'));
				onstate?.('error');
			}
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	async function loadExtras(loaded: Entry, seq: number): Promise<void> {
		const extras = await loadEntryExtras(loaded, { chars: getCharsUnderRadical, entry: getEntry });
		if (seq !== requestSeq) return;
		chars = extras.chars;
		radicalWritten = extras.radicalWritten;
	}

	function retry(): void {
		const id = requestedId;
		if (id !== null) void load(id);
	}

	const editing = $derived(page.url.searchParams.get('edit') === '1');

	// Cancel drops ?edit=1 without a round trip or a scroll jump. The
	// entry effect keys on the id only, so the view is not refetched.
	function closeEditor(): void {
		const id = requestedId;
		if (id === null) return;
		void goto(`/entry/${id}`, { replace: true, reset: false });
	}

	function handleSaved(updated: EntryDetail): void {
		// The PUT response is the caller's patched view, so it replaces
		// the entry without another GET; the route's title follows the edit.
		entry = updated;
		ontitle?.(updated.written);
	}

	// The route param is the source of truth: loading it also makes
	// navigating between entries refetch instead of showing stale data.
	$effect(() => {
		const id = requestedId;
		if (id === null) {
			requestSeq++;
			entry = null;
			chars = [];
			radicalWritten = '';
			loading = false;
			error = '';
			notFound = true;
			onstate?.('notfound');
			return;
		}
		void load(id);
	});

	const lookupLinks = $derived(
		entry === null ? {} : entryRadicalLinks(entry.written, entry.kind, radicalWritten)
	);
	const audioSettings = $derived(readAudioSettings(session.workspaces.current?.settings));
	const headClips = $derived(headwordClips(audio));
	const audioFor = $derived(entry ? readingClips(audio, entry.readings) : null);
	// The credit of every recording this page can play.
	const related = $derived(entry ? relatedWords(entry) : []);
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
		entry?.kind === 'character' ? entry.written : (chosenChar ?? entry?.characters?.[0]?.written ?? null)
	);
	const credit = $derived(
		creditLine([...headClips, ...(audio?.syllables ?? []).flatMap((slot) => slot ?? [])])
	);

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
				if (entry?.id === current.id) inDecks = decksContaining(data, current.id);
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
				inDecks = decksContaining(data, current.id);
				known = (data.known ?? []).some((k) => k === current.id);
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
				const clock = contextForData(session.zone, history, ws).clock;
				ring = masteryIndex(history, new Date(), activeWeights(history), clock, [current]).get(current.id) ?? NOT_STUDIED;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	async function toggleKnown(): Promise<void> {
		const current = entry;
		const ws = session.workspaces.current?.id;
		if (!current || ws === undefined || knownBusy) return;
		const next = !known;
		knownBusy = true;
		knownError = '';
		try {
			await setKnownMark(session.study, ws, current.id, next);
			if (entry?.id === current.id) known = next;
		} catch (err) {
			knownError = errorText(err, t('entry.known.failed'));
		} finally {
			knownBusy = false;
		}
	}

	// A character: the parts tree (two levels) and the words that start with it.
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
				if (live) wordsWith = hits.filter((h) => h.written !== current.written && h.written.startsWith(current.written)).slice(0, WORDS_WITH_MAX);
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	const tags = $derived.by((): TagItem[] => {
		if (!entry) return [];
		const out: TagItem[] = entry.badges.map((b) => ({
			kind: 'level',
			label: `${badgeScheme(b.schemeName)} ${b.levelName}${b.derived ? ` · ${t('entry.badges.derived')}` : ''}`
		}));
		if (rank !== null) out.push({ kind: 'frequency', label: t('entry.chips.frequency', { rank: formatNumber(rank) }) });
		out.push({ kind: 'wordKind', label: t(entry.kind === 'character' ? 'entry.chips.character' : 'entry.chips.word') });
		if (inDecks > 0) out.push({ kind: 'own', label: t('entry.chips.inDecks', { count: inDecks }) });
		return out;
	});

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

	function variantText(variant: EntryBase): string {
		if (!entry) return '';
		const label = variantLabel(entry, variant);
		return label === 'traditional'
			? t('entry.page.traditional')
			: label === 'simplified'
				? t('entry.page.simplified')
				: t('entry.page.variant');
	}
</script>

<div class="entry-view">
	{#if loading}
		<p class="hint" aria-live="polite">{t('entry.page.loading')}</p>
	{:else if notFound}
		<StateNote kind="not-found" level={headingLevel === 1 ? 1 : 2} title={t('entry.page.notFound')} text={t('entry.page.notFoundText')}
			action={{ label: t('entry.page.backToSearch'), href: backHref }} />
	{:else if error}
		<StateNote kind="error" level={headingLevel === 1 ? 1 : 2} text={error} action={{ label: t('common.action.retry'), onclick: retry }} />
	{:else if entry}
		{#if isOfflineCopy(entry)}
			<Notice title={t('entry.offline.title')} text={t('entry.offline.text')} />
		{/if}
		<header class="head" class:with-ring={ring !== null}>
			{#if ring}
				<div class="ring">
					<MasteryRing value={ring.value} stage={ring.stage} href={entry.kind === 'character' ? `/entry/${entry.id}/stats` : undefined} />
				</div>
			{/if}
			<!-- The word, its other forms and readings sit beside the ring's column, so a long readings line wraps
			     before the ring and its stage label instead of running under them. -->
			<div class="title">
				<div class="word-line">
					<svelte:element this={headingLevel === 1 ? 'h1' : 'h2'} class="written" bind:this={headingEl} tabindex="-1" lang={studyLang(entry.language)}>{entry.written}</svelte:element>
					{#each entry.variants as variant (variant.id)}
						<a class="variant" href={`/entry/${variant.id}`} lang={studyLang(entry.language)}
							>{variant.written} <small>{variantText(variant)}</small></a
						>
					{/each}
				</div>
				{#if alsoWritten.length > 0}
					<p class="also-written">
						<Msg key="entry.page.alsoWritten" args={{ forms: joinForms(alsoWritten, entry.language) }}
							>{#snippet forms(text: string)}<span lang={studyLang(entry?.language)}>{text}</span>{/snippet}</Msg
						>
					</p>
				{/if}
				<div class="reads">
					<Readings
						readings={entry.readings}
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
			{#key entry.id}<SayIt text={entry.written} language={entry.language} readings={entry.readings} entryId={entry.id} />{/key}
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
					<IconButton icon="check" label={t('entry.known.mark')} pressed={known} disabled={knownBusy} aria-busy={knownBusy} onclick={() => void toggleKnown()} />
				{/if}
				{#if !editing}
					<IconButton icon="edit" label={t('entry.page.edit')} href={`/entry/${entry.id}?edit=1`} />
				{/if}
				<ShareButton icon text={entryShareText(entry)} label={t('entry.page.shareLabel')} />
			</div>
			{#if knownError}<p class="example-error" role="alert">{knownError}</p>{/if}
		</header>

		{#if editing}
		{#key entry.id}
			<EntryEditForm entry={entry} onSaved={handleSaved} onCancel={closeEditor} />
		{/key}
	{:else}
		<div class="columns">
			<div class="main">
				{#key entry.id}<Senses senses={entry.senses} senseGroups={entry.senseGroups} />{/key}
				<Sentences sentences={entry.sentences} language={entry.language} term={entry.written} aiLabelOf={(mark) => aiLabel(mark, providerNames)}>
					{#snippet actions(sentence: Sentence, id: string)}
						<ExampleActions describedBy={id} onremove={(reason) => removeAiSentence(sentence, reason)} />
					{/snippet}
					{#snippet ownActions(sentence: Sentence, id: string)}
						<Button variant="plain" aria-describedby={id} onclick={() => void makeReadCard(sentence)}>{t('entry.sentences.readCard')}</Button>
						<Button variant="plain" aria-describedby={id} onclick={() => void removeOwn(sentence)}>{t('entry.sentences.remove')}</Button>
					{/snippet}
					{#snippet ownTranslation(sentence: Sentence)}
						<TranslationEditor entryId={sentence.entryId} {sentence} onsaved={translated} />
					{/snippet}
				</Sentences>
				{#if readNote}<p class="read-note" role="status">{readNote}</p>{/if}
				{#if exampleError}<p class="example-error" role="alert">{exampleError}</p>{/if}
				{#key entry.id}<AiExamples entry={entry} onkept={addSentence} />{/key}
				{#key entry.id}<EntryCorrections {entry} />{/key}
				{#key entry.id}<CharacterOrigin entryId={entry.id} written={entry.written} language={entry.language} />{/key}
				{#key entry.id}<WordMap
						entryId={entry.id}
						{entry}
						{confusions}
						hant={chineseScript(session.workspaces.current?.language ?? entry.language) === 'Hant'}
					/>{/key}
				{#if related.length > 0}
					<section class="section related" aria-labelledby="related-heading">
						<SectionHeading id="related-heading" text={t('entry.page.related')} />
						<p class="related-row">
							{#each related as word, i (word)}
								{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}
								<a href={`/search?q=${encodeURIComponent(word)}`} lang={studyLang(entry.language)}>{word}</a>
							{/each}
						</p>
					</section>
				{/if}
			</div>
			<aside class="side">
				{#if entry.characters && entry.characters.length > 0}
					<section class="section chars-of-word" aria-labelledby="chars-of-word-heading">
						<SectionHeading id="chars-of-word-heading" text={t('entry.page.characters')} />
						<ul class="char-list">
							{#each entry.characters as c (c.id)}
								<li>
									<a class="char" href={`/entry/${c.id}`}>
										<span class="glyph" lang={studyLang(entry.language)}>{c.written}</span>
										<span class="char-meta">
											{#if c.reading && roman.shows(c.reading.type)}<span class="reading" lang={readingLang(c.reading.type, entry.language)}>{c.reading.value}</span>{/if}
											{#if c.gloss}<span class="gloss" lang={glossLang(undefined)}>{c.gloss}</span>{/if}
											{#if characterMeta(c)}<small>{characterMeta(c)}</small>{/if}
										</span>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}
				{#if confusions.length > 0}
					<section class="section" aria-labelledby="confused-heading">
						<SectionHeading id="confused-heading" text={t('entry.page.confusedWith')} />
						<ul class="plain-list confused">
							{#each confusions as c (c.char)}
								<li>
									{#if confusions.length > 1 || c.char !== entry.written}<span lang={studyLang(entry.language)}>{c.char}</span><span class="sep" aria-hidden="true">→</span>{/if}
									{#each c.others as other, i (other)}
										{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}
										<a href={`/search?q=${encodeURIComponent(other)}`} lang={studyLang(entry.language)}>{other}</a>
									{/each}
								</li>
							{/each}
						</ul>
					</section>
				{/if}
				{#if entry.kind === 'character' && tree.length > 0}
					<section class="section" aria-labelledby="parts-heading">
						<SectionHeading id="parts-heading" text={t('entry.parts.title')} />
						<PartsTree root={entry.written} label={t('entry.parts.label', { char: entry.written })} parts={tree} lang={studyLang(entry.language)} />
					</section>
				{/if}
				{#if wordsWith.length > 0}
					<section class="section" aria-labelledby="words-with-heading">
						<SectionHeading id="words-with-heading" text={t('entry.wordsWith.title')} />
						<ul class="words-with" aria-label={t('entry.wordsWith.label', { char: entry.written })}>
							{#each wordsWith as hit (hit.id)}
								{@const reading = roman.shown(hit.readings)[0]}
								<li>
									<WordRow
										word={hit.written}
										lang={studyLang(hit.language)}
										href={`/entry/${hit.id}`}
										reading={reading?.value}
										readingLang={reading ? readingLang(reading.type, hit.language) : undefined}
										gloss={firstGloss(hit, hiddenDictionaries(session.workspaces.current))}
									/>
								</li>
							{/each}
						</ul>
					</section>
				{/if}
				{#if strokeChar !== null && entry.kind !== 'character'}
					<Anatomy char={strokeChar} language={entry.language} radical={entry.kind === 'character' ? radicalWritten : ''} />
				{/if}
				{#if profileOf(entry.language).strokes && strokeChar !== null}
					<section class="section" aria-labelledby="stroke-heading">
						<SectionHeading id="stroke-heading" text={t('entry.page.strokeOrder')} />
						{#if entry.kind === 'word' && entry.characters && entry.characters.length > 1}
							<p class="pick">
								{#each entry.characters as c (c.id)}
									<button
									type="button"
									class="pick-char"
									aria-pressed={strokeChar === c.written}
									aria-label={t('entry.strokes.pick', { char: c.written })}
									onclick={() => (chosenChar = c.written)}
									lang={studyLang(entry.language)}>{c.written}</button>
								{/each}
							</p>
						{/if}
						<StrokePlayer char={strokeChar} lang={entry.language} />
					</section>
				{/if}
				{#if !editing && session.workspaces.current}
					{#key `${session.workspaces.current.id}:${entry.id}:${noteVersion}`}
						<EntryNote workspaceId={session.workspaces.current.id} entryId={entry.id} />
					{/key}
					{#if session.permissions.can('shareNotes')}
						{#key `${session.workspaces.current.id}:${entry.id}`}
							<SharedNotes
								entryId={entry.id}
								entryLanguage={entry.language}
								workspaceId={session.workspaces.current.id}
								oncopied={() => noteVersion++}
							/>
						{/key}
					{/if}
				{/if}
				{#if entry.radicalId !== null}
					<section class="section" aria-labelledby="radical-heading">
						<SectionHeading id="radical-heading" text={t('entry.page.radical')} />
						<p>
							<a href={`/entry/${entry.radicalId}`}>{radicalWritten || t('entry.page.radicalFallback', { number: `#${entry.radicalId}` })}</a>
							{#if lookupLinks.withRadical}· <a href={lookupLinks.withRadical}>{t('entry.page.withRadical')}</a>{/if}
						</p>
					</section>
				{/if}
				{#if chars.length > 0}
					<section class="section" aria-labelledby="chars-heading">
						<SectionHeading id="chars-heading" text={t('entry.page.underRadical')} />
						{#if lookupLinks.browse}<p class="browse"><a href={lookupLinks.browse}>{t('entry.page.browseStrokes')}</a></p>{/if}
						<ul class="plain-list">
							{#each chars as char (char.id)}
								{@const charReading = roman.shown(char.readings)[0]}
								<li><a href={`/entry/${char.id}`} lang={studyLang(entry.language)}>{char.written}</a>
									{#if charReading}<span class="reading"><ReadingText type={charReading.type} value={charReading.value} language={entry.language} /></span>{/if}
								</li>
							{/each}
						</ul>
					</section>
				{/if}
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

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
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

	.read-note {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.main,
	.side {
		min-width: 0;
		display: grid;
		gap: var(--space-4);
		align-content: start;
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

	.plain-list,
	.char-list {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: var(--space-1);
	}

	.plain-list li {
		display: flex;
		align-items: baseline;
		gap: var(--space-1);
	}

	.plain-list.confused li {
		flex-wrap: wrap;
		font-size: 1.5rem;
	}

	.plain-list a,
	.char-list a,
	.related-row a,
	.section > p a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.char-list a.char {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		box-shadow: none;
	}

	.char-list .glyph {
		font-size: 2rem;
		line-height: 1;
	}

	.char-meta {
		display: grid;
		gap: 2px;
		font-size: var(--font-size-label);
	}

	.char-meta .reading {
		color: var(--reading-accent);
		font-weight: var(--weight-medium);
	}

	.char-meta small {
		color: var(--readable-muted);
	}

	.related-row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		font-size: 1.0625rem;
	}

	.sep {
		color: var(--readable-muted);
	}

	.pick {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin: 0 0 var(--space-2);
	}

	.pick-char {
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		font-size: 1.125rem;
		padding: var(--space-1) var(--space-2);
		cursor: pointer;
	}

	.pick-char[aria-pressed='true'] {
		background: var(--selected-wash);
		border-color: var(--accent);
	}
</style>
