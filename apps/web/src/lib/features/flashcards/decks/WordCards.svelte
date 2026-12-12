<script lang="ts">
	// One word's cards in one deck (#360, CardEdit board), opened from a word row of the deck page: the word large with
	// its reading and the deck, MAKE THESE CARDS (the deck's card kinds as checkboxes over the existing skip, unskip
	// and remove commands; a kind the deck makes later is checked until switched off), the word's own Read the sentence
	// cards, a link to the word's page (its reading and meaning are edited there) and Delete — this word's cards in
	// this deck — at the bottom with a confirm sheet. Resetting progress stays in the card browser.
	import { withStudy } from '#lib/studycore/data.ts';
	import { readingBeside } from '#lib/entry/displayForm.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { onDestroy, untrack } from 'svelte';
	import { loadEntryBases } from '#lib/api/entryBases.ts';
	import type { EntryBase } from '#lib/api/types.ts';
	import { enabledKinds } from '#lib/studycore/deckSettings.ts';
	import { OPT_IN_KINDS, GENERAL_DECK_ID, type StudyCardKind } from '#lib/studycore/types.ts';
	import { studyLang, wordReadingLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { useSession } from '#lib/context/context.ts';
	import {
		Button,
		CheckGrid,
		ConfirmSheet,
		PageHead,
		Row,
		SectionHeading,
		Skeleton,
		StateNote
	} from '#lib/ui/index.ts';
	import {
		deleteCards,
		dropSiblingCards,
		moveCards,
		restoreCards,
		skipKind,
		suspendCards,
		unskipKind,
		unsuspendCards
	} from '../commands/cards';
	import { flashcardsHref } from '../route';
	import { createCardActions, type CardActionsState } from './cardActions';
	import { createDecksData } from './decksData.svelte';
	import { deckRows, type DeckRow } from './deckRows';

	let { deckId, entryId }: { deckId: string; entryId: number } = $props();

	const session = useSession();
	const roman = useRomanisation();
	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});
	const data = $derived(store.data);
	const language = $derived(session.workspaces.current?.language ?? '');

	let base = $state.raw<EntryBase | null>(null);
	$effect(() => {
		const id = entryId;
		void loadEntryBases(session.caches.entryBases, [id]).then(
			(map) => (base = map.get(id) ?? null),
			() => undefined
		);
	});

	const deckName = $derived(
		deckId === GENERAL_DECK_ID
			? t('flashcards.deck.general')
			: (data?.decks.find((d) => d.id === deckId)?.name ?? null)
	);
	const row = $derived.by((): DeckRow | null => {
		if (data === null) return null;
		const cards = data.cards.filter((card) => card.entryId === entryId);
		return deckRows(cards, deckId, data.index, base === null ? new Map() : new Map([[entryId, base]]))[0] ?? null;
	});
	const enabled = $derived(data === null ? new Set<StudyCardKind>() : enabledKinds(data.deckSettings, [deckId]));

	const KIND_KEYS: Record<StudyCardKind, MessageKey> = {
		vocab: 'study.cardType.vocab',
		sentence: 'study.cardType.sentence',
		writing: 'study.cardType.writing',
		tone: 'study.cardType.tone',
		reverse: 'study.cardType.reverse',
		cloze: 'study.cardType.cloze',
		read: 'study.cardType.read',
		listening: 'study.cardType.listening',
		dictation: 'study.cardType.dictation',
		speaking: 'study.cardType.speaking'
	};

	const siblingIds = (r: DeckRow, k: StudyCardKind): string[] =>
		r.siblings.filter((card) => card.kind === k).map((card) => card.id);
	// The kinds shown: the deck's opt-in kinds and any kind the word already has a card of (Read the sentence apart).
	const kinds = $derived.by((): StudyCardKind[] => {
		const r = row;
		if (r === null) return [];
		return OPT_IN_KINDS.filter((k) => enabled.has(k) || siblingIds(r, k).length > 0 || r.skipped.includes(k));
	});
	const on = $derived(row === null ? [] : kinds.filter((k) => !row.skipped.includes(k)));
	const readIds = $derived(row === null ? [] : siblingIds(row, 'read'));

	const actions = createCardActions({
		deleteCards: withStudy(session.study, deleteCards),
		moveCards: withStudy(session.study, moveCards),
		restoreCards: withStudy(session.study, restoreCards),
		dropSiblingCards: withStudy(session.study, dropSiblingCards),
		skipKind: withStudy(session.study, skipKind),
		unskipKind: withStudy(session.study, unskipKind),
		suspendCards: withStudy(session.study, suspendCards),
		unsuspendCards: withStudy(session.study, unsuspendCards),
		onchanged: () =>
			store.load(
				untrack(() => workspaceId),
				true
			)
	});
	let controller = $state<CardActionsState>({ busy: false, error: '', undo: null });
	const unsubscribe = actions.state.subscribe((next) => (controller = next));
	onDestroy(() => {
		unsubscribe();
		actions.destroy();
	});

	/** A kind switched on is unskipped; switched off, its cards go (or, with none yet, it is skipped). */
	async function changeKinds(values: string[]): Promise<void> {
		const r = row;
		const ws = data?.workspaceId ?? null;
		if (r === null || ws === null) return;
		for (const k of kinds) {
			const wasOn = on.includes(k);
			const nowOn = values.includes(k);
			if (wasOn === nowOn) continue;
			if (nowOn) await actions.unskip(ws, entryId, k);
			else if (siblingIds(r, k).length > 0) await actions.dropKind(ws, siblingIds(r, k));
			else if (r.vocab !== null) await actions.skip(ws, entryId, k);
		}
	}

	let deleting = $state(false);
	async function removeWord(): Promise<void> {
		const r = row;
		const ws = data?.workspaceId ?? null;
		if (r === null || ws === null) return;
		const ids = r.vocab !== null ? [r.vocab.id, ...r.siblings.map((c) => c.id)] : r.siblings.map((c) => c.id);
		await actions.remove(ws, ids);
		deleting = false;
		await goto(flashcardsHref({ view: 'deck', deckId }));
	}

	const reading = $derived(
		row === null ? '' : roman.text(readingBeside(row.written, base?.readings ?? []), language)
	);
