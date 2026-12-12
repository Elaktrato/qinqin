<script lang="ts">
	// The library's "Shared with you" section (#322, docs/contracts/library-sharing/): the books people in the
	// reader's groups share in the open workspace's language. Read opens the reader's own copy (made on first use),
	// whose progress, bookmarks and highlights are theirs alone. A group admin removes a book from their group; any
	// reader can report one (#329). Shown only when the session may share texts (#319 shareTexts).
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { loadSharedBooks, openSharedBook, removeGroupBook, type ListedBook } from '#lib/api/libraryShare.ts';
	import { t } from '#lib/i18n/index.ts';
	import ReportDialog from '#lib/safety/ReportDialog.svelte';
	import { Button, SectionHeading } from '#lib/ui/index.ts';
	import { bookHref } from './route';

	let { workspaceId, language }: { workspaceId: number; language: string } = $props();

	let books = $state<ListedBook[]>([]);
	let loaded = $state(false);
	let busy = $state(false);
	let error = $state('');
	let status = $state('');
	let reporting = $state<ListedBook | null>(null);

	const shown = $derived(books.filter((b) => b.language === language));

	async function load(): Promise<void> {
		try {
			books = (await loadSharedBooks()).withMe;
			loaded = true;
		} catch (err) {
			error = errorText(err, t('reader.shared.errorLoad'));
		}
	}

	onMount(() => {
		void load();
	});

	async function act(work: () => Promise<void>): Promise<void> {
		if (busy) return;
		busy = true;
		error = '';
		status = '';
		try {
			await work();
		} catch (err) {
			error = errorText(err, t('reader.shared.errorAction'));
		} finally {
			busy = false;
		}
	}

	const read = (b: ListedBook) =>
		act(async () => {
			const here = b.copies.find((c) => c.workspaceId === workspaceId);
			const id = here ? here.id : (await openSharedBook(b.bookId, workspaceId)).id;
			await goto(bookHref(id));
		});

	const remove = (b: ListedBook, groupId: number, group: string) =>
		act(async () => {
			await removeGroupBook(groupId, b.bookId);
			status = t('reader.shared.removed', { group });
			await load();
		});
</script>

<section class="shared" aria-labelledby="shared-heading">
	<SectionHeading id="shared-heading" text={t('reader.shared.heading')} />
	<p class="status" role="status">{status}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if loaded}
		{#if shown.length === 0}
			<p class="hint">{t('reader.shared.none')}</p>
		{:else}
			<ul>
				{#each shown as b (b.bookId)}
					<li>
						<div class="info">
							<span class="title" lang={b.language}>{b.title}</span>
							<span class="meta">
								{#if b.author}<span lang={b.language}>{b.author}</span> ·
								{/if}{t('reader.shared.by', {
									name: b.owner.username,
									groups: b.groups.map((g) => g.name).join(', ')
								})}
							</span>
						</div>
						<div class="actions">
							<Button
								variant="primary"
								disabled={busy}
								aria-label={t('reader.shared.readNamed', { title: b.title })}
								onclick={() => read(b)}
							>
								{t('reader.shared.read')}
							</Button>
							{#each b.groups.filter((g) => g.admin) as g (g.id)}
								<Button tone="danger" disabled={busy} onclick={() => remove(b, g.id, g.name)}>
									{t('reader.shared.remove', { group: g.name })}
								</Button>
							{/each}
							<Button disabled={busy} onclick={() => (reporting = b)}>{t('reader.shared.report')}</Button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>

{#if reporting}
	<ReportDialog
		target={{ kind: 'book', id: reporting.bookId }}
		name={reporting.title}
		groupId={reporting.groups[0]?.id}
		onclose={() => (reporting = null)}
	/>
{/if}

<style>
	ul {
		list-style: none;
		padding: 0;
	}

	li {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-2);
		padding-block: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}

	.info {
		display: flex;
		flex-direction: column;
		min-width: 0;
		overflow-wrap: anywhere;
	}

	.title {
		font-weight: var(--weight-strong);
	}

	.meta,
	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.status:empty {
		display: none;
	}

	.error {
		color: var(--readable-bad);
	}
</style>
