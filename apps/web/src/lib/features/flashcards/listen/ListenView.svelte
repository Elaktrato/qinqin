<script lang="ts">
	// Hands-free listening (/flashcards/listen): the workspace's due words read out one after the other (the word, a
	// pause to answer in the head, the meaning in its own language, optionally the word again and an example
	// sentence), for studying while walking or cooking. Big play, pause, next and previous buttons, the lock-screen
	// controls (mediaControls.ts), the screen kept on while it plays. Nothing is graded (runner.svelte.ts). A few new
	// words from the course or the Starter set are introduced and, once heard, left as new cards (newWords.ts).
	import { untrack } from 'svelte';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { keepAwake } from '#lib/native/awake.ts';
	import { nativeSpeech } from '#lib/native/speech.ts';
	import { settingsHref } from '#lib/settings/tabs.ts';
	import { Button, IconButton, PageHead, Select, SwitchRow } from '#lib/ui/index.ts';
	import WorkspaceLabel from '#lib/workspace/WorkspaceLabel.svelte';
	import { voiceReady } from '../cards/listening';
	import { flashcardsHref } from '../route';
	import { loadListenItems, prepareListenWord, sayWith } from './loadPlaylist';
	import { addNewWordCard, loadNewWords } from './newWords';
	import { listenStorage, loadListenPrefs, saveListenPrefs, type ListenPrefs } from './listenPrefs';
	import { bindMediaControls } from './mediaControls';
	import { LISTEN_LENGTHS, NEW_WORD_COUNTS, sessionPlaylist, type ListenItem, type NewWord } from './playlist';
	import { ANSWER_PAUSES, ListenRunner, type ListenPhase } from './runner.svelte';

	const app = useApp();
	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	// The words are read again only when the workspace changes, not when its object is replaced (a settings write).
	const workspaceId = $derived(session.workspaces.current?.id);

	const storage = listenStorage();
	let prefs = $state<ListenPrefs>(loadListenPrefs(storage));
	$effect(() => saveListenPrefs(storage, $state.snapshot(prefs)));

	/** The reviewed words; null while the cards are read. */
	let reviewed = $state.raw<ListenItem[] | null>(null);
	/** The new words a session may introduce: read apart, so the reviewed words never wait for them. */
	let fresh = $state.raw<NewWord[]>([]);
	/** The new words of this page whose card was written: each is written once, whatever sessions play it again. */
	let written = new Set<number>();
	/** The session the setup would start: its playlist, and how many words and new words it has. */
	const planned = $derived.by(() => {
		if (reviewed === null) return null;
		const list = sessionPlaylist({ reviewed, fresh }, prefs.length, prefs.newWords);
		const intros = list.filter((item) => item.fresh?.step === 'intro').length;
		return { list, count: list.length - intros, fresh: intros };
	});
	let loadError = $state('');
	let runner = $state<ListenRunner | null>(null);
	/** Set when the study language has no voice at all on this device and server. */
	let silent = $state(false);

	$effect(() => {
		const id = workspaceId;
		const language = untrack(() => session.workspaces.current?.language);
		if (id === undefined || language === undefined) return;
		let live = true;
		reviewed = null;
		fresh = [];
		written = new Set();
		loadError = '';
		// A workspace switch ends the session that was open (untracked: starting one must not reload the words).
		untrack(() => runner?.stop());
		runner = null;
		loadListenItems(session, id, LISTEN_LENGTHS[LISTEN_LENGTHS.length - 1]).then(
			(got) => {
				if (live) reviewed = got;
			},
			(err) => {
				if (live) loadError = errorText(err, t('flashcards.listen.loadFailed'));
			}
		);
		// Read even when the learner chose none, so the choice still shows: new words only add to the session.
		loadNewWords(session, { id, language }, NEW_WORD_COUNTS[NEW_WORD_COUNTS.length - 1]).then(
			(got) => {
				if (live) fresh = got;
			},
			() => {}
		);
		return () => {
			live = false;
		};
	});

	/**
	 * checkVoice sets `silent` when no voice can say the study language: not the AI voice, not the server's natural
	 * voice, and no device voice (or the workspace switched it off). Recordings may still play.
	 */
	async function checkVoice(lang: string, deviceVoice: boolean): Promise<void> {
		silent = false;
		if (session.aiVoice.on && app.offline.online) return;
		if (session.naturalVoice.mayTry(lang)) await session.naturalVoice.getSpeechStatus().catch(() => undefined);
		if (session.naturalVoice.usable(lang)) return;
		silent = !deviceVoice || !(await voiceReady(lang));
	}

	/**
	 * unlockSpeech: Safari on iOS speaks only after an utterance started inside a tap, and the first word is said only
	 * after its entry has loaded: an empty utterance in the tap itself lets the later ones through. Not in the shell,
	 * whose voice is Android's own.
	 */
	function unlockSpeech(): void {
		if (nativeSpeech() !== null || typeof speechSynthesis === 'undefined') return;
		if (typeof SpeechSynthesisUtterance === 'undefined') return;
		try {
			speechSynthesis.speak(new SpeechSynthesisUtterance(''));
		} catch {
			// no speech here: the voices that remain still play
		}
	}

	function start(): void {
		const ws = workspace;
		if (!ws || !planned || planned.list.length === 0) return;
		const chosen = planned.list;
		const online = () => app.offline.online;
		runner?.stop();
		runner = new ListenRunner(
			chosen,
			{
				prepare: (item) => prepareListenWord(session, online(), ws.id, item),
				say: (request) => sayWith(session, online(), request),
				silence: () => session.player.stop(),
				sleep: (ms, signal) =>
					new Promise<void>((resolve) => {
						if (signal.aborted) return resolve();
						const onAbort = () => {
							clearTimeout(timer);
							resolve();
						};
						const timer = setTimeout(() => {
							signal.removeEventListener('abort', onAbort);
							resolve();
						}, ms);
						signal.addEventListener('abort', onAbort, { once: true });
					}),
				// A new word heard to the end of its introduction stays as a new card, once; offline the write waits in
				// the outbox. A failed write is not retried: the word comes up again in a later session.
				heard: (item) => {
					const word = item.fresh?.step === 'intro' ? item.fresh.word : null;
					if (word === null || written.has(word.entryId)) return;
					written.add(word.entryId);
					void addNewWordCard(session, ws.id, word).catch(() => {});
				}
			},
			() => prefs
		);
		runner.play();
		// After play: starting the runner stops the player, which would cancel the unlocking utterance.
		unlockSpeech();
		void checkVoice(ws.language, readAudioSettings(ws.settings).deviceVoice);
	}

	const playing = $derived(runner?.status === 'playing' || runner?.status === 'loading');
	const current = $derived(runner?.current ?? null);
	const phase = $derived<ListenPhase>(runner?.phase ?? 'word');
	/** A new word's introduction. */
	const introducing = $derived(current?.item.fresh?.step === 'intro');
	/** The meaning shows once the answer pause is over. */
	const meaningShown = $derived(phase !== 'word' && phase !== 'answer');

	// The screen stays on while it plays.
	$effect(() => {
		if (!playing) return;
		return keepAwake();
	});

	// The lock-screen and headset controls, bound while a session is open.
	$effect(() => {
		const r = runner;
		if (r === null) return;
		const controls = bindMediaControls({
			play: () => r.play(),
			pause: () => r.pause(),
			next: () => r.next(),
			previous: () => r.previous()
		});
		$effect(() => {
			controls.show(r.current?.written ?? '', t('flashcards.title.listen'), playing);
		});
		return () => controls.release();
	});

	// Leaving the page leaves no sound behind.
	$effect(() => () => untrack(() => runner?.stop()));

	const PHASE_LABELS: Record<ListenPhase, MessageKey> = {
		word: 'flashcards.listen.phase.word',
		answer: 'flashcards.listen.phase.answer',
		meaning: 'flashcards.listen.phase.meaning',
		again: 'flashcards.listen.phase.again',
		sentence: 'flashcards.listen.phase.sentence',
		translation: 'flashcards.listen.phase.translation',
		gap: 'flashcards.listen.phase.gap'
	};
