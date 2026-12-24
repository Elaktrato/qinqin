<script lang="ts">
	// Home: a quiet note that the (experimental) level check exists, for a learner who has started (#82). It links to
	// Settings → Study, where the check lives; nothing runs here. Quiet on any failure: the offer is a nicety.
	// "Not now" snoozes it for every workspace of the language, on every device (lib/home/homePrompts.ts).
	import { getSchemes } from '#lib/api/schemes.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { loadStudyHistory } from '#lib/studycore/data.ts';
	import { Button, Tag } from '#lib/ui/index.ts';
	import { declarableSchemes } from './levels';
	import { isLevelCheckSnoozed } from '#lib/home/homePrompts.ts';
	import { dismissHomePrompt, loadHomePrompts } from '#lib/home/homePromptsStore.ts';
	import { reviewedCards, shouldOfferLevelCheck, takeLegacyLevelCheckDismissal } from './levelCheckOffer';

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

{#if show && workspace}
	<section class="offer" aria-labelledby="level-check-offer-title" data-testid="level-check-offer">
		<h2 id="level-check-offer-title">
			{t('app.home.levelCheckTitle')}
			<Tag tone="accent">{t('settings.levelCheck.experimental')}</Tag>
		</h2>
		<p>{t('app.home.levelCheckText')}</p>
		<div class="row">
			<a class="open" href="/settings?tab=known#level-check">{t('app.home.levelCheckAction')}</a>
			<Button variant="plain" onclick={later}>{t('app.home.levelCheckLater')}</Button>
		</div>
	</section>
{/if}

<style>
	.offer {
		margin: var(--space-3) 0;
		padding: 0 0 var(--space-3);
		border-bottom: 1px solid var(--hair);
	}
	h2 {
		margin: 0 0 var(--space-1);
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
	}
	p {
		margin: 0 0 var(--space-2);
	}
	.row {
		display: flex;
		gap: var(--space-2);
		flex-wrap: wrap;
		align-items: center;
	}
</style>
