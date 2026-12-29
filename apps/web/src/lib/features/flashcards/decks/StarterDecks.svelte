<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { getFrequencyPacks } from '#lib/api/frequency.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { noPackHint } from '../session/newOrderView';
	import { flashcardsHref } from '../route';
	import { Row, SectionHeading, Skeleton } from '#lib/ui/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import { loadStarterEntries, starterCredit, starterDecks, starterTitle, type StarterDeck } from './starterDecks';
	import type { StarterEntry } from '#lib/api/frequency.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// Starter decks (#75): Top 500/1000/2000 of each installed frequency pack of the workspace language, computed by
	// the server; a section per pack with a row per size (v0.11.0 LevelDecks board, #360) opening the deck (its Add).
	// The list loads each pack's Top 2000 once; the smaller decks are its prefix.
	let { language, ownedEntryIds }: { language: string; ownedEntryIds: ReadonlySet<number> } = $props();

	let decks = $state.raw<StarterDeck[] | null>(null);
	let loadError = $state('');
	let items = $state.raw<Record<number, StarterEntry[] | 'error' | undefined>>({});

	const groups = $derived.by(() => {
		const out: { packNumId: number; name: string; credit: string; decks: StarterDeck[] }[] = [];
		for (const deck of decks ?? []) {
			let group = out.find((g) => g.packNumId === deck.packNumId);
			if (group === undefined) {
				group = { packNumId: deck.packNumId, name: deck.packName, credit: starterCredit(deck), decks: [] };
				out.push(group);
			}
			group.decks.push(deck);
		}
		return out;
	});

	$effect(() => {
		const wanted = language;
		decks = null;
		loadError = '';
		getFrequencyPacks().then(
			(packs) => {
				if (wanted !== language) return;
				decks = starterDecks(Array.isArray(packs) ? packs : [], wanted);
				for (const id of new Set(decks.map((d) => d.packNumId))) load(id);
			},
			(err) => {
				// Starter decks are an extra: a failed list is a quiet line, never an alert.
				loadError = errorText(err, t('flashcards.starter.loadFailed'));
			}
		);
	});

	function load(packNumId: number): void {
		if (Array.isArray(items[packNumId])) return;
		loadStarterEntries(session.caches.starters, packNumId, 2000).then(
			(list) => (items = { ...items, [packNumId]: list }),
			() => (items = { ...items, [packNumId]: 'error' })
		);
	}

	function rowOf(deck: StarterDeck): { sub: string; value?: string; tone: 'good' | 'muted' } {
		const loaded = items[deck.packNumId];
		if (loaded === 'error') return { sub: t('flashcards.system.couldNotLoad'), tone: 'muted' };
		if (loaded === undefined) return { sub: t('common.loading'), tone: 'muted' };
		const part = loaded.slice(0, deck.size);
		const owned = part.filter((entry) => ownedEntryIds.has(entry.id)).length;
		return {
			sub: `${t('flashcards.system.words', { count: part.length })} · ${t('flashcards.system.inYourDecks', { count: formatNumber(owned) })}`,
			value: part.length === 0 ? undefined : formatPercent(owned / part.length, { maximumFractionDigits: 0 }),
			tone: part.length > 0 && owned === part.length ? 'good' : 'muted'
		};
	}
</script>

{#if loadError}
	<p class="hint">{loadError}</p>
{:else if decks === null}
	<Skeleton count={3} />
{:else if groups.length === 0}
	<p class="hint">{noPackHint(language)}</p>
{:else}
	{#each groups as group (group.packNumId)}
		<section aria-labelledby="starter-{group.packNumId}">
			<SectionHeading id="starter-{group.packNumId}" text={t('flashcards.starter.group', { name: group.name })} />
			<ul class="rows">
				{#each group.decks as deck (deck.size)}
					{@const row = rowOf(deck)}
					<li>
						<Row
							href={flashcardsHref({ view: 'system-frequency', packId: deck.packId, size: deck.size })}
							label={starterTitle(deck)}
							sub={row.sub}
							value={row.value}
							tone={row.tone}
						/>
					</li>
				{/each}
			</ul>
			<p class="credit">{group.credit}</p>
		</section>
	{/each}
{/if}

<style>
	section + section {
		margin-top: var(--space-4);
	}

	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
	}

	.credit,
	.hint {
		margin: var(--space-2) 0 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
