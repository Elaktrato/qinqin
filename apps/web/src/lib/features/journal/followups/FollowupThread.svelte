<script lang="ts">
	// The follow-up questions about one correction or the whole review (#298):
	// the thread so far (the learner's questions, the AI's answers, marked as
	// AI and by who answered), an Ask button that shows the question field, and
	// for a mistake "Not a mistake". The field stays mounted while the answer
	// is on its way (read-only, never disabled), so a phone keyboard stays up.
	// The model's text is rendered as text only. Logic: followups.ts and
	// followupsState.svelte.ts.
	import { t } from '#lib/i18n/index.ts';
	import { tick } from 'svelte';
	import { Button, ChatThread, Field } from '#lib/ui/index.ts';
	import { isImeKey } from '#lib/ui/ime.ts';
	import { answeredBy } from '../answeredBy';
	import { askGate, isOlder } from './followups';
	import { existingApp } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import type { FollowupsState } from './followupsState.svelte';

	let {
		state: fu,
		annotationId,
		kind,
		currentText,
		available,
		banner,
		providerNames,
		explanationLang,
		heading
	}: {
		state: FollowupsState;
		/** The annotation asked about; '' is the whole review. */
		annotationId: string;
		/** The annotation's kind (null for the whole review): only a mistake can be "not a mistake". */
		kind: 'mistake' | 'suggestion' | null;
		/** The text the answers are compared with (the entry's text now, or the learner message). */
		currentText: string;
		available: boolean | null;
		banner: string | null;
		providerNames?: Map<string, string> | null;
		studyLang: string;
		explanationLang: string;
		/** A heading above the thread (the whole review's). */
		heading?: string;
	} = $props();

	const base = $derived(`fu-${annotationId || 'review'}`);
	const thread = $derived(fu.thread(annotationId));
	const open = $derived(fu.open[annotationId] === true);
	const busy = $derived(fu.busy[annotationId] === true);
	const error = $derived(fu.errors[annotationId] ?? null);
	const marked = $derived(fu.isNotMistake(annotationId));
	const answered = $derived(thread.messages.some((m) => m.role === 'tutor'));
	const gate = $derived(
		askGate({
			available,
			banner,
			text: fu.drafts[annotationId] ?? '',
			threadQuestions: fu.threadQuestions(annotationId),
			documentQuestions: fu.documentQuestions(),
			busy
		})
	);
	// The learner's AI switch (Settings → Features): off, the answers already given stay readable but nothing more
	// can be asked, and a thread with nothing in it is not shown at all.
	const app = existingApp();
	const ai = $derived(aiOn(app?.session?.features.list ?? []));
	const shown = $derived(ai || thread.messages.length > 0 || marked);
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();

	async function show(): Promise<void> {
		fu.toggle(annotationId, true);
		await tick();
		field?.focus();
	}

	async function send(event?: SubmitEvent): Promise<void> {
		event?.preventDefault();
		if (!gate.enabled) return;
		await fu.ask(annotationId);
		await tick();
		// Focus stays in the field (the keyboard stays up); only a lost focus comes back.
		if (document.activeElement === document.body) field?.focus();
	}

	function keydown(event: KeyboardEvent): void {
		// Ctrl or Cmd + Enter asks; Enter alone is a new line (a phone keyboard has no modifier).
		if (event.key === 'Enter' && (event.ctrlKey || event.metaKey) && !isImeKey(event)) {
			event.preventDefault();
			void send();
		}
		// Escape closes the field, not the sheet or the note around it.
		if (event.key === 'Escape' && !isImeKey(event)) {
			event.preventDefault();
			event.stopPropagation();
			fu.toggle(annotationId, false);
		}
	}

	function who(model?: string, provider?: string): string {
		if (!model) return t('journal.followup.tutor');
		return answeredBy(model, provider ? (providerNames?.get(provider) ?? provider) : undefined);
	}
</script>