</script>

<PageHead title={t('flashcards.word.title')} back={flashcardsHref({ view: 'deck', deckId })} />

{#if store.status === 'loading'}
	<Skeleton count={4} />
{:else if store.status === 'no-workspace'}
	<StateNote kind="no-workspace" text={t('flashcards.deck.noWorkspace')} />
{:else if store.status === 'error'}
	<StateNote
		kind="error"
		text={store.error}
		action={{ label: t('flashcards.deck.tryAgain'), onclick: () => void store.load(workspaceId, true) }}
	/>
{:else if row === null || deckName === null}
	<StateNote
		kind="not-found"
		text={t('flashcards.word.gone')}
		action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }}
	/>
{:else}
	<div class="word-head">
		<span class="word" lang={studyLang(language)}>{row.written}</span>
		<span class="where">{t('flashcards.word.inDeck', { deck: deckName })}</span>
	</div>
	{#if reading}<p class="reading" lang={wordReadingLang(language)}>{reading}</p>{/if}

	<section aria-labelledby="word-cards-make">
		<SectionHeading id="word-cards-make" text={t('flashcards.word.make')} />
		{#if kinds.length > 0}
			<CheckGrid
				label={t('flashcards.word.make')}
				values={on}
				options={kinds.map((k) => ({ value: k, label: t(KIND_KEYS[k]), disabled: controller.busy }))}
				onchange={(v) => void changeKinds(v)}
			/>
		{:else}
			<p class="quiet">{t('flashcards.deck.optInHint')}</p>
		{/if}
		{#if readIds.length > 0}
			<!-- Read the sentence (#184): the learner's own cards of this word's sentences. -->
			<p class="read">
				<span>{t('flashcards.deck.readCards', { count: readIds.length })}</span>
				<Button
					variant="plain"
					disabled={controller.busy}
					aria-label={t('flashcards.deck.removeNamed', { kind: t('study.cardType.read') })}
					onclick={() => data && void actions.remove(data.workspaceId, readIds)}
				>
					{t('flashcards.deck.remove')}
				</Button>
			</p>
		{/if}
	</section>

	<Row href={`/entry/${entryId}`} label={t('flashcards.word.editEntry')} />
	{#if controller.error}<p class="error" role="alert">{controller.error}</p>{/if}

	<div class="bottom">
		<Button variant="plain" tone="danger" onclick={() => (deleting = true)}>{t('common.action.delete')}</Button>
	</div>
	<ConfirmSheet
		bind:open={deleting}
		title={t('flashcards.word.deleteQuestion', { word: row.written, deck: deckName })}
		text={t('flashcards.word.deleteText')}
		confirmLabel={t('common.action.delete')}
		busy={controller.busy}
		onconfirm={() => void removeWord()}
	/>
{/if}

<style>
	.word-head {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-3);
	}
	.word {
		font-size: var(--font-size-xxl);
		font-weight: var(--weight-heavy);
	}
	.where,
	.quiet {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.reading {
		margin: var(--space-1) 0 var(--space-4);
		font-size: var(--font-size-m);
	}
	.read {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}
	.bottom {
		display: flex;
		justify-content: flex-end;
		margin-top: var(--space-6);
	}
</style>
