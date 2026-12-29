<script lang="ts">
	// Setup (#368; the Setup, Setup2, Setup3 and Setup4 boards): first open to first study in three steps (five before the design review of 2026-12-29: the goal, the study modes and the look now share the last screen, and the theme families are left to Settings). Each
	// Continue writes its step (setup.ts stepWrites, setupRun.ts) and moves the address on, so a reload — the new app
	// language reloads the app — lands on the next step. It writes what the starter flow writes: a workspace per
	// language, the interface language, the levels declared known, the daily goal, the reminder, then the study modes
	// (step 4, SetupModes: study goals turn on only their areas, card types and drills, modes.ts) and the look (step 5,
	// SetupLook: light/dark and a theme family, previewed live, looks.ts).
	// Step 2 also asks, per language whose dictionaries offer meanings in more than one language and whose workspace
	// has no dictionary order yet, which one to show first (the workspace's dictionary order, written only when the
	// choice differs from the default order; setup.ts asksMeaning, meaningWrite). A workspace whose order Setup wrote
	// in this run is asked again after going back (meaningStep), the choice made then still selected: it is kept in
	// this screen's state, which going back within the same mount keeps (a reload starts from the default again).
	//
	// A fresh server's first administrator first picks the languages the server installs (SetupServer.svelte), while
	// the server waits for them; the steps follow once their packs are in (a reload: every list is read anew).
	//
	// Setup has the whole window (the focus frame): no app bars, no places to leave to halfway; its own back link and
	// step dots are the frame.
	//
	// Props: `deps` replaces the real writers (tests).
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount, untrack } from 'svelte';
	import { listLanguages } from '#lib/api/languages.ts';
	import { putInterfaceLanguage } from '#lib/api/interfaceLanguage.ts';
	import type { Language, Workspace } from '#lib/api/types.ts';
	import { DICTIONARY_ORDER_KEY, dictionaryPrefs } from '#lib/workspace/dictionaryPrefs.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import AuthScreen from '#lib/account/AuthScreen.svelte';
	import Flag from '#lib/components/Flag.svelte';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { useFocusFrame } from '#lib/frame/focusFrame.svelte.ts';
	import { coreFeatures, featureEnabled } from '#lib/features/index.ts';
	import { saveDeckCardTypes } from '#lib/features/flashcards/commands/decks.ts';
	import { PRACTICE_DRILLS_KEY, drillsPatch } from '#lib/features/practice/drillSwitches.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import type { Mode as ThemeMode } from '#lib/theme/appearance.ts';
	import { DEFAULT_GOALS, aiModeOn, modeChoice, setupModes, type Goal } from './modes';
	import { applyChange, lookChange, lookOf, setupLooks } from './looks';
	import SetupModes from './SetupModes.svelte';
	import SetupLook from './SetupLook.svelte';
	import SetupServer from './SetupServer.svelte';
	import { getServerLanguages, type ServerLanguages } from '#lib/api/adminSetup.ts';
	import { getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
	import { autonym, languageName } from '#lib/i18n/format.ts';
	import { resolveInterfaceLanguage, switchInterfaceLanguage } from '#lib/i18n/interfaceLanguage.ts';
	import { SUPPORTED_LANGUAGES } from '#lib/i18n/negotiate.ts';
	import { reloadPage } from '#lib/i18n/reloadPage.ts';
	import { languageLabel, languageOptions } from '#lib/languages/index.ts';
	import { isShell } from '#lib/native/shell.ts';
	import { nonEmptyLevels } from '#lib/placement/declare.ts';
	import { devicePort } from '#lib/reminders/device/port.ts';
	import { notifyRemindersChanged } from '#lib/reminders/runtime.ts';
	import { DEFAULT_TIME, saveReminderSettings } from '#lib/reminders/settings.ts';
	import { saveGoals, setKnownMarks } from '#lib/studycore/commands/keyed.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import {
		Button,
		CheckTile,
		InlineChoice,
		ProgressLine,
		RadioList,
		SectionHeading,
		Skeleton,
		SwitchRow
	} from '#lib/ui/index.ts';
	import {
		LAST_STEP,
		PACES,
		asksMeaning,
		defaultMeaning,
		endTarget,
		glossChoices,
		meaningStep,
		pickedFirst,
		unpickedDefaults,
		parseSetupUrl,
		setupHref,
		stepWrites,
		type MeaningWorkspace,
		type StartChoice
	} from './setup';
	import { firstSchemeLevels, loadSchemeLevels, runWrites, type SetupDeps } from './setupRun';
	import { START_ASKED_KEY } from './startOffer';
	import { getSchemes } from '#lib/api/schemes.ts';

	const session = useSession();
	const app = useApp();
	useFocusFrame();
	// The workspaces whose General deck card types and hidden drills this screen wrote (not state: never shown). Known
	// limit: a reload forgets them, so after a reload Setup treats what it wrote before as the learner's own and keeps it
	// (Settings changes it).
	const wroteCards = new Set<number>();
	const wroteDrills = new Set<number>();
	let { deps: given }: { deps?: Partial<SetupDeps> } = $props();

	const shell = isShell();
	const setup = $derived(parseSetupUrl(page.url.searchParams));
	const step = $derived(setup.step);

	const deps: SetupDeps = $derived({
		createWorkspace: (language) => session.workspaces.create(language, ''),
		deleteIfEmpty: (ws) => session.workspaces.delete(ws, { ifEmpty: true }),
		async setAppLanguage(language) {
			const res = await putInterfaceLanguage(language);
			let storage: Storage | null;
			try {
				storage = localStorage;
			} catch {
				storage = null;
			}
			const browser = typeof navigator === 'undefined' ? [] : (navigator.languages ?? [navigator.language]);
			return switchInterfaceLanguage(resolveInterfaceLanguage(res.language, browser), {
				storage,
				reload: reloadPage
			});
		},
		levelsOf: (language) =>
			firstSchemeLevels(
				language,
				(scheme) => loadSchemeLevels(session.caches.levelItems, scheme),
				() => getSchemes(session.caches.schemeList)
			),
		knownIds: async (ws) => new Set((await getStudyData(session.study, ws, { force: true })).known ?? []),
		setKnown: (ws, ids, batch) => setKnownMarks(session.study, ws, ids, true, { batch }),
		saveGoal: (ws, row) => saveGoals(session.study, ws, row),
		async markStartAsked(ws) {
			const settings = session.workspaces.list.find((w) => w.id === ws)?.settings;
			if (settings?.[START_ASKED_KEY] === true) return;
			await session.workspaces.setSettings(ws, { [START_ASKED_KEY]: true });
		},
		async remind(time) {
			// The phone's own notifications: nothing is sent to the server or a push service.
			const permission = await devicePort.requestPermission().catch(() => 'unsupported' as const);
			if (permission !== 'granted') return;
			await saveReminderSettings({ enabled: true, times: [time], channels: { device: true } });
			notifyRemindersChanged();
		},
		saveFeature: (id, enabled) => session.features.save(id, enabled),
		today: () => session.zone.day().today(),
		languageOf: (ws) => session.workspaces.list.find((w) => w.id === ws)?.language ?? null,
		async setDictionaryOrder(ws, order) {
			await session.workspaces.setSettings(ws, { [DICTIONARY_ORDER_KEY]: [...order] });
		},
		// A workspace that already has its own General deck settings or hidden drills (one Setup did not make, or a
		// second run of Setup) keeps them: Setup only fills in what is not set yet, and rewrites what it wrote itself in
		// this run (back to step 4 and other goals).
		async saveCardTypes(ws, kinds) {
			if (!wroteCards.has(ws)) {
				const data = await getStudyData(session.study, ws);
				if (data.deckSettings?.[GENERAL_DECK_ID] !== undefined) return;
			}
			await saveDeckCardTypes(session.study, ws, GENERAL_DECK_ID, kinds);
			wroteCards.add(ws);
		},
		async setDrills(ws, shown) {
			const settings = session.workspaces.list.find((w) => w.id === ws)?.settings;
			if (!wroteDrills.has(ws) && settings !== undefined && PRACTICE_DRILLS_KEY in settings) return;
			await session.workspaces.setSettings(ws, drillsPatch(shown));
			wroteDrills.add(ws);
		},
		saveAppearance: (change) => app.theme.save(change),
		...given
	});

	let busy = $state(false);
	let error = $state('');
	let screenRef: AuthScreen | undefined = $state();

	// Step 1: the languages (one workspace each) and the app language.
	let installed = $state.raw<Language[] | null>(null);
	let languagesFailed = $state(false);
	let chosen = $state<string[]>([]);
	const appLanguages = SUPPORTED_LANGUAGES.map((code) => ({ value: code, label: autonym(code) }));
	let appLanguage = $state(getLanguage());
	// Every language of the server: a new account already has a workspace for each (the server's defaults); the
	// ones picked here are the ones Setup sets up, a missing one is made. The default workspaces of languages not
	// picked go while they hold nothing (unpickedDefaults); Setup never deletes one with anything in it.
	// A language without a dictionary is left out unless the learner has a workspace of it: the code languages (zh,
	// ja) are always known to the server, also where the administrator installed only Malay.
	const languages = $derived(
		installed === null
			? []
			: languageOptions(installed, session.workspaces.list).filter(
					(l) => l.hasDictionary || session.workspaces.list.some((ws) => ws.language === l.code)
				)
	);

	// Step 2: where each new workspace starts.
	type Start = { choice: StartChoice; upTo: string; levels: { value: string; label: string }[] | null };
	let starts = $state<Record<number, Start>>({});
	const mine = $derived(
		setup.workspaces.map((id) => session.workspaces.list.find((w) => w.id === id)).filter((w) => w !== undefined)
	);

	// Step 2: the language of the meanings, per workspace whose dictionaries offer more than one and that has no
	// dictionary order of its own (none: not asked). The session's installed dictionaries (loaded once a session).
	const dictionaries = $derived(session.dictionaries.list);
	let meanings = $state<Record<number, string>>({});
	// The workspaces whose order Setup itself wrote in this run, each with its stored order before that: after going
	// back they are asked again (from that order). Setup writes an order only for a choice made here, so `meanings`
	// still holds it then.
	let wrote = $state<Record<number, number[]>>({});
	const meaningOf = (ws: Workspace): string =>
		meanings[ws.id] ?? defaultMeaning(dictionaries, ws.language, getLanguage());
	const meaningWorkspace = (ws: Workspace): MeaningWorkspace => ({
		language: ws.language,
		storedOrder: wrote[ws.id] ?? dictionaryPrefs(ws).order
	});

	// Step 3: the daily goal and the reminder.
	let pace = $state(String(PACES.find((p) => p.default)?.minutes ?? 20));
	let remind = $state(false);

	// Step 4: the study modes of the chosen languages: the goals picked, the learner's own switches over them.
	const modes = $derived(
		setupModes(
			mine.map((w) => w.language),
			(id) => {
				const f = coreFeatures.find((c) => c.id === id);
				return f !== undefined && (f.appliesTo === undefined || mine.some((w) => f.appliesTo!(w.language)));
			}
		)
	);
	let goals = $state<Goal[]>([...DEFAULT_GOALS]);
	let own = $state<Record<string, boolean>>({});
	// An area the account already switched itself (a stored row: an account that comes back to Setup, or a server's
	// default profile) keeps that switch unless the learner changes it here, so the goals never flip a choice made
	// before. A stored Practice switch is always kept (Setup lists drills, not Practice itself). Taken once, before
	// Setup writes any: a switch this screen wrote is its own to rewrite (back to step 4 and other goals).
	let storedAreas = $state<Record<string, boolean> | null>(null);
	function takeStored(): void {
		if (storedAreas !== null || session.features.status !== 'ready') return;
		storedAreas = Object.fromEntries(
			session.features.account.filter((s) => s.updatedAt).map((s) => [`area:${s.id}`, s.enabled])
		);
	}
	$effect(takeStored);
	const ownModes = $derived({ ...storedAreas, ...own });
	let customising = $state(false);

	// Step 5: the look, from what is painted now; each change previewed until the step goes.
	const themeAllowed = $derived(session.permissions.can('changeTheme'));
	const looks = $derived(setupLooks(app.theme.themes));
	// What the learner picked here (null: untouched, so what is saved shows and nothing is written for it; the
	// appearance row loads after the screen, so it is read when shown, not once).
	let modeChosen = $state<ThemeMode | null>(null);
	let lookChosen = $state<string | null>(null);
	const themeMode = $derived(modeChosen ?? app.theme.appearance.mode);
	const look = $derived(lookChosen ?? lookOf(looks, app.theme.appearance));
	const lookChoice = $derived(
		lookChange(
			modeChosen !== null && modeChosen !== app.theme.appearance.mode ? modeChosen : null,
			lookChosen === null || lookChosen === lookOf(looks, app.theme.appearance)
				? null
				: (looks.find((l) => l.family === lookChosen) ?? null)
		)
	);

	const TITLES: Record<number, [MessageKey, MessageKey]> = {
		1: ['app.setup.languages.title', 'app.setup.languages.sub'],
		2: ['app.setup.start.title', 'app.setup.start.sub'],
		3: ['app.setup.goal.title', 'app.setup.goal.sub']
	};
	const PACE_LABEL: Record<(typeof PACES)[number]['id'], MessageKey> = {
		light: 'app.setup.goal.light',
		steady: 'app.setup.goal.steady',
		serious: 'app.setup.goal.serious'
	};

	// The server's languages, for its administrator (null: not read yet, or not an administrator).
	const admin = $derived(app.auth.user?.admin === true);
	let server = $state.raw<ServerLanguages | null>(null);
	let serverRead = $state(false);
	const serverStep = $derived(
		step === 1 && server !== null && (server.state === 'waiting' || server.state === 'running')
	);

	onMount(() => {
		if (admin) {
			getServerLanguages().then(
				(s) => {
					server = s;
					serverRead = true;
				},
				() => (serverRead = true) // the steps go on: the server's languages stay as they are
			);
		} else serverRead = true;
		listLanguages().then(
			(list) => (installed = list),
			() => (languagesFailed = true)
		);
	});

	// The levels of each new workspace's language (the first declarable scheme), once per workspace.
	$effect(() => {
		if (step !== 2) return;
		for (const ws of mine) {
			if (starts[ws.id] !== undefined) continue;
			starts[ws.id] = { choice: 'new', upTo: '', levels: null };
			deps.levelsOf(ws.language).then(
				(found) => {
					const levels =
						found === null
							? []
							: nonEmptyLevels(found.data.levels).map((l, i) => ({
									value: String(i + 1),
									label: l.name
								}));
					starts[ws.id] = {
						...starts[ws.id],
						levels,
						upTo: levels.length > 0 ? String(Math.min(2, levels.length)) : ''
					};
				},
				() => (starts[ws.id] = { ...starts[ws.id], levels: [] })
			);
		}
	});

	// The installed dictionaries, for the meaning choice, unless the session has them (a failure asks nothing: the
	// default order stays).
	$effect(() => {
		if (step === 2 && !session.dictionaries.loaded) void session.dictionaries.ready();
	});

	// Step 3's light or dark: every choice is previewed, and leaving the step (Back, Continue, another page) drops the preview:
	// saved, it is the appearance itself.
	$effect(() => {
		if (step !== 3 || !themeAllowed) return;
		const shown = applyChange(app.theme.appearance, lookChoice);
		// The store reads its own preview while painting: untracked, or this effect would depend on what it writes.
		untrack(() => app.theme.setPreview(shown));
		return () => untrack(() => app.theme.setPreview(null));
	});

	function startOptions(start: Start): { value: string; label: string; sub: string }[] {
		const out = [{ value: 'new', label: t('app.setup.start.new'), sub: t('app.setup.start.newSub') }];
		if (start.levels !== null && start.levels.length > 0) {
			out.push({ value: 'some', label: t('app.setup.start.some'), sub: t('app.setup.start.someSub') });
			out.push({ value: 'check', label: t('app.setup.start.check'), sub: t('app.setup.start.checkSub') });
		}
		return out;
	}

	async function next(): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		try {
			if (step === 1) {
				const writes = stepWrites({
					step: 1,
					languages: chosen,
					existing: session.workspaces.list.map((w) => w.language),
					appLanguage,
					currentAppLanguage: getLanguage()
				});
				const made = await runWrites(
					writes.filter((w) => w.kind !== 'appLanguage'),
					deps
				);
				const ids = chosen
					.map(
						(code) =>
							[...session.workspaces.list, ...made.created].find((w) => w.language.toLowerCase() === code)
								?.id
					)
					.filter((id): id is number => id !== undefined);
				if (ids[0] !== undefined) session.workspaces.select(ids[0]);
				// The languages not picked go from the switcher: the server's default workspace of each, while it
				// holds nothing. Best effort: one that cannot be checked or deleted stays (Settings deletes it).
				for (const w of unpickedDefaults(session.workspaces.list, ids)) {
					try {
						await deps.deleteIfEmpty(w.id);
					} catch {
						// Kept: it holds something, or the server could not be reached.
					}
				}
				const order = pickedFirst(
					session.workspaces.list.map((w) => w.id),
					ids
				);
				// Best effort: the order only decides what another device opens first.
				if (order !== null) await session.workspaces.setOrder(order).catch(() => {});
				await goto(setupHref({ step: 2, workspaces: ids, check: [] }), { replace: true });
				const language = writes.find((w) => w.kind === 'appLanguage');
				// The app reloads in the new language and opens step 2 again.
				if (language?.kind === 'appLanguage') await deps.setAppLanguage(language.language);
			} else if (step === 2) {
				const list = mine.map((w) => ({
					workspace: w.id,
					choice: starts[w.id]?.choice ?? 'new',
					upTo: Number(starts[w.id]?.upTo || 0)
				}));
				const orders = mine.flatMap((w) => {
					if (!asksMeaning(dictionaries, meaningWorkspace(w))) return [];
					const now = { language: w.language, storedOrder: dictionaryPrefs(w).order };
					const order = meaningStep(dictionaries, now, wrote[w.id], meaningOf(w), getLanguage());
					return order === null
						? []
						: [{ workspace: w.id, order, reset: order.length === 0, before: now.storedOrder }];
				});
				await runWrites(stepWrites({ step: 2, starts: list, meanings: orders }), deps);
				for (const o of orders) wrote[o.workspace] ??= [...o.before];
				await goto(
					setupHref({
						step: 3,
						workspaces: setup.workspaces,
						check: list.filter((s) => s.choice === 'check').map((s) => s.workspace)
					})
				);
			} else {
				// One screen, three writes in their old order: the goal and reminder, the study modes, light or dark.
				await runWrites(
					stepWrites({
						step: 3,
						workspaces: setup.workspaces,
						minutes: Number(pace),
						remind: shell && remind
					}),
					deps
				);
				// Only a change of an area is written, so the account's switches must be known (not every one read as on).
				if (session.features.status !== 'ready') await session.features.load();
				if (session.features.status !== 'ready') throw new Error('feature switches not loaded');
				takeStored();
				// Without an AI key the AI drills are not offered (SetupModes), so they keep Practice on no more. With the
				// screen's AI switch off the key does not matter: the status is not asked.
				const aiKey = aiModeOn(ownModes) ? await session.ai.whenSettled() : false;
				const choice = modeChoice(modes, goals, ownModes, aiKey);
				const current: Record<string, boolean> = {};
				for (const id of Object.keys(choice.areas)) current[id] = featureEnabled(id, session.features.account);
				await runWrites(
					stepWrites({
						step: 4,
						areas: choice.areas,
						current,
						cardTypes: choice.cardTypes,
						workspaces: mine.map((w) => ({ workspace: w.id, drills: choice.drills(w.language) }))
					}),
					deps
				);
				const change = themeAllowed ? lookChoice : null;
				await runWrites(stepWrites({ step: 5, change }), deps);
				const end = endTarget(setup);
				if (end.workspace !== null) session.workspaces.select(end.workspace);
				await goto(end.href);
			}
			await screenRef?.focusTitle();
		} catch (err) {
			error = errorText(err, t('app.setup.failed'));
		} finally {
			busy = false;
		}
	}

	const back = $derived(
		step === 1
			? { href: '/', label: t('common.action.back') }
			: { href: setupHref({ ...setup, step: step - 1 }), label: t('common.action.back') }
	);
	const canGo = $derived(step === 1 ? chosen.length > 0 : true);
