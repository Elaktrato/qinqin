<script lang="ts">
	// Community · Shared (#364, CommunityShared board): the shared decks you can add (the best rated first, with "All
	// shared decks"), the mnemonics other people shared on your words in this workspace (#332: each opens its entry,
	// where it is voted on and copied into your note), and the shared books and journal. Decks show while flashcards
	// are on, books while the reader is on, mnemonics while the person may use shared notes (#319 shareNotes).
	import { listSharedDecks, type SharedDeck } from '#lib/api/sharedDecks.ts';
	import { loadNotesForWords, type WordNote } from '#lib/api/sharedNotes.ts';
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled } from '#lib/features/index.ts';
	import { formatRating } from '#lib/features/flashcards/shared/feedback.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Icon, Row, Section } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	const DECKS_SHOWN = 5;
	const NOTES_SHOWN = 6;
	const session = useSession();
	const on = (id: string) => session.features.status === 'ready' && featureEnabled(id, session.features.list);
	const workspace = $derived(session.workspaces.current);
	let decks = $state<SharedDeck[]>([]);
	let notes = $state<WordNote[]>([]);

	$effect(() => {
		if (!on('flashcards')) return;
		listSharedDecks({ sort: 'rating', language: workspace?.language }).then(
			(d) => (decks = d.filter((x) => !x.mine && x.status === 'published').slice(0, DECKS_SHOWN)),
			() => (decks = [])
		);
	});
	$effect(() => {
		const ws = workspace?.id;
		if (!ws || !session.permissions.can('shareNotes')) return;
		loadNotesForWords(ws).then(
			(n) => (notes = n.slice(0, NOTES_SHOWN)),
			() => (notes = [])
		);
	});

	function deckSub(d: SharedDeck): string {
		return [d.group ? d.group.name : d.author, t('community.shared.words', { count: d.wordCount }), d.level]
			.filter(Boolean)
			.join(' · ');
	}

	const rows = $derived(
		[
			on('reader') ? { label: t('nav.community.sharedBooks'), href: '/reader', icon: 'library' } : null,
			{ label: t('journalShare.title'), href: '/shared-journal', icon: 'journal' }
		].filter((r): r is { label: string; href: string; icon: IconName } => r !== null)
	);
</script>

<div class="shared">
	{#if on('flashcards')}
		<Section title={t('community.shared.decks')}>
			{#each decks as d (d.id)}
				<Row
					label={d.name}
					sub={deckSub(d)}
					href={`/flashcards/shared/${d.id}`}
					value={d.rating && d.rating.count > 0 ? `★ ${formatRating(d.rating.average)}` : undefined}
				/>
			{:else}
				<p class="quiet">{t('community.shared.noDecks')}</p>
			{/each}
			<Row label={t('nav.community.sharedDecks')} href="/flashcards/shared">
				{#snippet lead()}<Icon name="deck" />{/snippet}
			</Row>
		</Section>
	{/if}

	{#if notes.length > 0}
		<Section title={t('community.shared.mnemonics')}>
			{#each notes as n (n.id)}
				<Row
					label={n.headword}
					lang={studyLang(workspace?.language)}
					sub={n.text}
					value={t('community.shared.byVotes', {
						name: n.author?.username ?? t('community.shared.anonymous'),
						votes: n.votes
					})}
					href={`/entry/${n.entryId}`}
				/>
			{/each}
		</Section>
	{/if}

	<nav aria-label={t('nav.community.shared')}>
		{#each rows as r (r.href)}
			<Row label={r.label} href={r.href}>
				{#snippet lead()}<Icon name={r.icon} />{/snippet}
			</Row>
		{/each}
	</nav>
</div>

<style>
	.shared {
		display: grid;
		gap: var(--space-4);
	}
	.quiet {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
