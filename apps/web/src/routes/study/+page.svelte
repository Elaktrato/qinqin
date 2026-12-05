<script lang="ts">
	// /study, the Study place (v0.11.0 design §8, Study board; #356): "Study all" (opens the study modal) and the
	// Study members (Decks, Practice, Grammar, Scripts, Courses, Journal, as they are switched on) as icon tiles,
	// with the mistake notebook. #358 adds the due counts and the rest of the hub.
	//
	// A direct visit (a bookmark, a reminder, a push or email link) or a programmatic open (the session's
	// missing-setup redirect, `goto('/study')`) still opens the study modal, now over this page; following the
	// Study place from the bar or Back does not.
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { useApp, useSession } from '$lib/context/context';
	import { frameSections, membersOf, STUDY_ID } from '$lib/frame/sections';
	import { t } from '$lib/i18n';
	import { pageTitle } from '$lib/routing/pageTitle';
	import { Button, IconTile } from '$lib/ui';

	const app = useApp();
	const session = useSession();

	const sections = $derived(frameSections(session.features, session.workspaces.current?.language ?? null));
	const members = $derived(membersOf(STUDY_ID, sections));
	const canStudy = $derived(members.some((m) => m.id === 'flashcards'));

	// A later navigation here: afterNavigate runs after the layout's, which closes the modal on every navigation.
	afterNavigate(({ type }) => {
		if ((type === 'enter' || type === 'goto') && session.alive) session.studyModal.show();
	});
	// The visit's first page: it mounts after the app boots, when the 'enter' has already gone by.
	onMount(() => {
		if (!app.navigated && session.alive) session.studyModal.show();
	});
</script>

<svelte:head>
	<title>{pageTitle(t('nav.study'))}</title>
</svelte:head>

<div class="page-body study-place">
	<h1>{t('nav.study')}</h1>
	{#if canStudy}
		<div class="study-all">
			<Button variant="primary" icon="play" onclick={() => session.studyModal.show()}>{t('study.place.all')}</Button>
		</div>
	{/if}
	<ul class="tiles" aria-label={t('study.place.tools')}>
		{#each members as member (member.id)}
			<li><IconTile label={member.label} href={member.href} icon={member.icon} /></li>
		{/each}
		<li><IconTile label={t('study.notebook.title')} href="/notebook" icon="bookmark" /></li>
	</ul>
</div>

<style>
	.study-place {
		display: grid;
		gap: var(--space-4);
	}
	h1 {
		margin: 0;
	}
	.study-all {
		display: grid;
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
		.study-all {
			justify-items: start;
		}
		.tiles {
			grid-template-columns: repeat(auto-fill, minmax(8rem, 1fr));
		}
	}
</style>
