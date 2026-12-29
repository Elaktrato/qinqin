<script lang="ts">
	// Home: a quiet note that the (experimental) level check exists, for a learner who has started (#82). It links to
	// Settings → Study, where the check lives; nothing runs here. Quiet on any failure: the offer is a nicety.
	// "Not now" snoozes it for every workspace of the language, on every device (lib/home/homePrompts.ts).
	import { getSchemes } from '#lib/api/schemes.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { Tag } from '#lib/ui/index.ts';
	import HomePrompt from '#lib/home/HomePrompt.svelte';
	import { declarableSchemes } from './levels';
	import { isLevelCheckSnoozed } from '#lib/home/homePrompts.ts';
	import { dismissHomePrompt, loadHomePrompts } from '#lib/home/homePromptsStore.ts';
	import { reviewedCards, shouldOfferLevelCheck, takeLegacyLevelCheckDismissal } from './levelCheckOffer';

	/** True while another Home prompt (a milestone) shows: one prompt at a time. */
	let { held = false }: { held?: boolean } = $props();

	const session = useSession();

	let show = $state(false);
	let seq = 0;
	const workspace = $derived(session.workspaces.current);

	function storage(): Storage | null {
		try {
			return session.deps.local();
		} catch {
			return null;
		}
	}

	function snooze(language: string): void {
		void dismissHomePrompt(session, { levelCheck: { [language]: new Date(session.deps.now()).toISOString() } });
	}

	$effect(() => {
		const ws = workspace;
		const mine = ++seq;
		show = false;
		if (ws === undefined || ws === null) return;
		// The old per-workspace "Not now" of this device becomes the synced snooze of the language.
		if (takeLegacyLevelCheckDismissal(storage(), ws.id)) snooze(ws.language);
		Promise.all([
			loadStudyHistory(session.study, ws.id),
			getSchemes(session.caches.schemeList),
			loadHomePrompts(session)
		]).then(
			([history, schemes, prompts]) => {
				if (mine !== seq) return;
				show = shouldOfferLevelCheck({
					cards: reviewedCards(history),
					marks: history.known?.length ?? 0,
					schemes: declarableSchemes(ws.language, schemes).length,
					dismissed: isLevelCheckSnoozed(prompts, ws.language, session.deps.now())
				});
			},
			() => undefined
		);
	});

	function later(): void {
		if (workspace) snooze(workspace.language);
		show = false;
	}
</script>

{#if show && workspace && !held}
	<!-- Home's one prompt line (design review 2026-12-29): held back while a milestone line shows. -->
	<HomePrompt
		testid="level-check-offer"
		icon="test"
		text={t('app.home.levelCheckShort')}
		action={{ label: t('app.home.levelCheckOpen'), href: '/settings?tab=known#level-check' }}
		dismissLabel={t('app.home.levelCheckLater')}
		ondismiss={later}
	>
		{#snippet title()}
			{t('app.home.levelCheckTitle')}
			<Tag tone="accent">{t('settings.levelCheck.experimental')}</Tag>
		{/snippet}
	</HomePrompt>
{/if}