{#if shown}<section
		class="thread"
		role="group"
		aria-labelledby={heading ? `${base}-heading` : undefined}
		aria-label={heading ? undefined : t('journal.followup.askAbout')}
		data-testid={`followups-${annotationId || 'review'}`}
	>
		{#if heading}<h3 id={`${base}-heading`}>{heading}</h3>{/if}
		{#if fu.status === 'error'}<p class="hint">{t('journal.followup.loadFailed')}</p>{/if}
		{#if thread.messages.length > 0}
			<!-- #362 (JournalAsk board): the thread on the library's chat thread — you on the soft side, the tutor plain,
		     who answered (and an older version's question) as each message's note. -->
			<ChatThread
				label={heading ?? t('journal.followup.askAbout')}
				messages={thread.messages.map((m) => ({
					id: m.seq,
					who: m.role === 'learner' ? t('journal.followup.you') : t('journal.followup.tutor'),
					text: m.text,
					mine: m.role === 'learner',
					lang: m.role === 'tutor' ? explanationLang : undefined,
					note:
						m.role === 'tutor'
							? who(m.model, m.provider)
							: isOlder(m, currentText)
								? t('journal.followup.older')
								: undefined
				}))}
			/>
		{/if}

		{#if kind === 'mistake' && (answered || marked)}
			<div class="mark">
				{#if marked}
					<p class="note">{t('journal.followup.marked')}</p>
					<Button variant="plain" onclick={() => void fu.mark(annotationId, false)}>
						{t('journal.followup.undo')}
					</Button>
				{:else}
					{#if fu.originalOk(annotationId)}<p class="note">{t('journal.followup.originalOk')}</p>{/if}
					<Button variant="secondary" onclick={() => void fu.mark(annotationId, true)}>
						{t('journal.followup.notMistake')}
					</Button>
				{/if}
			</div>
		{/if}

		{#if !ai}
			<!-- No Ask while AI is off. -->
		{:else if open}
			<form class="ask" onsubmit={send}>
				<Field
					label={t('journal.followup.questionLabel')}
					hint={t('journal.followup.questionHint')}
					multiline
					bind:value={fu.drafts[annotationId]}
					bind:element={field}
					readonly={busy}
					aria-busy={busy}
					maxlength={2000}
					onkeydown={keydown}
					data-testid="followup-question"
				/>
				<div class="actions">
					<!-- Pressing Ask leaves the focus in the field, so a phone keyboard stays up for the next question. -->
					<Button
						variant="primary"
						type="submit"
						disabled={!gate.enabled}
						aria-describedby={gate.hint ? `${base}-hint` : undefined}
						onmousedown={(event: MouseEvent) => event.preventDefault()}
					>
						{busy ? t('journal.followup.thinking') : t('journal.followup.ask')}
					</Button>
					<Button variant="plain" onclick={() => fu.toggle(annotationId, false)}>
						{t('journal.followup.hide')}
					</Button>
				</div>
			</form>
		{:else}
			<div class="actions">
				<Button variant="secondary" onclick={show}>
					{thread.messages.length > 0
						? `${t('journal.followup.ask')} (${t('journal.followup.count', { count: fu.threadQuestions(annotationId) })})`
						: t('journal.followup.ask')}
				</Button>
			</div>
		{/if}
		{#if ai && gate.hint && (open || !gate.enabled)}
			<p class="hint" id={`${base}-hint`}>
				{gate.hint}
				{#if gate.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
			</p>
		{/if}
		<div class="visually-hidden" aria-live="polite">{fu.lastAsked === annotationId ? fu.live : ''}</div>
		{#if error}
			<p class="error" role="alert">
				{error.text}
				{#if error.settingsLink}<a href="/settings?tab=ai">{t('journal.openAiSettings')}</a>{/if}
			</p>
		{/if}
	</section>{/if}

<style>
	.thread {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
		padding: var(--space-2) 0 var(--space-3);
	}
	h3 {
		margin: 0;
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.mark {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.note,
	.hint {
		margin: 0;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.ask {
		display: grid;
		gap: var(--space-2);
		min-width: 0;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.error {
		margin: 0;
		color: var(--readable-bad);
		overflow-wrap: anywhere;
	}
</style>
