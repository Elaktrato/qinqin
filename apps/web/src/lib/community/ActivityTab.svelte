<script lang="ts">
	// Community · Activity (#364, Community board): where things happen with other people — the group challenges,
	// what your groups assigned to you, the shared journal and the announcements. Challenges show while the person's
	// groups allow `social` (#319).
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Icon, Row } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	const session = useSession();
	const social = $derived(session.permissions.can('social'));
	const rows = $derived(
		[
			social ? { label: t('challenges.title'), href: '/challenges', icon: 'milestone' } : null,
			{ label: t('groups.class.mine.title'), href: '/assignments', icon: 'check' },
			{ label: t('journalShare.title'), href: '/shared-journal', icon: 'journal' },
			{ label: t('announcements.title'), href: '/announcements', icon: 'bell' }
		].filter((r): r is { label: string; href: string; icon: IconName } => r !== null)
	);
</script>

<nav aria-label={t('nav.community.activity')}>
	{#each rows as r (r.href)}
		<Row label={r.label} href={r.href}>
			{#snippet lead()}<Icon name={r.icon} />{/snippet}
		</Row>
	{/each}
</nav>
