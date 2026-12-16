<script lang="ts">
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import type { Component } from 'svelte';
	import { untrack } from 'svelte';
	import DeckCardTypes from '#lib/features/flashcards/decks/DeckCardTypes.svelte';
	import { deleteDeck, renameDeck, saveDeckNewOrder } from '../commands/decks';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { getFrequencyPacks } from '#lib/api/frequency.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import type { FrequencyPack, Scheme } from '#lib/api/types.ts';
	import { decodeOrder, deckOrderControl } from '../session/newOrderView';
	import { flashcardsHref } from '../route';
	import {
		Button,
		ConfirmSheet,
		Field,
		PageHead,
		Row,
		SectionHeading,
		Select,
		Skeleton,
		StateNote
	} from '#lib/ui/index.ts';
	import PublishDeckDialog from '../shared/PublishDeckDialog.svelte';
	import { deleteDeckText } from './deleteText';
	import { createDecksData } from './decksData.svelte';
	import { deckLimitsEditor, type DeckLimitsEditorProps } from './DeckLimitsSlot';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// `limitsEditor` is 4b's per-deck limits control (DeckLimitsSlot.ts); a test passes a stub.
	let {
		deckId,
		limitsEditor = deckLimitsEditor
	}: { deckId: string; limitsEditor?: Component<DeckLimitsEditorProps> | null } = $props();

	const store = createDecksData(session);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	$effect(() => {
		void store.load(workspaceId);
	});

	const data = $derived(store.data);
	const isGeneral = $derived(deckId === GENERAL_DECK_ID);
	const deck = $derived(
		data === null
			? null
			: isGeneral
				? { id: GENERAL_DECK_ID, name: 'General', createdAt: '' }
				: (data.decks.find((d) => d.id === deckId) ?? null)
	);

	let name = $state('');
	let nameSeed = '';
	// Start the field from the stored name once per deck; later reloads keep what is typed.
	$effect(() => {
		const stored = deck?.name ?? '';
		if (untrack(() => nameSeed) !== `${deckId}:${stored}`) {
			nameSeed = `${deckId}:${stored}`;
			name = stored;
		}
	});

	// The order of new cards (#75): offered from the installed packs and schemes.
	// Until both lists are in, the select is disabled on the stored order.
	let packs = $state.raw<FrequencyPack[] | null>(null);
	let schemes = $state.raw<Scheme[] | null>(null);
	let listsFailed = $state(false);
	$effect(() => {
		getFrequencyPacks()
			.then((list) => (packs = Array.isArray(list) ? list : []))
			.catch(() => (listsFailed = true));
		getSchemes(session.caches.schemeList)
			.then((list) => (schemes = Array.isArray(list) ? list : []))
			.catch(() => (listsFailed = true));
	});
	const language = $derived(session.workspaces.current?.language ?? '');
	const orderControl = $derived(
		deckOrderControl({
			stored: data?.deckSettings[deckId]?.newOrder ?? null,
			env: packs === null || schemes === null ? null : { language, packs, schemes },
			failed: listsFailed
		})
	);

	async function saveOrder(value: string): Promise<void> {
		message = '';
		error = '';
		const order = decodeOrder(value);
		const ws = data?.workspaceId;
		if (ws === undefined) return;
		busy = true;
		try {
			await saveDeckNewOrder(
				session.study,
				ws,
				deckId,
				order === 'deck' || order === 'random' ? { by: 'added' } : order
			);
			message = t('flashcards.settings.saved');
			await store.load(workspaceId, true);
		} catch (err) {
			error = errorText(err, t('flashcards.settings.orderFailed'));
		} finally {
			busy = false;
		}
	}

	let message = $state('');
	let error = $state('');
	let busy = $state(false);
	let confirming = $state(false);
	// Sharing (#142): a deck of the learner's own, when their groups allow publishing.
	let publishing = $state(false);
	const canPublish = $derived(!isGeneral && session.permissions.can('publishDecks'));

	async function rename(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		message = '';
		error = '';
		const next = name.trim();
		if (next === '') {
			error = t('flashcards.list.nameMissing');
			return;
		}
		const ws = data?.workspaceId;
		if (ws === undefined) return;
		busy = true;
		try {
			await renameDeck(session.study, ws, deckId, next);
			message = t('flashcards.settings.renamed');
			await store.load(workspaceId, true);
		} catch (err) {
			error = errorText(err, t('flashcards.settings.renameFailed'));
		} finally {
			busy = false;
		}
	}

	async function remove(): Promise<void> {
		message = '';
		error = '';
		const ws = data?.workspaceId;
		if (ws === undefined) return;
		busy = true;
		try {
			await deleteDeck(session.study, ws, deckId);
			await goto(flashcardsHref({ view: 'list' }));
		} catch (err) {
			error = errorText(err, t('flashcards.settings.deleteFailed'));
			confirming = false;
		} finally {
			busy = false;
		}
	}
