<script lang="ts">
	// The card menu (v0.11.0 SessionMenu board, design §12; #359): what a long press on a card (or its options button)
	// offers, in a bottom sheet: the word with what it is ("Recognise card · seen 9 times"), then Undo the last grade,
	// Edit this card, Open the entry, Not today (bury until tomorrow), Stop showing it (suspend, #302) and Report a
	// problem (the correction form, #333, inside the sheet). The session passes only what can act now: a new card has
	// no row to bury or suspend; offline there is no edit, report, bury or suspend; Undo needs a graded card.
	//
	// API: <CardMenu bind:open word wordLang line entry? undo? editHref? entryHref? canBury canSuspend canReport
	//                onundo onbury onsuspend onreported />
	import type { Entry } from '#lib/api/types.ts';
	import SuggestCorrection from '#lib/corrections/SuggestCorrection.svelte';
	import { t } from '#lib/i18n/index.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import Row from '#lib/ui/Row.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import type { IconName } from '#lib/ui/icons/lucide.ts';

	let {
		open = $bindable(false),
		word,
		wordLang,
		line,
		entry = null,
		undo = null,
		editHref = null,
		entryHref = null,
		canBury,
		canSuspend,
		canReport,
		onundo,
		onbury,
		onsuspend,
		onreported
	}: {
		open?: boolean;
		word: string;
		wordLang?: string;
		/** What the card is: "Recognise card · seen 9 times". */
		line: string;
		/** The card's entry: the correction form needs it. */
		entry?: Entry | null;
		/** The last grade to undo ("Good on 苹果"), or null when nothing was graded. */
		undo?: string | null;
		editHref?: string | null;
		entryHref?: string | null;
		canBury: boolean;
		canSuspend: boolean;
		canReport: boolean;
		onundo: () => void;
		onbury: () => void;
		onsuspend: () => void;
		/** The correction was sent (true) or the form closed (false). */
		onreported: (sent: boolean) => void;
	} = $props();

	let reporting = $state(false);

	$effect(() => {
		if (!open) reporting = false;
	});

	function act(run: () => void): void {
		open = false;
		run();
	}
</script>

{#snippet icon(name: IconName)}<span class="icon"><Icon {name} size="m" /></span>{/snippet}

<Sheet bind:open label={t('study.menu.title', { word })}>
	<div class="card-menu">
		<p class="head">
			<span class="word" lang={wordLang}>{word}</span>
			<span class="line">{line}</span>
		</p>
		{#if reporting && entry !== null}
			<SuggestCorrection
				{entry}
				onclose={(sent) => {
					reporting = false;
					open = false;
					onreported(sent);
				}}
			/>
		{:else}
			<div class="items">
				{#if undo !== null}
					<Row label={t('study.menu.undo')} sub={undo} onclick={() => act(onundo)}>
						{#snippet lead()}{@render icon('undo')}{/snippet}
					</Row>
				{/if}
				{#if editHref !== null}
					<Row
						label={t('study.menu.edit')}
						sub={t('study.menu.editSub')}
						href={editHref}
						chevron={false}
						onclick={() => (open = false)}
					>
						{#snippet lead()}{@render icon('edit')}{/snippet}
					</Row>
				{/if}
				{#if entryHref !== null}
					<Row
						label={t('study.menu.entry')}
						sub={t('study.menu.entrySub', { word })}
						href={entryHref}
						chevron={false}
						onclick={() => (open = false)}
					>
						{#snippet lead()}{@render icon('reader')}{/snippet}
					</Row>
				{/if}
				{#if canBury}
					<Row label={t('study.menu.bury')} sub={t('study.menu.burySub')} onclick={() => act(onbury)}>
						{#snippet lead()}{@render icon('moon')}{/snippet}
					</Row>
				{/if}
				{#if canSuspend}
					<Row
						label={t('study.menu.suspend')}
						sub={t('study.menu.suspendSub')}
						onclick={() => act(onsuspend)}
					>
						{#snippet lead()}{@render icon('eye-off')}{/snippet}
					</Row>
				{/if}
				{#if canReport && entry !== null}
					<Row
						label={t('study.menu.report')}
						sub={t('study.menu.reportSub')}
						danger
						onclick={() => (reporting = true)}
					>
						{#snippet lead()}{@render icon('flag')}{/snippet}
					</Row>
				{/if}
			</div>
		{/if}
	</div>
</Sheet>

<style>
	.card-menu {
		display: grid;
		gap: var(--space-1);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		padding-bottom: var(--space-3);
		border-bottom: 1px solid var(--line);
	}
	.word {
		font-family: var(--font-hanzi);
		font-size: calc(var(--font-size-xl) * 1.1);
	}
	.line {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.items {
		display: grid;
	}
	.icon {
		display: inline-flex;
		color: currentColor;
	}
</style>
