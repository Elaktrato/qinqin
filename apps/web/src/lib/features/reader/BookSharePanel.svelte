<script lang="ts">
	// Share one of the reader's own library books with their groups (#322, docs/contracts/library-sharing/): choose
	// the groups, and per group whether its readers may see each other's highlights (off by default); save, or stop
	// sharing. Says that the sharer is responsible for the right to share. Shown only when the session may share
	// texts (#319 shareTexts), for a book that is not itself a shared copy.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import { getBookShare, putBookShare, stopSharingBook, type BookShare, type ShareChoice } from '#lib/api/libraryShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';

	let { bookId, onclose }: { bookId: number; onclose: () => void } = $props();
	const uid = $props.id();

	let share = $state<BookShare | null>(null);
	let groups = $state<GroupView[]>([]);
	let chosen = $state<ShareChoice[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	function adopt(s: BookShare | null): void {
		share = s;
		chosen = s ? s.groups.map((g) => ({ id: g.id, highlights: g.highlights })) : [];
	}

	onMount(() => {
		Promise.all([getBookShare(bookId), myGroups()])
			.then(([s, g]) => {
				adopt(s);
				groups = g.filter((x) => x.status === 'active');
				loaded = true;
			})
			.catch((err) => (error = errorText(err, t('reader.shared.errorAction'))));
	});

	const choiceOf = (id: number) => chosen.find((c) => c.id === id);

	function toggle(id: number, on: boolean): void {
		chosen = on ? [...chosen.filter((c) => c.id !== id), { id, highlights: false }] : chosen.filter((c) => c.id !== id);
	}

	function setHighlights(id: number, on: boolean): void {
		chosen = chosen.map((c) => (c.id === id ? { ...c, highlights: on } : c));
	}

	async function run(work: () => Promise<void>, done: string): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		notice = '';
		try {
			await work();
			notice = done;
		} catch (err) {
			error = errorText(err, t('reader.shared.errorAction'));
		} finally {
			busy = false;
		}
	}

	const save = () => run(async () => adopt(await putBookShare(bookId, chosen)), t('reader.share.saved'));
	const stop = () =>
		run(async () => {
			await stopSharingBook(bookId);
			adopt(null);
		}, t('reader.share.stopped'));
</script>

<section class="book-share" aria-labelledby="{uid}-title">
	<h3 id="{uid}-title">{t('reader.share.title')}</h3>
	<p class="hint">{t('reader.share.hint')}</p>
	<p class="hint copyright">{t('reader.share.copyright')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	{#if loaded}
		<fieldset>
			<legend>{t('reader.share.groups')}</legend>
			{#each groups as g (g.id)}
				{@const c = choiceOf(g.id)}
				<label class="check"
					><input type="checkbox" checked={c !== undefined} onchange={(e) => toggle(g.id, e.currentTarget.checked)} />
					<span>{g.name}</span></label
				>
				{#if c}
					<label class="check sub"
						><input type="checkbox" checked={c.highlights} onchange={(e) => setHighlights(g.id, e.currentTarget.checked)} />
						<span>{t('reader.share.highlights', { group: g.name })}</span></label
					>
				{/if}
			{:else}
				<p class="hint">{t('reader.share.noGroups')}</p>
			{/each}
		</fieldset>
		<div class="actions">
			<Button variant="primary" disabled={busy} onclick={save}>{t('reader.share.save')}</Button>
			{#if share}<Button disabled={busy} onclick={stop}>{t('reader.share.stop')}</Button>{/if}
			<Button onclick={onclose}>{t('reader.share.close')}</Button>
		</div>
	{/if}
</section>

<style>
	.book-share {
		flex-basis: 100%;
		min-width: 0;
		padding: var(--space-3);
		border: 1px solid var(--hair);
		border-radius: var(--radius-large);
	}

	h3 {
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-m);
	}

	fieldset {
		border: 0;
		margin: 0 0 var(--space-3);
		padding: 0;
		display: grid;
		gap: var(--space-2);
	}

	legend {
		font-weight: var(--weight-strong);
		padding: 0;
		margin-block-end: var(--space-2);
	}

	.check {
		display: flex;
		gap: var(--space-2);
		align-items: center;
		overflow-wrap: anywhere;
	}

	.sub {
		padding-inline-start: var(--space-5);
		font-size: var(--font-size-s);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.hint {
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
