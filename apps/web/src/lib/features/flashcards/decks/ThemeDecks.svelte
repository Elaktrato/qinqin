<script lang="ts">
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { getDeckPacks, type DeckPackEntry } from '#lib/api/deckPacks.ts';
	import { flashcardsHref } from '../route';
	import { Row, SectionHeading } from '#lib/ui/index.ts';
	import { formatPercent } from '#lib/i18n/format.ts';
	import { starterCredit } from './starterDecks';
	import { loadThemeWords, themeDecks, themeText, type ThemeDeck } from './themeDecks';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// Theme decks (#726): the decks of each installed deck pack of the workspace language (numbers, family, false
	// friends …), a section per pack with a row per deck opening it, and the pack's credit. They are an extra: with no
	// pack nothing shows, and a failed load is a quiet line.
	let { language, ownedEntryIds }: { language: string; ownedEntryIds: ReadonlySet<number> } = $props();

	const ui = getLanguage();
	let decks = $state.raw<ThemeDeck[]>([]);
	let loadError = $state('');
	let words = $state.raw<Record<string, Map<string, DeckPackEntry[]> | 'error' | undefined>>({});

	const groups = $derived.by(() => {
		const out: { packId: string; name: string; credit: string; decks: ThemeDeck[] }[] = [];
		for (const deck of decks) {
			let group = out.find((g) => g.packId === deck.packId);
			if (group === undefined) {
				group = { packId: deck.packId, name: deck.packName, credit: starterCredit(deck), decks: [] };
				out.push(group);
			}
			group.decks.push(deck);
		}
		return out;
	});

	$effect(() => {
		const wanted = language;
		decks = [];
		loadError = '';
		getDeckPacks(wanted).then(
			(body) => {
				if (wanted !== language) return;
				decks = themeDecks(Array.isArray(body?.packs) ? body.packs : [], wanted);
				for (const id of new Set(decks.map((d) => d.packId))) load(id);
			},
			() => (loadError = t('flashcards.theme.loadFailed'))
		);
	});

	function load(packId: string): void {
		if (words[packId] instanceof Map) return;
		loadThemeWords(session.caches.themeDecks, packId).then(
			(map) => (words = { ...words, [packId]: map }),
			() => (words = { ...words, [packId]: 'error' })
		);
	}

	function rowOf(deck: ThemeDeck): { sub: string; value?: string; tone: 'good' | 'muted' } {
		const loaded = words[deck.packId];
		if (loaded === 'error') return { sub: t('flashcards.system.couldNotLoad'), tone: 'muted' };
		if (loaded === undefined) return { sub: t('common.loading'), tone: 'muted' };
		const part = loaded.get(deck.deckId) ?? [];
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
{:else}
	{#each groups as group (group.packId)}
		<section aria-labelledby="theme-{group.packId}">
			<SectionHeading id="theme-{group.packId}" text={group.name} />
			<ul class="rows">
				{#each group.decks as deck (deck.deckId)}
					{@const row = rowOf(deck)}
					<li>
						<Row
							href={flashcardsHref({ view: 'system-theme', packId: deck.packId, deckId: deck.deckId })}
							label={themeText(deck.title, ui)}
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
	section {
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
