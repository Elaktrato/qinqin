<script lang="ts">
	// The writing-system trainer (#204, kana #63): the chart of a writing system and its practice rounds. The page
	// owns the progress of the workspace (derived from its `script` events, plus answers still waiting to be sent)
	// and records each answer; the views only show and ask.
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { useSession } from '#lib/context/context.ts';
	import { writingSystemsOf } from '#lib/languages/profiles.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import type { StudyEventBody } from '#lib/api/types.ts';
	import { Button, PageHead, Skeleton, StateNote } from '#lib/ui/index.ts';
	import { scriptPayload } from './events';
	import { readLayout, writeLayout, type KeyboardLayout } from './layout';
	import { meaningLanguage } from './localised';
	import { systemLabel } from './labels';
	import { systemsFor } from './packs';
	import {
		clearDropped,
		flushPending,
		mergeLog,
		readDropped,
		readPending,
		withoutSent,
		writePending
	} from './pending';
	import { applyAnswer, deriveProgress, type ItemState } from './progress';
	import { parseScriptsRoute, scriptsHref } from './route';
	import ScriptsOverview from './ScriptsOverview.svelte';
	import ScriptsPracticeRun from './ScriptsPracticeRun.svelte';
	import SyllableBuilder from './SyllableBuilder.svelte';
	import type { Question } from './types';

	let { rest }: { rest: string } = $props();

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const systems = $derived(workspace === null ? [] : systemsFor(writingSystemsOf(workspace.language)));
	const route = $derived(
		parseScriptsRoute(
			rest,
			systems.map((s) => s.id)
		)
	);
	const system = $derived(systems.find((s) => s.id === route.system));
	const deviceVoice = $derived(readAudioSettings(workspace?.settings).deviceVoice);
	// Content text (#711): explanations in the interface language, a word's gloss in the workspace's meaning language.
	const noteLanguage = getLanguage();
	const glossLanguage = $derived(
		meaningLanguage(
			session.dictionaries.list,
			session.dictionaries.prefs(workspace).order,
			workspace?.language ?? '',
			noteLanguage
		)
	);
	$effect(() => {
		void session.dictionaries.ready();
	});

	let progress = $state.raw<ReadonlyMap<string, ItemState>>(new Map());
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let seq = 0;

	function storage(): Storage | null {
		try {
			return typeof localStorage === 'undefined' ? null : localStorage;
		} catch {
			return null;
		}
	}

	// The keyboard layout the Type mode hints at (Cyrillic: ЙЦУКЕН or phonetic), per workspace on this device.
	let layout = $state<KeyboardLayout>('standard');
	$effect(() => {
		if (workspace !== null) layout = readLayout(storage(), workspace.id);
	});

	function chooseLayout(next: KeyboardLayout): void {
		layout = next;
		if (workspace !== null) writeLayout(storage(), workspace.id, next);
	}

	// What waited from an earlier, offline round is also sent by the app shell on start, on coming online and on coming back to the front.
	let dropped = $state(0);

	function dismissDropped(): void {
		if (workspace === null) return;
		clearDropped(storage(), workspace.id);
		dropped = 0;
	}

	$effect(() => {
		const id = workspace?.id;
		if (id === undefined) return;
		const mine = ++seq;
		status = 'loading';
		void (async () => {
			await flushPending(storage(), id, (events) => session.events.post(events));
			dropped = readDropped(storage(), id);
			try {
				const log = await session.events.load(id, { force: true });
				if (mine !== seq) return;
				progress = deriveProgress(
					mergeLog(
						log.filter((e) => e.workspaceId === id),
						readPending(storage(), id)
					)
				);
				status = 'ready';
			} catch {
				if (mine === seq) {
					// Offline: what waits on this device still counts.
					progress = deriveProgress(readPending(storage(), id));
					status = 'error';
				}
			}
		})();
	});

	function answer(q: Question, ok: boolean): void {
		const ws = workspace;
		if (ws === null) return;
		const now = Date.now();
		const next = new Map(progress);
		next.set(q.itemId, applyAnswer(next.get(q.itemId), ok, now));
		progress = next;
		const event: StudyEventBody = {
			id: newUlid(now),
			workspaceId: ws.id,
			device: 'web',
			ts: new Date(now).toISOString(),
			type: 'script',
			payload: scriptPayload(q.system, q.itemId, q.mode, ok)
		};
		dropped += writePending(storage(), ws.id, [...readPending(storage(), ws.id), event]);
		void session.events.post([event]).then(
			() => writePending(storage(), ws.id, withoutSent(readPending(storage(), ws.id), new Set([event.id]))),
			() => undefined
		);
	}

	const title = $derived(system === undefined ? '' : systemLabel(system.id));
	// The head: Scripts on the chart; the system in a round (its modes are the tabs under it); the builder's own title.
	const headTitle = $derived(
		route.view === 'build'
			? t('scripts.build.title')
			: route.view === 'practice' && system !== undefined
				? systemLabel(system.id)
				: t('scripts.title')
	);
	const headBack = $derived(
		route.view !== 'overview' && system !== undefined
			? scriptsHref({ view: 'overview', system: system.id })
			: '/study'
	);
</script>

<svelte:head>
	<title>{pageTitle(title, t('scripts.title'))}</title>
</svelte:head>

<div class="page-body scripts">
	<PageHead title={headTitle} back={headBack} />

	{#if dropped > 0 && workspace !== null}
		<p class="warn" role="alert" data-testid="scripts-pending-dropped">
			{t('scripts.pendingDropped', { count: dropped })}
			<Button variant="plain" onclick={dismissDropped}>{t('scripts.pendingDroppedDismiss')}</Button>
		</p>
	{/if}

	{#if workspace === null}
		<StateNote kind="no-workspace" text={t('scripts.chooseWorkspace')} />
	{:else if system === undefined}
		<StateNote kind="empty" title={t('scripts.noSystemsTitle')} text={t('scripts.noSystems')} />
	{:else}
		{#if status === 'error'}
			<p class="notice" role="status">{t('scripts.loadFailed')}</p>
		{/if}
		{#if status === 'loading'}
			<Skeleton shape="grid" count={10} />
		{:else if route.view === 'practice'}
			{#key `${system.id}/${route.mode}`}
				<ScriptsPracticeRun
					{system}
					mode={route.mode}
					{progress}
					{deviceVoice}
					{glossLanguage}
					{noteLanguage}
					{layout}
					onlayout={chooseLayout}
					onanswer={answer}
				/>
			{/key}
		{:else if route.view === 'build'}
			<SyllableBuilder {system} {deviceVoice} />
		{:else}
			<ScriptsOverview {system} {systems} {progress} {deviceVoice} {noteLanguage} />
		{/if}
	{/if}
</div>

<style>
	.warn {
		color: var(--readable-muted);
	}
	.notice {
		color: var(--readable-muted);
	}
</style>
