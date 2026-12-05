<script lang="ts">
	// Community · Shared (#364, CommunityShared board): what people share with you — decks (in Study, while flashcards
	// are on), books (in Read, while the reader is on) and journal entries. Each row opens the place that holds them.
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled } from '#lib/features/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Icon, Row } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	const session = useSession();
	const on = (id: string) => session.features.status === 'ready' && featureEnabled(id, session.features.list);
	const rows = $derived(
		[
			on('flashcards') ? { label: t('nav.community.sharedDecks'), href: '/flashcards/shared', icon: 'deck' } : null,
			on('reader') ? { label: t('nav.community.sharedBooks'), href: '/reader', icon: 'library' } : null,
			{ label: t('journalShare.title'), href: '/shared-journal', icon: 'journal' }
		].filter((r): r is { label: string; href: string; icon: IconName } => r !== null)
	);
</script>

<nav aria-label={t('nav.community.shared')}>
	{#each rows as r (r.href)}
		<Row label={r.label} href={r.href}>
			{#snippet lead()}<Icon name={r.icon} />{/snippet}
		</Row>
	{/each}
</nav>
