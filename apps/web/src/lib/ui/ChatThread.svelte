<script lang="ts">
	// A chat thread (v0.11.0 design §9; JournalAsk, JournalTalk): the messages in order, each with a small name
	// above it; the person's own messages on the right on a soft fill (--raised, rounded 18px), the other side plain
	// text on the left. A log, so new messages are announced politely. Text only; the caller sets `lang` per message
	// (a sentence in the studied language).
	//
	// A message may carry a `note` under it (12px; the talk partner's word on your sentence, "Answered by …"), in
	// `noteTone` 'muted' (default) or 'good' (#362). `body` replaces the plain text of every message with the
	// caller's rendering (a sentence whose words can be looked up), inside the same bubble.
	//
	// `block` makes the body a block (a div, not a p): a message whose body holds paragraphs of its own (the talk
	// partner's lookup paragraph, your sentence with its correction marks; #362 part 2).
	//
	// API: <ChatThread messages label body? block? />
	//   messages  { id, who, text, mine, lang?, note?, noteTone? }[] — who is the shown name ("You", "Tutor")
	//   label     the log's accessible name
	//   body      Snippet<[message]>: the message's content (default: its text)
	import type { Snippet } from 'svelte';

	type Message = {
		id: string | number;
		who: string;
		text: string;
		mine: boolean;
		lang?: string;
		note?: string;
		noteTone?: 'muted' | 'good';
	};
	let {
		messages,
		label,
		body,
		block = false
	}: { messages: Message[]; label: string; body?: Snippet<[Message]>; block?: boolean } = $props();
</script>

<ol class="chat-thread" role="log" aria-label={label} aria-live="polite">
	{#each messages as m (m.id)}
		<li class="message" class:mine={m.mine}>
			<span class="who">{m.who}</span>
			{#if block}
				<div class="text" lang={m.lang}>
					{#if body}{@render body(m)}{:else}{m.text}{/if}
				</div>
			{:else}
				<p class="text" lang={m.lang}>
					{#if body}{@render body(m)}{:else}{m.text}{/if}
				</p>
			{/if}
			{#if m.note}<span class="note {m.noteTone ?? 'muted'}">{m.note}</span>{/if}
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
	.note {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.note.good {
		color: var(--readable-grade-good);
	}
	@media (forced-colors: active) {
		.mine .text {
			border: 1px solid CanvasText;
		}
	}
</style>
