<script lang="ts">
	// One group (#313): its members' view, and its group admins' tools.
	import { page } from '$app/state';
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import GroupPage from '$lib/groups/GroupPage.svelte';
	import { setFrameTitle } from '$lib/frame/pageFrame.svelte';

	function parseId(raw: string | undefined): number | null {
		if (!raw || !/^\d+$/.test(raw)) return null;
		const id = Number(raw);
		return Number.isSafeInteger(id) && id > 0 ? id : null;
	}

	const id = $derived(parseId(page.params.id));
	let name = $state<{ id: number | null; name: string }>({ id: null, name: '' });
	const title = $derived(name.id === id && name.name ? name.name : t('groups.title'));
	// The phone bar shows the group's name once it is known (Groups before).
	setFrameTitle(() => (name.id === id ? name.name : ''));
</script>

<svelte:head>
	<title>{pageTitle(title)}</title>
</svelte:head>

{#if id === null}
	<h1>{t('groups.title')}</h1>
	<p>{t('groups.page.gone')}</p>
	<p><a href="/groups">{t('groups.page.back')}</a></p>
{:else}
	{#key id}
		<GroupPage {id} onname={(n) => (name = { id, name: n })} />
	{/key}
{/if}
