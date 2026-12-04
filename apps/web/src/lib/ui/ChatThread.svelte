<script lang="ts">
	// A chat thread (v0.11.0 design §9; JournalAsk, JournalTalk): the messages in order, each with a small name
	// above it; the person's own messages on the right on a soft fill (--raised, rounded 18px), the other side plain
	// text on the left. A log, so new messages are announced politely. Text only; the caller sets `lang` per message
	// (a sentence in the studied language).
	//
	// API: <ChatThread messages label />
	//   messages  { id, who, text, mine, lang? }[] — who is the shown name ("You", "Tutor")
	//   label     the log's accessible name
	let {
		messages,
		label
	}: { messages: { id: string | number; who: string; text: string; mine: boolean; lang?: string }[]; label: string } =
		$props();
</script>

<ol class="chat-thread" role="log" aria-label={label} aria-live="polite">
	{#each messages as m (m.id)}
		<li class="message" class:mine={m.mine}>
			<span class="who">{m.who}</span>
			<p class="text" lang={m.lang}>{m.text}</p>
		</li>
	{/each}
</ol>

<style>
	.chat-thread {
		display: flex;
		flex-direction: column;
		gap: 0.875rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.message {
		align-self: flex-start;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		max-width: 84%;
	}
	.mine {
		align-self: flex-end;
		text-align: end;
	}
	.who {
		font-size: 0.6875rem;
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.text {
		margin: 0;
		font-size: 0.9375rem;
		line-height: var(--line-body);
		text-align: start;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.mine .text {
		padding: 0.625rem 0.875rem;
		border-radius: 18px;
		background: var(--raised);
	}
	@media (forced-colors: active) {
		.mine .text {
			border: 1px solid CanvasText;
		}
	}
</style>
