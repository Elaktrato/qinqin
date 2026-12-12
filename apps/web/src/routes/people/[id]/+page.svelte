<script lang="ts">
	// Another person's profile (#364, Profile board): what their audiences let you see. A profile that cannot be
	// opened (unknown, out of reach or not linked to you) is "not available", all alike.
	import { page } from '$app/state';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { loadPerson } from '#lib/api/profiles.ts';
	import { t } from '#lib/i18n/index.ts';
	import ProfileView from '#lib/profiles/ProfileView.svelte';
	import { displayName } from '#lib/profiles/view.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { LoadState, resource } from '#lib/ui/index.ts';

	const id = $derived(/^\d+$/.test(page.params.id ?? '') ? Number(page.params.id) : 0);
	const person = resource(
		() =>
			id > 0
				? loadPerson(id)
				: Promise.reject(Object.assign(new Error('not found'), { status: 404, code: 'not_found' })),
		{ empty: () => false, key: () => id }
	);
	const title = $derived(person.value && person.value.userId === id ? displayName(person.value) : t('profile.title'));
</script>

<svelte:head>
	<title>{pageTitle(title)}</title>
</svelte:head>

<div class="page-body">
	<LoadState
		resource={person}
		shape="rows"
		level={1}
		notFound={{
			title: t('profile.notFound.title'),
			text: t('profile.notFound.text'),
			action: { label: t('nav.community'), href: '/community' }
		}}
		errorText={loadErrorText}
	>
		{#snippet children(p)}
			<ProfileView profile={p} back="/community?tab=friends" onchange={person.reload} />
		{/snippet}
	</LoadState>
</div>
