<script lang="ts">
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { getSchemes } from '#lib/api/schemes.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { flashcardsHref } from '../route';
	import { Row, SectionHeading, Skeleton } from '#lib/ui/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import type { EntryBase } from '#lib/api/types.ts';
	import { loadLevelItems } from './systemDeckItems';
	import { levelDecks, type LevelDeck } from './systemDecks';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// Level decks of the installed level packs, a section per scheme (v0.11.0 LevelDecks board, #360): a row per
	// level with its size and how many are already yours, opening the level (its Add and Study). Nothing here is
	// stored or editable; the levels' items load with the list, to count what is yours.
	let { language, ownedEntryIds }: { language: string; ownedEntryIds: ReadonlySet<number> } = $props();

	let decks = $state.raw<LevelDeck[] | null>(null);
	let loadError = $state('');
	// Per level: its items, or a failure.
	let items = $state.raw<Record<string, EntryBase[] | 'error' | undefined>>({});

	const groups = $derived.by(() => {
		const out: { schemeId: number; name: string; packId: string; levels: LevelDeck[] }[] = [];
		for (const deck of decks ?? []) {
			let group = out.find((g) => g.schemeId === deck.schemeId);
			if (group === undefined) {
				group = { schemeId: deck.schemeId, name: deck.schemeName, packId: deck.packId, levels: [] };
				out.push(group);
			}
			group.levels.push(deck);
		}
		return out;
	});

	$effect(() => {
		const wanted = language;
		decks = null;
		loadError = '';
		getSchemes(session.caches.schemeList).then(
			(schemes) => {
				if (wanted !== language) return;
				decks = levelDecks(schemes, wanted);
				for (const deck of decks) loadLevel(deck);
			},
			(err) => {
				loadError = errorText(err, t('flashcards.system.loadFailed'));
			}
		);
	});

	function keyOf(deck: LevelDeck): string {
		return `${deck.schemeId}\u0000${deck.level}`;
	}

	function loadLevel(deck: LevelDeck): void {
		const key = keyOf(deck);
		if (Array.isArray(items[key])) return;
		loadLevelItems(session.caches.levelItems, deck).then(
			(list) => (items = { ...items, [key]: list }),
			() => (items = { ...items, [key]: 'error' })
		);
	}

	function countOf(deck: LevelDeck, list: readonly EntryBase[]): string {
		return deck.unit === 'character'
			? t('flashcards.system.characters', { count: list.length })
			: t('flashcards.system.words', { count: list.length });
	}

	function rowOf(deck: LevelDeck): { sub: string; value?: string; tone: 'good' | 'muted' } {
		const loaded = items[keyOf(deck)];
		if (loaded === 'error') return { sub: t('flashcards.system.couldNotLoad'), tone: 'muted' };
		if (loaded === undefined) return { sub: t('common.loading'), tone: 'muted' };
		const owned = loaded.filter((entry) => ownedEntryIds.has(entry.id)).length;
		return {
			sub: `${countOf(deck, loaded)} · ${t('flashcards.system.inYourDecks', { count: formatNumber(owned) })}`,
			value: loaded.length === 0 ? undefined : formatPercent(owned / loaded.length, { maximumFractionDigits: 0 }),
			tone: loaded.length > 0 && owned === loaded.length ? 'good' : 'muted'
		};
	}
</script>

{#if loadError}
	<p class="hint" role="alert">{loadError}</p>
{:else if decks === null}
	<Skeleton count={4} />
{:else if groups.length === 0}
	<p class="hint">{t('flashcards.system.none')}</p>
{:else}
	{#each groups as group (group.schemeId)}
		<section aria-labelledby="levels-{group.schemeId}">
			<SectionHeading
				id="levels-{group.schemeId}"
				text={t('flashcards.system.levelsOf', { scheme: group.name })}
			/>
			<ul class="rows">
				{#each group.levels as deck (deck.level)}
					{@const row = rowOf(deck)}
					<li>
						<Row
							href={flashcardsHref({ view: 'system-level', packId: deck.packId, level: deck.level })}
							label={deck.level}
							sub={row.sub}
							value={row.value}
							tone={row.tone}
						/>
					</li>
				{/each}
			</ul>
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

	.hint {
		color: var(--readable-muted);
	}
</style>
