<script lang="ts">
	// A course's script lesson (#225): the unit's writing system practised here, one trainer round (ten questions,
	// recognise where the romaji shows), before the lesson goes on; the answers count in the script trainer too
	// (scripts/record.ts). Continue comes once the round ends, or at once when nothing can be asked (no system or
	// mode). Offline the round runs from the answers waiting on this device. The trainer stays one link away for more.
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { Button, Skeleton } from '#lib/ui/index.ts';
	import { systemLabel } from '#lib/features/scripts/labels.ts';
	import { systemsFor } from '#lib/features/scripts/packs.ts';
	import type { ItemState } from '#lib/features/scripts/progress.ts';
	import { loadScriptProgress, recordScriptAnswer, type ScriptLog } from '#lib/features/scripts/record.ts';
	import { hidesRomaji, practiceModes } from '#lib/features/scripts/romaji.ts';
	import { scriptsHref } from '#lib/features/scripts/route.ts';
	import ScriptsPracticeRun from '#lib/features/scripts/ScriptsPracticeRun.svelte';
	import { SYSTEM_IDS, systemModes, type Mode, type Question, type SystemId } from '#lib/features/scripts/types.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';

	let { scripts, ondone }: { scripts: readonly string[]; ondone: () => void } = $props();

	const session = useSession();
	const roman = useRomanisation();
	const workspace = $derived(session.workspaces.current);
	const system = $derived(systemsFor(scripts)[0]);
	const known = $derived(scripts.filter((id): id is SystemId => (SYSTEM_IDS as readonly string[]).includes(id)));
	const deviceVoice = $derived(readAudioSettings(workspace?.settings).deviceVoice);
	// Recognise (glyph to sound) first; with the romaji hidden, the first mode that does not answer in romaji.
	const mode = $derived.by((): Mode | null => {
		if (system === undefined) return null;
		const modes = practiceModes(systemModes(system, false), hidesRomaji(system.id, roman.shows));
		return modes.includes('recognise') ? 'recognise' : (modes[0] ?? null);
	});

	function storage(): Storage | null {
		try {
			return typeof localStorage === 'undefined' ? null : localStorage;
		} catch {
			return null;
		}
	}
	const log: ScriptLog = {
		post: (events) => session.events.post(events),
		load: (id, opts) => session.events.load(id, opts),
		storage
	};

	let progress = $state.raw<Map<string, ItemState> | null>(null);
	let finished = $state(false);

	// By the id alone: a settings save on the workspace does not reload the progress.
	const workspaceId = $derived(workspace?.id);
	$effect(() => {
		const id = workspaceId;
		if (id === undefined || system === undefined) return;
		let live = true;
		// Offline it reads the answers still waiting on this device (never rejects).
		void loadScriptProgress(log, id).then((loaded) => {
			if (live) progress = loaded.progress;
		});
		return () => {
			live = false;
		};
	});

	function answer(q: Question, ok: boolean): void {
		const ws = workspace;
		if (ws === null) return;
		// The round was built from the progress at its start; the answer only has to be recorded.
		recordScriptAnswer(log, ws.id, q, ok, Date.now());
	}

	// Nothing to practise here: the lesson goes on as before.
	const free = $derived(system === undefined || mode === null || workspace === null);
</script>

<section class="scripts-step" aria-label={t('courses.player.scriptsPractice')}>
	{#if !free}<p>{t('courses.player.scriptsPractice')}</p>{/if}
	{#if !free && system !== undefined && mode !== null}
		{#if progress === null}
			<Skeleton count={3} />
		{:else}
			<ScriptsPracticeRun
				{system}
				{mode}
				{progress}
				{deviceVoice}
				noteLanguage={getLanguage()}
				embedded
				onanswer={answer}
				ondone={() => (finished = true)}
			/>
		{/if}
	{/if}
	<p class="more">{t('courses.player.scripts')}</p>
	<ul class="links">
		{#each known as id (id)}<li>
				<a href={scriptsHref({ view: 'overview', system: id })}>{systemLabel(id)}</a>
			</li>{/each}
	</ul>
	{#if free || finished}
		<Button variant="primary" onclick={ondone}>{t('courses.player.continue')}</Button>
	{/if}
</section>

<style>
	.scripts-step {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
	.more {
		margin: 0;
		color: var(--text-muted);
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		list-style: none;
		margin: 0;
		padding: 0;
		font-size: var(--font-size-l);
	}
	.links a {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
	}
</style>
