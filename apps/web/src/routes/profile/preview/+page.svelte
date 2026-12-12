<script lang="ts">
	// Your profile as someone else sees it (#364, ProfilePrivacy's "See your profile as"): a friend, someone from your
	// groups, or someone with an open friend request. Nothing here can be changed.
	import { page } from '$app/state';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { previewProfile } from '#lib/api/profiles.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import ProfileView from '#lib/profiles/ProfileView.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';

	type As = 'friend' | 'group' | 'requester';
	const AS: Record<As, MessageKey> = {
		friend: 'profile.preview.friend',
		group: 'profile.preview.group',
		requester: 'profile.preview.requester'
	};
	const as = $derived<As>(
		((v) => (v === 'group' || v === 'requester' ? v : 'friend'))(page.url.searchParams.get('as'))
	);
	const who = $derived(t(AS[as]));
	const view = resource(() => previewProfile(as), { empty: () => false, key: () => as });
</script>

<svelte:head>
	<title>{pageTitle(t('profile.preview.title', { who }))}</title>
</svelte:head>

<div class="page-body preview">
	<p class="banner">{t('profile.preview.title', { who })}</p>
	<LoadState resource={view} shape="rows" errorText={loadErrorText}>
		{#snippet children(p)}
			<ProfileView profile={p} back="/profile/privacy" preview />
		{/snippet}
	</LoadState>
</div>

<style>
	.preview {
		display: grid;
		gap: var(--space-2);
	}
	.banner {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
</style>
