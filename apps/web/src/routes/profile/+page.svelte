<script lang="ts">
	// Your profile (#364, ProfileMe board): every part of your own page, with Edit profile, What others see and the
	// Settings gear (design §8: Settings is reached from your profile).
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { loadMyProfile } from '#lib/api/profiles.ts';
	import { t } from '#lib/i18n/index.ts';
	import ProfileView from '#lib/profiles/ProfileView.svelte';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';

	const mine = resource(() => loadMyProfile(), { empty: () => false });
</script>

<svelte:head>
	<title>{pageTitle(t('profile.mine'))}</title>
</svelte:head>

<div class="page-body">
	<LoadState resource={mine} shape="rows" errorText={loadErrorText}>
		{#snippet children(m)}
			<ProfileView profile={m.profile} back="/" />
		{/snippet}
	</LoadState>
</div>