</script>

<div class="listen">
	<PageHead
		title={t('flashcards.title.listen')}
		back={flashcardsHref({ view: 'list' })}
		backLabel={t('flashcards.title.decks')}
	>
		{#snippet actions()}
			{#if workspace}<WorkspaceLabel {workspace} list={session.workspaces.list} size={18} />{/if}
		{/snippet}
	</PageHead>
	{#if !workspace}
		<p class="hint">{t('flashcards.listen.chooseWorkspace')}</p>
	{:else if loadError}
		<p class="error" role="alert">{loadError}</p>
	{:else if planned === null}
		<p class="hint" role="status">{t('flashcards.listen.loading')}</p>
	{:else if reviewed !== null && reviewed.length === 0 && fresh.length === 0}
		<p class="hint">{t('flashcards.listen.empty')}</p>
	{:else if runner === null}
		<!-- No reviewed word yet and new words switched off: say so, the choice that turns them on stays. -->
		<p class="hint">{t(planned.list.length === 0 ? 'flashcards.listen.empty' : 'flashcards.listen.intro')}</p>
		<div class="choices">
			<Select
				label={t('flashcards.listen.pause')}
				value={String(prefs.pause)}
				onchange={(e) => (prefs.pause = Number(e.currentTarget.value))}
				options={ANSWER_PAUSES.map((s) => ({
					value: String(s),
					label: t('flashcards.listen.seconds', { count: s })
				}))}
			/>
			<Select
				label={t('flashcards.listen.length')}
				value={String(prefs.length)}
				onchange={(e) => (prefs.length = Number(e.currentTarget.value))}
				options={LISTEN_LENGTHS.map((n) => ({
					value: String(n),
					label: t('flashcards.listen.words', { count: n })
				}))}
			/>
			{#if fresh.length > 0}
				<Select
					label={t('flashcards.listen.newWords')}
					value={String(prefs.newWords)}
					onchange={(e) => (prefs.newWords = Number(e.currentTarget.value))}
					options={NEW_WORD_COUNTS.map((n) => ({
						value: String(n),
						label:
							n === 0 ? t('flashcards.listen.newWordsNone') : t('flashcards.listen.words', { count: n })
					}))}
				/>
			{/if}
			<SwitchRow label={t('flashcards.listen.repeatWord')} bind:checked={prefs.repeatWord} />
			<SwitchRow
				label={t('flashcards.listen.sentences')}
				sub={t('flashcards.listen.sentencesSub')}
				bind:checked={prefs.sentences}
			/>
		</div>
		{#if planned.fresh > 0}
			<p class="hint" data-testid="listen-new-note">{t('flashcards.listen.newNote', { count: planned.fresh })}</p>
		{/if}
		<p class="hint">{t('flashcards.listen.screenNote')}</p>
		<Button variant="primary" wide onclick={start} disabled={planned.list.length === 0} data-testid="listen-start">
			{t('flashcards.listen.start', { count: planned.count })}
		</Button>
	{:else if runner.status === 'done'}
		<p class="done" role="status">{t('flashcards.listen.done', { count: runner.heard })}</p>
		<div class="row">
			<Button onclick={() => runner?.play()}>{t('flashcards.listen.again')}</Button>
			<Button variant="plain" href={flashcardsHref({ view: 'list' })}>{t('flashcards.listen.finish')}</Button>
		</div>
	{:else}
		{#if silent}
			<p class="error" role="alert">
				{t('flashcards.listen.noVoice', { language: languageLabel(workspace.language) })}
				<a href={settingsHref('sound')}>{t('settings.screens.sound')}</a>
			</p>
		{/if}
		<section class="now" aria-live="polite" data-testid="listen-now">
			<p class="progress">
				{t('flashcards.listen.progress', { n: runner.index + 1, total: runner.items.length })}
			</p>
			{#if current}
				<p class="word" lang={current.word.lang}>{current.written}</p>
				<p class="meaning" lang={current.meaning?.lang} class:hidden={!meaningShown}>
					{meaningShown ? (current.meaning?.text ?? '') : ''}
				</p>
				<p class="phase">
					{t(introducing && phase === 'word' ? 'flashcards.listen.phase.new' : PHASE_LABELS[phase])}
				</p>
			{:else}
				<p class="phase">{t('flashcards.listen.loadingWord')}</p>
			{/if}
		</section>
		<div class="controls">
			<IconButton
				label={t('flashcards.listen.previous')}
				icon="back"
				size="l"
				onclick={() => runner?.previous()}
			/>
			<IconButton
				label={playing ? t('flashcards.listen.pauseButton') : t('flashcards.listen.play')}
				icon={playing ? 'pause' : 'play'}
				tone="soft"
				size="l"
				data-testid="listen-toggle"
				onclick={() => runner?.toggle()}
			/>
			<IconButton label={t('flashcards.listen.next')} icon="forward" size="l" onclick={() => runner?.next()} />
		</div>
		<div class="row">
			<Button variant="plain" onclick={() => runner?.stop()} href={flashcardsHref({ view: 'list' })}>
				{t('flashcards.listen.finish')}
			</Button>
		</div>
	{/if}
</div>

<style>
	.listen {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.choices {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}

	.now {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		padding-block: var(--space-5);
		text-align: center;
	}

	.progress,
	.phase {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.word {
		font-size: var(--font-size-xxl);
		font-weight: 700;
		line-height: 1.2;
		overflow-wrap: anywhere;
	}

	.meaning {
		min-height: 1.5em;
		font-size: var(--font-size-l);
	}

	.meaning.hidden {
		visibility: hidden;
	}

	.controls {
		display: flex;
		justify-content: center;
		align-items: center;
		gap: var(--space-5);
	}

	.row {
		display: flex;
		justify-content: center;
		gap: var(--space-3);
	}

	.done {
		text-align: center;
		padding-block: var(--space-5);
	}
</style>
