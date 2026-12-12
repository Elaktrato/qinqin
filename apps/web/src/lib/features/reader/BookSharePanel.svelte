<script lang="ts">
	// Share one of the reader's own library books with their groups (#322, docs/contracts/library-sharing/): choose
	// the groups, and per group whether its readers may see each other's highlights (off by default); save, or stop
	// sharing. Says that the sharer is responsible for the right to share. Shown only when the session may share
	// texts (#319 shareTexts), for a book that is not itself a shared copy.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import {
		getBookShare,
		putBookShare,
		stopSharingBook,
		type BookShare,
		type ShareChoice
	} from '#lib/api/libraryShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, CheckGrid, SectionHeading, SwitchRow } from '#lib/ui/index.ts';

	let { bookId }: { bookId: number } = $props();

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

	/** The checked groups: a newly chosen one starts with highlights off; an unchecked one drops its choice. */
	function pick(ids: number[]): void {
		chosen = ids.map((id) => chosen.find((c) => c.id === id) ?? { id, highlights: false });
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

<!-- #362 part 2 (BookShare board): in the Read place's sheet (its title says what): the groups as a check grid, under
     each chosen group a switch for its readers' highlights, the note lines, Save as the one primary, Stop sharing
     as red text. -->
<section class="book-share" aria-label={t('reader.share.title')}>
	<p class="hint">{t('reader.share.hint')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<p class="notice" role="status">{notice}</p>
	{#if loaded}
		<SectionHeading text={t('reader.share.groups')} level={3} />
		{#if groups.length > 0}
			<CheckGrid
				label={t('reader.share.groups')}
				columns={1}
				bind:values={() => chosen.map((c) => String(c.id)), (v) => pick(v.map(Number))}
				options={groups.map((g) => ({ value: String(g.id), label: g.name }))}
			/>
			{#each groups as g (g.id)}
				{@const c = choiceOf(g.id)}
				{#if c}
					<SwitchRow
						label={t('reader.share.highlights', { group: g.name })}
						checked={c.highlights}
						onchange={(on) => setHighlights(g.id, on)}
					/>
				{/if}
			{/each}
		{:else}
			<p class="hint">{t('reader.share.noGroups')}</p>
		{/if}
		<p class="hint copyright">{t('reader.share.copyright')}</p>
		<div class="actions">
			<Button variant="primary" wide disabled={busy} onclick={save}>{t('reader.share.save')}</Button>
			{#if share}<Button variant="plain" tone="danger" disabled={busy} onclick={stop}>
					{t('reader.share.stop')}
				</Button>{/if}
		</div>
	{/if}
</section>

<style>
	.book-share {
		min-width: 0;
	}

	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: var(--space-4);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.notice:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
