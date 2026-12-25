<script lang="ts">
	import { isImeKey } from '#lib/ui/ime.ts';
	// One conversation with the partner (#185). The learner's messages show the
	// journal's corrections (ReviewText marks; the margin on a wide screen, the
	// shared bottom sheet on a phone); the partner's replies are lookup
	// paragraphs with the reader's popup ("+" adds a word to a deck). Save turns
	// the conversation into a journal entry, Discard deletes it. Logic: talk.ts.
	import { t } from '#lib/i18n/index.ts';
	import { goto } from '$app/navigation';
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { PHONE_MEDIA_QUERY } from '#lib/frame/breakpoint.ts';
	import { Button, ChatThread, ConfirmSheet, Field, IconButton, PageHead, StateNote } from '#lib/ui/index.ts';
	import PopupStackView from '#lib/features/reader/PopupStackView.svelte';
	import { LookupController } from '#lib/features/reader/useLookup.svelte.ts';
	import { recordLookup } from '#lib/lookups/sink.ts';
	import { newUlid } from '#lib/events/ulid.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiErrorView } from '../aiErrors';
	import { answeredBy } from '../answeredBy';
	import CorrectionSheet from '../CorrectionSheet.svelte';
	import JournalMargin from '../JournalMargin.svelte';
	import ReviewText from '../ReviewText.svelte';
	import { journalEntriesFor } from '../journalEntries.svelte';
	import { loadProviderNames } from '../providerNames';
	import { journalHref } from '../route';
	import { getJournalSettings, recordJournalEvent } from '../store';
	import { LIMITS, discardConversation, getConversation, saveConversation, sendTurn } from './conversations';
	import {
		conversationCorrections,
		isFull,
		lastAnswer,
		levelLabel,
		runTurn,
		saveAsEntry,
		sendableText,
		turnErrorText,
		turnGate
	} from './talk';
	import type { Conversation } from './types';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import PlayButton from '#lib/components/PlayButton.svelte';
	import { activate } from '#lib/audio/button.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import SpeakReply from './SpeakReply.svelte';
	import { romanisationsOf } from '#lib/languages/romanisation.ts';
	import { askFollowup, getFollowups, markNotMistake } from '../followups/api';
	import { hidesRomanisation } from '../followups/followups';
	import { FollowupsState, type AskContext } from '../followups/followupsState.svelte';
	const session = useSession();
	const romanisation = useRomanisation();

	let {
		workspaceId,
		id,
		studyLang,
		aiAvailable
	}: { workspaceId: number; id: string; studyLang: string; aiAvailable: boolean | null } = $props();

	const ws = untrack(() => workspaceId);
	const aborter = new AbortController();
	onDestroy(() => aborter.abort());

	// The follow-up questions about the corrections (#298), for this conversation.
	const followups = untrack(
		() =>
			new FollowupsState(
				{
					load: () => getFollowups(ws, 'conversation', id),
					ask: (body, signal) => askFollowup(ws, 'conversation', id, body, signal),
					mark: (annotationId, on) => markNotMistake(ws, 'conversation', id, annotationId, on),
					newTurnId: newUlid,
					hideRomanisation: () =>
						hidesRomanisation(romanisationsOf(studyLang), (type) => romanisation.shows(type))
				},
				'conversation',
				id
			)
	);
	onDestroy(() => followups.dispose());

	let conversation = $state<Conversation | null>(null);
	let status = $state<'loading' | 'ready' | 'gone' | 'error'>('loading');
	let text = $state('');
	let busy = $state(false);
	let live = $state('');
	let failure = $state<{ text: string; settingsLink: boolean } | null>(null);
	// The id of the turn being sent; a retry of the same message reuses it, so
	// the server answers a turn it already stored instead of a second AI call.
	let pendingTurn: string | null = null;
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	let actionError = $state('');
	let confirmingDiscard = $state(false);
	let saving = $state(false);
	let explanationLang = $state('en');
	let names = $state<Map<string, string> | null>(null);
	let openId = $state<string | null>(null);
	let phone = $state(false);
	let sheet = $state(false);
	let container = $state<HTMLElement | null>(null);
	// The message in the field was spoken (SpeakReply): the partner's answer to it is read aloud.
	let spokenTurn = false;
	let aloud = false;
	// A reply written down while a message was being sent: it goes into the field once the send is over.
	let queued: string | null = null;
	// The microphone is open (SpeakReply): an answer read aloud now would be recorded into the take.
	let listening = $state(false);
	$effect(() => {
		if (!text.trim()) spokenTurn = false;
	});
	const deviceVoice = $derived(readAudioSettings(session.workspaces.current?.settings).deviceVoice);
	let marks: Record<number, { focusAnnotation(id: string): Promise<void> } | undefined> = $state({});

	const messages = $derived(conversation?.messages ?? []);
	const headTitle = $derived(
		conversation ? conversation.topic || t('journal.talk.untitled') : t('journal.talk.title')
	);
	const corrections = $derived(conversationCorrections(messages));
	const sheetCorrections = $derived(corrections.list.filter((c) => c.state === 'placed'));
	/** The learner message an annotation (m<seq>a<n>) belongs to. */
	function messageTextOf(annotationId: string): string {
		const seq = Number(/^m(\d+)a/.exec(annotationId)?.[1]);
		return messages.find((m) => m.seq === seq)?.text ?? '';
	}
	const askContext = $derived<AskContext>({
		state: followups,
		textOf: messageTextOf,
		available: aiAvailable,
		providerNames: names
	});
	const full = $derived(isFull(messages));
	const gate = $derived(turnGate({ available: aiAvailable, opened: messages.length > 0, full, busy, text }));
	const answer = $derived(lastAnswer(messages));
	const answerLine = $derived(
		answer
			? answeredBy(answer.model, answer.provider ? (names?.get(answer.provider) ?? answer.provider) : undefined)
			: ''
	);
	// One lookup paragraph per partner message: data-p is the message's index.
	const partnerTexts = $derived(messages.map((m) => (m.role === 'partner' ? m.text : '')));

	const lookup = new LookupController({
		container: () => container,
		lang: () => studyLang,
		textLang: () => studyLang,
		runsOf: (p) => [{ text: partnerTexts[p] ?? '' }],
		onLookup: (entryId) => recordLookup(session.lookups.recorder, ws, { entryId, source: 'reader' }),
		// The kept dictionaries answer when the server cannot be reached (#455).
		offline: session.offlineDictionaries.lookupFor(() => session.user)
	});
	$effect(() => lookup.attach());
	$effect(() => {
		const el = container;
		if (!el) return;
		return lookup.listen(el);
	});

	onMount(() => {
		void loadProviderNames(session.caches.providerNames).then((m) => (names = m));
		getJournalSettings(ws).then(
			(s) => (explanationLang = s.explanationLanguage),
			() => {}
		);
		getConversation(ws, id).then(
			(c) => {
				conversation = c;
				status = c === null ? 'gone' : 'ready';
				if (c !== null) void followups.load();
			},
			() => (status = 'error')
		);
		if (typeof matchMedia !== 'function') return;
		const mq = matchMedia(PHONE_MEDIA_QUERY);
		phone = mq.matches;
		const change = (event: MediaQueryListEvent): void => {
			phone = event.matches;
		};
		mq.addEventListener?.('change', change);
		return () => mq.removeEventListener?.('change', change);
	});

	async function send(event?: SubmitEvent): Promise<void> {
		event?.preventDefault();
		if (!conversation || !gate.enabled) return;
		busy = true;
		failure = null;
		live = t('journal.talk.thinking');
		lookup.close();
		const turnId = (pendingTurn ??= newUlid());
		const r = await runTurn(
			{ send: (s, tid) => sendTurn(ws, id, s, tid, aborter.signal), reload: () => getConversation(ws, id) },
			sendableText(text),
			turnId,
			{ signal: aborter.signal, onWaiting: () => (live = t('journal.talk.waiting')) }
		);
		if (aborter.signal.aborted) return;
		busy = false;
		const later = queued;
		queued = null;
		if (r.gone) {
			status = 'gone';
			live = '';
		} else if (r.conversation) {
			conversation = r.conversation;
			pendingTurn = null;
			text = '';
			const reply = [...r.conversation.messages].reverse().find((m) => m.role === 'partner');
			live = reply ? t('journal.talk.partnerSaid', { text: reply.text }) : t('journal.talk.answered');
			if (reply && spokenTurn && !listening) void readAloud(reply.text);
			spokenTurn = false;
		} else {
			failure = { text: turnErrorText(r.error), settingsLink: aiErrorView(r.error, 'ideas').settingsLink };
			live = '';
		}
		if (later) {
			void heard(later);
			return;
		}
		await tick();
		if (document.activeElement === document.body) field?.focus();
	}

	/** readAloud: the partner's answer to a spoken reply, in the voices a play button uses (clips aside). */
	async function readAloud(reply: string): Promise<void> {
		aloud = true;
		await activate(
			session.player,
			{
				clips: [],
				speakText: reply,
				deviceVoice,
				ai: session.aiVoice.on,
				natural: session.naturalVoice.usable(studyLang)
			},
			studyLang
		).finally(() => (aloud = false));
	}

	/** joinSaid: more words after what is there; Chinese and Japanese are written without a space between. */
	function joinSaid(before: string, said: string): string {
		return /^(zh|ja)\b/i.test(studyLang) ? `${before}${said}` : `${before} ${said}`;
	}

	/** playName: a reply's play button is named by its start, so a list of buttons tells the replies apart. */
	function playName(reply: string): string {
		const chars = Array.from(reply.trim());
		return chars.length > 24 ? `${chars.slice(0, 24).join('')}…` : chars.join('');
	}

	/** heard: a spoken reply goes into the field (after what is typed there), to be read and sent. */
	async function heard(said: string): Promise<void> {
		if (busy) {
			queued = queued ? joinSaid(queued, said) : said;
			return;
		}
		const typed = text.trimEnd();
		text = typed ? joinSaid(typed, said) : said;
		spokenTurn = true;
		await tick();
		field?.focus();
	}

	// Leaving the page must not leave the answer playing.
	onDestroy(() => {
		if (aloud) session.player.stop();
	});

	function keydown(event: KeyboardEvent): void {
		// Ctrl or Cmd + Enter sends; Enter alone is a new line (a phone keyboard has no modifier).
		if (event.key === 'Enter' && (event.ctrlKey || event.metaKey) && !isImeKey(event)) void send();
	}

	function openCorrection(next: string | null): void {
		openId = next;
		if (next === null) return;
		if (phone) sheet = true;
		else {
			const seq = Number(/^m(\d+)a/.exec(next)?.[1]);
			void marks[seq]?.focusAnnotation(next);
		}
	}

	async function save(): Promise<void> {
		if (saving) return;
		saving = true;
		actionError = '';
		try {
			const entry = await saveAsEntry({
				save: () => saveConversation(ws, id, newUlid(), session.zone.day().today(Date.now())),
				upsert: (e) => journalEntriesFor(session.caches.journalEntries, ws).upsert(e),
				record: (entryId) => recordJournalEvent(session.events, ws, entryId, new Date())
			});
			await goto(entry ? journalHref({ view: 'entry', id: entry.id }) : journalHref({ view: 'list' }));
		} catch (err) {
			actionError = errorText(err, t('journal.talk.saveFailed'));
		} finally {
			saving = false;
		}
	}

	async function discard(): Promise<void> {
		actionError = '';
		try {
			await discardConversation(ws, id);
			await goto(journalHref({ view: 'talk' }));
		} catch (err) {
			actionError = errorText(err, t('journal.talk.discardFailed'));
		}
	}
