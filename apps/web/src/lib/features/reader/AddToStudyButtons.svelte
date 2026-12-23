<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { tick } from 'svelte';
	import { addSentence, getEntry } from '#lib/api/entries.ts';
	import type { LookupResult } from '#lib/api/types.ts';
	import { addCard } from '#lib/features/flashcards/commands/cards.ts';
	import { setKnownMark } from '#lib/studycore/commands/keyed.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { getStudyData, hasCard, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { PROMPT_MIN_COUNT } from '#lib/lookups/lookups.ts';
	import type { Deck } from '#lib/studycore/types.ts';
	import { popupWritten } from './browse';
	import { Icon, IconTile, Menu, MenuItem } from '#lib/ui/index.ts';
	import { bookSentence, resolveBookSentence } from './sentence';
	import { autoSaveApplies, saveBookSentence, type SaveDeps, type SaveOutcome } from './savedSentences';
	import { useSession } from '#lib/context/context.ts';
	import type { BookPlace } from './useLookup.svelte';
	import type { SentenceSourceRequest } from '#lib/api/types.ts';
	import { useClipMaker } from './video/clipContext';
	const session = useSession();
	// On the video page (#554 stage 3), a card made with the line's sentence asks the page to keep the line's clip.
	const wantClip = useClipMaker();

	// The study actions of one popup entry (design §9 "Reader", #102): the
	// primary "Add to deck" adds a vocab card to General in one click; with
	// custom decks, "Choose a deck" (lib/ui Menu) picks another. A word
	// added from the book also saves the sentence it was found in (when
	// `paragraph` is known: the root popup) as its example sentence.
	// "I know this" (#68) toggles the manual known mark (no card); with word
	// highlighting on, `stateLine` says how well the word is known. A word
	// already in study offers "Save this sentence" (#279): the book sentence
	// becomes another Word Salad card; with the workspace's automatic mode
	// on, the root popup's first result does that by itself. "Reading card"
	// (#184) makes it a Read the sentence card instead (sentence -> meaning).
	let {
		result,
		workspaceId,
		paragraph,
		place = null,
		hold,
		stateLine = null,
		first = false,
		autoSave = true
	}: {
		result: LookupResult;
		/** The workspace the card goes to: the book's. */
		workspaceId: number;
		/** The paragraph the result's offsets refer to; null in nested popups. */
		paragraph: string | null;
		/** Where `paragraph` is in a library book: the saved sentence keeps it with the word's range (#280). */
		place?: BookPlace | null;
		/** Pins the popup while the deck menu is open. */
		hold: (on: boolean) => void;
		/** "New word", "Learning", "Known — …"; null hides the line. */
		stateLine?: string | null;
		/** The first result of the popup (the one a lookup records). */
		first?: boolean;
		/** Whether the workspace's automatic sentence saving may run here; the browser add-on's frame says false (#58). */
		autoSave?: boolean;
	} = $props();

	// null: not known yet (toggle disabled).
	let marked = $state<boolean | null>(null);
	let marking = $state(false);
	let markError = $state('');

	// null: not known yet (buttons disabled). A failed check frees the
	// buttons: a click then reports the real error.
	let inStudy = $state<boolean | null>(null);
	let decks = $state<Deck[]>([]);
	let busy = $state(false);
	let menuOpen = $state(false);
	let note = $state('');
	let error = $state('');
	let root = $state<HTMLElement | null>(null);
	let pill = $state<HTMLElement | undefined>(undefined);
	let addButton = $state<HTMLElement | undefined>(undefined);

	const term = $derived(result.term);
	// The lookup history's hint (#72): the root popup's first result, looked
	// up often, with no card and no "I know this" mark. The count comes from
	// the recorder's memory (0 while recording is off); no request per popup.
	const lookedUp = $derived(
		first && paragraph !== null ? session.lookups.recorder.countOf(workspaceId, result.entryId) : 0
	);
	const showLookedUp = $derived(lookedUp >= PROMPT_MIN_COUNT && inStudy === false && marked === false);
	const disabled = $derived(busy || inStudy !== false);

	// The book sentence of this result (#279); '' hides Save this sentence.
	const sentenceText = $derived(
		paragraph && result.kind !== 'character' ? bookSentence(paragraph, result.start, result.end) : ''
	);
	// Where the sentence was read (#280): the book, chapter, paragraph and the word's range.
	const source = $derived<SentenceSourceRequest | undefined>(
		place ? { ...place, start: result.start, end: result.end } : undefined
	);
	let savingSentence = $state(false);
	// The sentence was saved (or found saved) in this popup: the button goes.
	let sentenceDone = $state(false);
	let sentenceNote = $state('');
	let sentenceError = $state('');
	// Save this sentence is offered for a word in study with its book sentence, until it is saved (#279); adding a
	// word saves its sentence already.
	const sentenceOffered = $derived(inStudy === true && !!sentenceText && !sentenceDone);
	// Read the sentence (#184): the same sentence as a card of its own kind.
	let savingRead = $state(false);
	let readDone = $state(false);

	const saveDeps: SaveDeps = {
		cards: async (ws) => (await getStudyData(session.study, ws)).cards,
		getEntry,
		addSentence,
		addCard: (ws, entryId, opts) => addCard(session.study, ws, entryId, opts)
	};

	function outcomeNote(out: SaveOutcome, auto: boolean): string {
		switch (out.outcome) {
			case 'saved':
				return t(auto ? 'reader.study.sentenceAutoSaved' : 'reader.study.sentenceSaved');
			case 'savedNoCard':
				return t('reader.study.sentenceSavedNoCard');
			case 'already':
				return auto ? '' : t('reader.study.sentenceAlready');
			case 'none':
				return '';
		}
	}

	/** A card was made with the sentence of a video line: the video page keeps that line's clip on this device. */
	function clipLine(): void {
		if (place && place.time !== undefined) wantClip?.(place);
	}

	/** Saves the book sentence as a Read the sentence card (#184). */
	async function saveReadCard(): Promise<void> {
		if (savingRead || readDone || !sentenceText) return;
		const hadFocus = !!root?.contains(document.activeElement);
		savingRead = true;
		sentenceError = '';
		try {
			const out = await saveBookSentence(saveDeps, {
				workspaceId,
				entryId: result.entryId,
				entryKind: result.kind,
				text: sentenceText,
				source,
				kind: 'read'
			});
			if (out.outcome !== 'none') {
				readDone = true;
				clipLine();
			}
			sentenceNote =
				out.outcome === 'saved'
					? t('reader.study.readSaved')
					: out.outcome === 'already'
						? t('reader.study.readAlready')
						: out.outcome === 'savedNoCard'
							? t('reader.study.readSavedNoCard')
							: '';
		} catch {
			sentenceError = t('reader.study.saveSentenceFailed');
		} finally {
			savingRead = false;
			if (hadFocus) await restoreFocus();
		}
	}

	/** Saves the book sentence; `auto` (the automatic mode) reports no error. */
	async function saveSentence(auto: boolean): Promise<void> {
		if (savingSentence || sentenceDone || !sentenceText) return;
		const hadFocus = !auto && !!root?.contains(document.activeElement);
		savingSentence = true;
		sentenceError = '';
		const entryId = result.entryId;
		try {
			const out = await saveBookSentence(saveDeps, {
				workspaceId,
				entryId,
				entryKind: result.kind,
				text: sentenceText,
				source
			});
			if (out.outcome !== 'none') {
				sentenceDone = true;
				if (out.outcome !== 'already') session.eligibility.forget(entryId);
				clipLine();
			}
			sentenceNote = outcomeNote(out, auto);
		} catch {
			if (!auto) sentenceError = t('reader.study.saveSentenceFailed');
		} finally {
			savingSentence = false;
			if (hadFocus) await restoreFocus();
		}
	}

	/** The decks in the order they were made (the menu's order). */
	function byAge(list: readonly Deck[]): Deck[] {
		return [...list].sort((a, b) => a.createdAt.localeCompare(b.createdAt) || a.id.localeCompare(b.id));
	}

	$effect(() => {
		const entryId = result.entryId;
		const ws = workspaceId;
		let stale = false;
		inStudy = null;
		marked = null;
		sentenceDone = false;
		readDone = false;
		sentenceNote = '';
		sentenceError = '';
		getStudyData(session.study, ws).then(
			(data) => {
				if (stale) return;
				marked = (data.known ?? []).includes(entryId);
				decks = byAge(data.decks);
				inStudy = hasCard(data.cards, entryId);
				const settings = session.workspaces.list.find((w) => w.id === ws)?.settings ?? null;
				const auto = autoSaveApplies({
					settings,
					first,
					paragraph: paragraph !== null,
					entryKind: result.kind,
					inStudyAtOpen: inStudy
				});
				if (auto && autoSave) void saveSentence(true);
			},
			() => {
				if (stale) return;
				decks = [];
				inStudy = false;
				marked = false;
			}
		);
		return () => {
			stale = true;
		};
	});

	// The study rows can arrive after the first read: the cache serves what it holds and a follow-up round brings rows
	// written in the last second (a course lesson's deck and card just before the Reader opened). Without this the
	// popup kept the first read's deck list, offered General alone and added the word there.
	$effect(() => {
		const entryId = result.entryId;
		const ws = workspaceId;
		let stale = false;
		const off = onStudyChange(session.study, (changed) => {
			if (!touches(changed, ws)) return;
			getStudyData(session.study, ws).then(
				(data) => {
					if (stale) return;
					decks = byAge(data.decks);
					if (!busy) {
						inStudy = hasCard(data.cards, entryId);
						// The menu goes with the Deck button: closed, so it no longer pins the popup.
						if (inStudy) menuOpen = false;
					}
					if (!marking) marked = (data.known ?? []).includes(entryId);
				},
				() => {}
			);
		});
		return () => {
			stale = true;
			off();
		};
	});

	// The open deck menu pins the popup (no grace hide while the pointer is
	// outside it). The Menu takes Escape before the popup does.
	$effect(() => {
		if (!menuOpen) return;
		hold(true);
		return () => hold(false);
	});

	async function add(deckId: string): Promise<void> {
		// A second click while adding, or on a word already studied, is a
		// no-op; addCard itself dedupes too.
		if (disabled) return;
		// Keyboard users keep their place: focus inside these buttons (or
		// dropped to the page when the menu item they chose disappears)
		// moves to the Deck action (now "in study"), or back to it after a failure.
		const hadFocus = !!root?.contains(document.activeElement);
		busy = true;
		note = '';
		error = '';
		const entryId = result.entryId;
		const ws = workspaceId;
		try {
			try {
				if (hasCard((await getStudyData(session.study, ws)).cards, entryId)) {
					inStudy = true;
					return;
				}
			} catch {
				// addCard reads again and reports a real failure.
			}
			let sentenceId: number | undefined;
			const isCharacter = result.kind === 'character';
			const text = paragraph && !isCharacter ? bookSentence(paragraph, result.start, result.end) : '';
			if (text) {
				const saved = await resolveBookSentence({ getEntry, addSentence }, entryId, text, source);
				// The word may make a Word Salad or cloze card now (#288).
				session.eligibility.forget(entryId);
				sentenceId = saved.sentenceId;
				if (saved.failed) note = t('reader.study.noSentence');
			}
			await addCard(session.study, ws, entryId, {
				written: popupWritten(result),
				...(isCharacter ? { entryKind: 'character' as const } : { sentenceId }),
				deckIds: [deckId]
			});
			inStudy = true;
			if (sentenceId !== undefined) clipLine();
			if (!note) note = t('reader.study.added');
		} catch {
			note = '';
			error = t('reader.study.addFailed');
		} finally {
			busy = false;
			if (hadFocus) await restoreFocus();
		}
	}

	async function toggleKnown(): Promise<void> {
		if (marking || marked === null) return;
		const next = !marked;
		marking = true;
		markError = '';
		marked = next;
		try {
			await setKnownMark(session.study, workspaceId, result.entryId, next);
		} catch {
			marked = !next;
			markError = t('reader.study.markFailed');
		} finally {
			marking = false;
		}
	}

	async function restoreFocus(): Promise<void> {
		await tick();
		const active = document.activeElement;
		const lost = !active || active === document.body || !active.isConnected;
		if (lost || !root?.contains(active) || (active as HTMLButtonElement).disabled) {
			(inStudy ? pill : addButton)?.focus();
		}
	}

	// Keeps a text selection (selection popups) when a button is pressed.
	function keepSelection(e: MouseEvent): void {
		if (e.target instanceof Element && e.target.closest('button')) e.preventDefault();
	}