</script>

{#if serverStep && server !== null}
	<SetupServer initial={server} ondone={() => reloadPage()} />
{:else}
	<AuthScreen bind:this={screenRef} title={t(TITLES[step][0])} sub={t(TITLES[step][1])} {back}>
		{#snippet bar()}
			<ProgressLine
				label={t('app.setup.progress')}
				value={step}
				max={LAST_STEP}
				steps
				dots
				text={t('app.setup.stepOf', { n: step, total: LAST_STEP })}
			/>
		{/snippet}

		{#if step === 1}
			{#if languagesFailed}
				<p class="error" role="alert">{t('app.workspaces.create.languagesFailed')}</p>
			{:else if installed === null || !serverRead}
				<Skeleton shape="grid" count={2} label={t('common.loading')} />
			{:else if languages.length === 0}
				<p class="hint">{t('app.workspaces.create.nothingInstalled')}</p>
			{:else}
				<div class="tiles" role="group" aria-label={t('app.setup.languages.title')}>
					{#each languages as l (l.code)}
						<CheckTile
							label={l.hasDictionary
								? l.label
								: t('app.workspaces.create.noDictionary', { language: l.label })}
							checked={chosen.includes(l.code)}
							onchange={(c) => (chosen = c ? [...chosen, l.code] : chosen.filter((x) => x !== l.code))}
						>
							{#snippet lead()}<Flag code={l.code} size={34} decorative />{/snippet}
						</CheckTile>
					{/each}
				</div>
				<p class="hint">{t('app.setup.languages.note')}</p>
			{/if}
			<section aria-labelledby="setup-app-language">
				<SectionHeading id="setup-app-language" text={t('app.setup.languages.appLanguage')} />
				<InlineChoice
					label={t('app.setup.languages.appLanguage')}
					hideLabel
					bind:value={appLanguage}
					options={appLanguages}
				/>
			</section>
		{:else if step === 2}
			{#each mine as ws (ws.id)}
				{@const start = starts[ws.id]}
				{@const glosses = asksMeaning(dictionaries, meaningWorkspace(ws))
					? glossChoices(dictionaries, ws.language)
					: []}
				<section class="start" aria-labelledby="setup-start-{ws.id}">
					<h2 id="setup-start-{ws.id}" class="language">
						<Flag code={ws.language} size={20} decorative />{languageLabel(ws.language)}
					</h2>
					{#if start === undefined || start.levels === null}
						<Skeleton shape="rows" count={2} label={t('common.loading')} />
					{:else}
						<RadioList
							label={t('app.setup.start.where', { language: languageLabel(ws.language) })}
							value={start.choice}
							options={startOptions(start)}
							onchange={(v) => (starts[ws.id] = { ...start, choice: v as StartChoice })}
						/>
						{#if start.choice === 'some' && start.levels.length > 0}
							<InlineChoice
								label={t('app.setup.start.upTo')}
								value={start.upTo}
								options={start.levels}
								onchange={(v) => (starts[ws.id] = { ...start, upTo: v })}
							/>
							<p class="hint">
								{t('app.setup.start.knownNote', {
									level: start.levels.find((l) => l.value === start.upTo)?.label ?? ''
								})}
							</p>
						{/if}
					{/if}
					{#if glosses.length > 1}
						<SectionHeading id="setup-meanings-{ws.id}" level={3} text={t('app.setup.start.meaningsIn')} />
						<RadioList
							label={t('app.setup.start.meaningsOf', { language: languageLabel(ws.language) })}
							value={meaningOf(ws)}
							options={glosses.map((code) => ({ value: code, label: languageName(code) }))}
							onchange={(v) => (meanings[ws.id] = v)}
						/>
						<p class="hint">{t('app.setup.start.meaningsNote')}</p>
					{/if}
				</section>
			{/each}
		{:else}
			<RadioList
				label={t('app.setup.goal.title')}
				bind:value={pace}
				options={PACES.map((p) => ({
					value: String(p.minutes),
					label: t(PACE_LABEL[p.id], { minutes: p.minutes })
				}))}
			/>
			{#if shell}
				<section aria-labelledby="setup-reminder">
					<SectionHeading id="setup-reminder" text={t('app.setup.goal.reminder')} />
					<SwitchRow
						label={t('app.setup.goal.remindAt', { time: DEFAULT_TIME })}
						sub={t('app.setup.goal.remindSub')}
						bind:checked={remind}
					/>
				</section>
			{/if}
			<section aria-labelledby="setup-modes">
				<SectionHeading id="setup-modes" text={t('app.setup.modes.title')} />
				<p class="hint">{t('app.setup.modes.sub')}</p>
				<SetupModes {modes} bind:goals bind:own={() => ownModes, (v) => (own = v)} bind:open={customising} />
			</section>
			<section aria-labelledby="setup-look">
				<SectionHeading id="setup-look" text={t('app.setup.look.title')} />
				<p class="hint">{t('app.setup.look.sub')}</p>
				<SetupLook
					{looks}
					modeOnly
					bind:mode={() => themeMode, (v) => (modeChosen = v)}
					bind:look={() => look, (v) => (lookChosen = v)}
					allowed={themeAllowed}
					loaded={app.theme.themesLoaded}
				/>
			</section>
		{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		{#snippet footer()}
			<Button variant="primary" wide {busy} disabled={!canGo} onclick={next}>
				{step === LAST_STEP ? t('app.setup.finish') : t('common.action.continue')}
			</Button>
		{/snippet}
	</AuthScreen>
{/if}

<style>
	.tiles {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}
	.hint {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		line-height: var(--line-body);
		color: var(--readable-muted);
	}
	.start {
		display: grid;
		gap: var(--space-2);
	}
	.language {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
		font-size: var(--font-size-m);
		font-weight: var(--weight-heavy);
	}
	.error {
		margin: 0;
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
		color: var(--readable-bad);
	}
</style>