</script>

<div class="conversation-grid">
	<div class="chat">
		<PageHead
			title={headTitle}
			lang={conversation?.topic ? studyLang : undefined}
			back={journalHref({ view: 'talk' })}
			backLabel={t('journal.talk.back')}
		/>
		{#if status === 'loading'}
			<p role="status">{t('journal.talk.loading')}</p>
		{:else if status === 'error'}
			<StateNote kind="error" layout="inline" text={t('journal.talk.loadFailed')} />
		{:else if status === 'gone' || conversation === null}
			<StateNote kind="not-found" layout="inline" text={t('journal.talk.gone')} />
		{:else}
			<p class="meta">
				{levelLabel(conversation.level)} · {t('journal.talk.count', {
					count: messages.length,
					max: LIMITS.messages
				})}{#if answerLine}
					· {answerLine}{/if}
			</p>
			{#if messages.some((m) => m.role === 'partner')}<p class="hint">{t('journal.talk.lookupHint')}</p>{/if}

			<!-- #362 part 2 (JournalTalk board): the library's chat thread with a block body — the partner's reply a
			     lookup paragraph (data-p is the message's index), your message with its correction marks. -->
			<div class="messages" bind:this={container}>
				<ChatThread
					block
					label={t('journal.talk.listLabel')}
					messages={messages.map((m) => ({
						id: m.seq,
						who: m.role === 'partner' ? t('journal.talk.partner') : t('journal.talk.you'),
						text: m.text,
						mine: m.role !== 'partner',
						lang: studyLang
					}))}
				>
					{#snippet body(message)}
						{@const m = messages.find((x) => x.seq === message.id)}
						{#if m && m.role === 'partner'}
							<p class="text" lang={studyLang} data-p={messages.indexOf(m)}>
								<span data-r="0">{m.text}</span>
							</p>
							<span class="play">
								<PlayButton
									clips={[]}
									speakText={m.text}
									lang={studyLang}
									{deviceVoice}
									label={playName(m.text)}
								/>
							</span>
						{:else if m}
							<ReviewText
								bind:this={marks[m.seq]}
								text={m.text}
								placed={corrections.placed.get(m.seq) ?? []}
								annotations={m.annotations}
								{openId}
								onopen={openCorrection}
								{studyLang}
							/>
						{/if}
					{/snippet}
				</ChatThread>
			</div>

			{#if phone && sheetCorrections.length > 0}
				<Button variant="plain" onclick={() => openCorrection(sheetCorrections[0].annotation.id)}>
					{t('journal.talk.openCorrections', { count: sheetCorrections.length })}
				</Button>
			{/if}

			{#if aiAvailable !== true}
				<!-- Without an AI key the conversation stays readable and can be saved; nothing more is sent. While the
				     AI is not known yet (null) Begin, the composer and SpeakReply stay out, so none of them flashes. -->
			{:else if messages.length === 0}
				<Button
					variant="primary"
					wide
					onclick={() => send()}
					disabled={!gate.enabled}
					aria-describedby={gate.hint ? 'turn-hint' : undefined}
				>
					{t('journal.talk.begin')}
				</Button>
			{:else}
				<form class="composer" onsubmit={send}>
					<Field
						label={t('journal.talk.messageLabel')}
						bind:value={text}
						multiline
						lang={studyLang}
						bind:element={field}
						readonly={busy}
						aria-busy={busy}
						disabled={full && !busy}
						onkeydown={keydown}
					>
						{#snippet end()}
							<IconButton
								label={t('journal.talk.send')}
								icon="arrow-up"
								tone="filled"
								placement="above"
								disabled={!gate.enabled}
								aria-describedby={gate.hint ? 'turn-hint' : undefined}
								onclick={() => void send()}
							/>
						{/snippet}
					</Field>
				</form>
				<SpeakReply
					workspaceId={ws}
					disabled={busy || full}
					onheard={(said) => void heard(said)}
					onstart={() => session.player.stop()}
					bind:listening
				/>
			{/if}
			{#if gate.hint}
				<p class="hint" id="turn-hint">{gate.hint}</p>
			{/if}
			<div class="live" aria-live="polite">{live}</div>
			{#if failure}
				<p class="error" role="alert">
					{failure.text}
					{#if failure.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
				</p>
			{/if}

			<div class="foot">
				<Button variant="plain" onclick={save} disabled={saving || busy || messages.length === 0}>
					{saving ? t('journal.talk.saving') : t('journal.talk.save')}
				</Button>
				<Button variant="plain" tone="danger" onclick={() => (confirmingDiscard = true)} disabled={busy}>
					{t('journal.talk.discard')}
				</Button>
			</div>
			{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}

			<PopupStackView {lookup} studyWorkspaceId={ws} />
		{/if}
	</div>

	{#if !phone && status === 'ready' && corrections.list.length > 0}
		<div class="margin-col">
			<JournalMargin
				mode="corrections"
				corrections={corrections.list}
				{openId}
				onopen={openCorrection}
				{studyLang}
				{explanationLang}
				ask={askContext}
			/>
		</div>
	{/if}
</div>

<ConfirmSheet
	bind:open={confirmingDiscard}
	title={t('journal.talk.discardConfirm')}
	confirmLabel={t('journal.talk.discardYes')}
	error={actionError}
	onconfirm={() => void discard()}
/>

{#if phone && sheet}
	<CorrectionSheet
		mode="corrections"
		corrections={sheetCorrections}
		{openId}
		onopen={openCorrection}
		onclose={() => {
			sheet = false;
			openId = null;
		}}
		{studyLang}
		{explanationLang}
		ask={askContext}
	/>
{/if}

<style>
	.conversation-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
		align-items: start;
	}
	.chat {
		display: grid;
		gap: var(--space-3);
		min-width: 0;
		max-width: 44rem;
	}
	.meta,
	.hint {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}
	.messages {
		min-width: 0;
	}
	.text {
		margin: 0;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		line-height: 1.9;
		font-size: 1.1rem;
	}
	.play {
		display: inline-flex;
		margin-top: var(--space-1);
	}
	.composer {
		display: grid;
		gap: var(--space-2);
	}
	.foot {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
	}
	.live {
		min-height: 1.4em;
		font-size: var(--font-size-label);
	}
	.margin-col {
		min-width: 0;
	}
	@media (min-width: 62.5rem) {
		.conversation-grid {
			grid-template-columns: minmax(0, 1fr) 16rem;
		}
		.margin-col {
			border-inline-start: 1px solid var(--hair);
			padding-inline-start: var(--space-3);
		}
	}
</style>
