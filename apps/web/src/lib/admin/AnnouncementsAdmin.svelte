<script lang="ts">
	// Settings → Admin → Announcements (#320): every announcement of the server, the groups' own included; the
	// audience is everyone or any groups.
	import { onMount } from 'svelte';
	import { adminGroups } from '#lib/api/groups.ts';
	import AnnouncementsManager from '#lib/announcements/AnnouncementsManager.svelte';

	let groups = $state<{ id: number; name: string }[]>([]);
	let ready = $state(false);
	onMount(() => {
		adminGroups()
			.then((list) => (groups = list.map((g) => ({ id: g.id, name: g.name }))))
			.catch(() => (groups = []))
			.finally(() => (ready = true));
	});
</script>

{#if ready}<AnnouncementsManager scope={{ kind: 'server' }} {groups} />{/if}
