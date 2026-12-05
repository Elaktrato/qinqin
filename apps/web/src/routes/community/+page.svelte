<script lang="ts">
	// /community, the Community place (v0.11.0 design §8; #356): the community pages as icon tiles — Friends and
	// Challenges where the person's groups allow `social`, Groups, Assigned to me, the shared journal and the
	// announcements. Always in the frame (groups and announcements are always usable).
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { IconTile } from '#lib/ui/index.ts';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	const session = useSession();
	const social = $derived(session.permissions.can('social'));

	const tiles = $derived(
		[
			social ? { label: t('friends.title'), href: '/friends', icon: 'user' } : null,
			{ label: t('groups.title'), href: '/groups', icon: 'community' },
			social ? { label: t('challenges.title'), href: '/challenges', icon: 'milestone' } : null,
			{ label: t('groups.class.mine.title'), href: '/assignments', icon: 'check' },
			{ label: t('journalShare.title'), href: '/shared-journal', icon: 'journal' },
			{ label: t('announcements.title'), href: '/announcements', icon: 'bell' }
		].filter((tile): tile is { label: string; href: string; icon: IconName } => tile !== null)
	);
</script>

<svelte:head>
	<title>{pageTitle(t('nav.community'))}</title>
</svelte:head>

<div class="page-body community-place">
	<h1>{t('nav.community')}</h1>
	<ul class="tiles">
		{#each tiles as tile (tile.href)}
			<li><IconTile label={tile.label} href={tile.href} icon={tile.icon} /></li>
		{/each}
	</ul>
</div>

<style>
	.community-place {
		display: grid;
		gap: var(--space-4);
	}
	h1 {
		margin: 0;
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	@media (min-width: 720px) {
		.tiles {
			grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
		}
	}
</style>