</script>

<!-- The popup's actions (Reader board): a toolbar of three icon actions — Deck, Sentence, Entry — that keep their
     places for every word (a disabled one says why it is off by being dimmed), then the quiet text actions. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="study" bind:this={root} onmousedown={keepSelection}>
	<div class="actions" role="toolbar" aria-label={t('reader.study.actions')}>
		{#if inStudy}
			<IconTile
				bind:element={pill}
				label={t('reader.study.deckShort')}
				name={t('reader.study.inStudyNamed', { term })}
				icon="deck"
				size="small"
				tone="muted"
				aria-disabled="true"
				onclick={() => {}}
			/>
		{:else if decks.length > 0 && !disabled}
			<Menu
				label={t('reader.study.addNamed', { term })}
				menuLabel={t('reader.study.decks')}
				align="start"
				direction="up"
				triggerClass="deck-trigger"
				bind:open={menuOpen}
			>
				{#snippet trigger()}<Icon name="deck" size={24} /><span class="short">
						{t('reader.study.deckShort')}
					</span>{/snippet}
				<MenuItem onselect={() => void add(GENERAL_DECK_ID)}>{t('reader.study.general')}</MenuItem>
				{#each decks as deck (deck.id)}
					<MenuItem onselect={() => void add(deck.id)}>{deck.name}</MenuItem>
				{/each}
			</Menu>
		{:else}
			<IconTile
				bind:element={addButton}
				label={t('reader.study.deckShort')}
				name={t('reader.study.addNamed', { term })}
				icon="deck"
				size="small"
				{disabled}
				aria-busy={busy || inStudy === null}
				onclick={() => void add(GENERAL_DECK_ID)}
			/>
		{/if}
		<IconTile
			label={t('reader.study.sentenceShort')}
			name={t('reader.study.saveSentenceNamed', { term })}
			icon="sentence"
			size="small"
			tone={sentenceDone ? 'muted' : 'accent'}
			disabled={!sentenceOffered || savingSentence}
			onclick={() => void saveSentence(false)}
		/>
		<IconTile
			label={t('reader.entry.entryShort')}
			name={t('reader.entry.openNamed', { term })}
			icon="entry"
			size="small"
			href={`/entry/${Number(result.entryId)}`}
		/>
	</div>
	<div class="quiet">
		<button
			type="button"
			class="quiet-action"
			aria-pressed={marked === true}
			disabled={marking || marked === null}
			onclick={() => void toggleKnown()}
		>
			{#if marked}<Icon name="check" size="s" />{/if}{t('reader.study.know')}
		</button>
		{#if inStudy && sentenceText && !readDone}
			<button
				type="button"
				class="quiet-action"
				aria-label={t('reader.study.readCardNamed', { term })}
				aria-disabled={savingRead}
				aria-busy={savingRead}
				onclick={() => void saveReadCard()}
			>
				{t('reader.study.readCard')}
			</button>
		{/if}
	</div>
	{#if stateLine}<p class="state">{stateLine}</p>{/if}
	{#if showLookedUp}<p class="state looked-up">{t('reader.study.lookedUp', { count: lookedUp })}</p>{/if}
	{#if note}<p class="note" role="status">{note}</p>{/if}
	{#if sentenceNote}<p class="note" role="status">{sentenceNote}</p>{/if}
	{#if sentenceError}<p class="error" role="alert">{sentenceError}</p>{/if}
	{#if markError}<p class="error" role="alert">{markError}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
	.study {
		display: grid;
		gap: var(--space-1);
	}

	/* The three actions (Reader board): spread over the width on a hairline. */
	.actions {
		display: flex;
		justify-content: space-around;
		align-items: flex-start;
		padding-top: var(--space-2);
		border-top: 1px solid var(--hair);
	}
	.actions :global(.icon-tile.small) {
		min-width: 4rem;
	}
	.actions :global(.deck-trigger) {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: calc(var(--space-1) / 2);
		min-width: 4rem;
		min-height: var(--control-primary);
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--accent);
		font: inherit;
		cursor: pointer;
	}
	.actions :global(.deck-trigger:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.short {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}

	.quiet {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-4);
	}
	/* Quiet actions are accent text (design §5). */
	.quiet-action {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--hit);
		padding: 0 var(--space-1);
		border: 0;
		background: transparent;
		color: var(--reading-accent);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		cursor: pointer;
	}
	.quiet-action:disabled {
		color: var(--readable-muted);
		cursor: default;
	}
	.quiet-action:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}

	.state,
	.note,
	.error {
		margin: 0;
		font-size: var(--font-size-xs);
	}

	.state,
	.note {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