</script>

<div>
	{#if store.status === 'loading'}
		<PageHead title={t('flashcards.settings.generalTitle')} back={flashcardsHref({ view: 'deck', deckId })} />
		<Skeleton count={6} />
	{:else if store.status === 'no-workspace'}
		<StateNote kind="no-workspace" level={1} text={t('flashcards.deck.noWorkspace')} />
	{:else if store.status === 'error'}
		<StateNote
			kind="error"
			level={1}
			text={store.error}
			action={{ label: t('flashcards.deck.tryAgain'), onclick: () => void store.load(workspaceId, true) }}
		/>
	{:else if deck === null || data === null}
		<StateNote
			kind="not-found"
			level={1}
			text={t('flashcards.deck.notFound')}
			action={{ label: t('flashcards.deck.backToDecks'), href: flashcardsHref({ view: 'list' }) }}
		/>
	{:else}
		<PageHead
			title={isGeneral
				? t('flashcards.settings.generalTitle')
				: t('flashcards.settings.title', { name: deck.name })}
			back={flashcardsHref({ view: 'deck', deckId })}
			backLabel={deck.name}
		/>

		{#if !isGeneral}
			<form class="name" onsubmit={rename}>
				<Field
					label={t('flashcards.settings.deckName')}
					bind:value={name}
					maxlength={80}
					autocomplete="off"
					enterkeyhint="done"
				>
					{#snippet end()}
						{#if name.trim() !== deck.name}<Button variant="plain" type="submit" disabled={busy}>
								{t('flashcards.settings.saveName')}
							</Button>{/if}
					{/snippet}
				</Field>
			</form>
		{/if}

		{#if limitsEditor !== null}
			{@const Editor = limitsEditor}
			<section aria-labelledby="deck-limits">
				<SectionHeading id="deck-limits" text={t('flashcards.settings.dailyLimits')} />
				<Editor {deckId} deckName={deck.name} />
			</section>
		{/if}

		<section aria-labelledby="deck-kinds">
			<SectionHeading id="deck-kinds" text={t('flashcards.settings.cardTypes')} />
			<DeckCardTypes
				workspaceId={data.workspaceId}
				{deckId}
				deckName={deck.name}
				cardTypes={data.deckSettings[deckId]?.cardTypes ?? []}
				onSaved={() => void store.load(workspaceId, true)}
			/>
			<p class="hint">{t('flashcards.settings.cardTypesHint')}</p>
		</section>

		<section aria-labelledby="deck-new">
			<SectionHeading id="deck-new" text={t('flashcards.settings.newCards')} />
			<Select
				label={t('flashcards.settings.order')}
				value={orderControl.value}
				disabled={busy || orderControl.disabled}
				onchange={(event) => void saveOrder((event.currentTarget as HTMLSelectElement).value)}
				options={orderControl.choices.map((choice) => ({
					value: choice.value,
					label: choice.label,
					disabled: choice.disabled
				}))}
			/>
			{#if orderControl.hint !== null}
				<p class="hint">{orderControl.hint}</p>
			{/if}
		</section>

		{#if canPublish && data.workspaceId !== null}
			<section aria-labelledby="deck-sharing">
				<SectionHeading id="deck-sharing" text={t('flashcards.settings.sharing')} />
				<Row
					label={t('flashcards.settings.publish')}
					sub={t('flashcards.settings.publishSub')}
					onclick={() => (publishing = true)}
					chevron
				/>
			</section>
			<PublishDeckDialog bind:open={publishing} workspaceId={data.workspaceId} {deckId} deckName={deck.name} />
		{/if}

		{#if message}
			<p class="status" role="status">{message}</p>
		{/if}
		{#if error}
			<p class="error" role="alert">{error}</p>
		{/if}

		{#if !isGeneral}
			<div class="danger">
				<Button variant="plain" tone="danger" disabled={busy} onclick={() => (confirming = true)}>
					{t('flashcards.settings.deleteDeck')}
				</Button>
			</div>
			<ConfirmSheet
				bind:open={confirming}
				title={t('flashcards.deck.deleteDeckQuestion', { deck: deck.name })}
				text={deleteDeckText(deck, data.cards, data.decks)}
				confirmLabel={t('flashcards.deck.deleteDeck')}
				{busy}
				onconfirm={() => void remove()}
				oncancel={() => (confirming = false)}
			/>
		{/if}
	{/if}
</div>

<style>
	.name {
		margin-bottom: var(--space-2);
	}

	section {
		margin-top: var(--space-4);
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		margin: var(--space-2) 0 0;
	}

	.status {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
	}

	.danger {
		display: flex;
		justify-content: flex-end;
		margin-top: var(--space-6);
	}
</style>
