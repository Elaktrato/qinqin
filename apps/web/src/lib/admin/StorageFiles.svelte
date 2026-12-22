<script lang="ts">
	// Settings -> Admin -> Storage -> Files (#317): the users' items of the last scan, by kind, owner, size and date.
	// Metadata only: no name, title or content, and nothing to open (admins never see a user's photos or books).
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getStorageFiles, type StorageFile, type UserCategory } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatBytes } from '#lib/i18n/format.ts';
	import { Button, Row, SectionHeading, Select } from '#lib/ui/index.ts';
	import { CATEGORY_LABELS, USER_CATEGORIES } from './storageView';

	type Props = { computedAt: string };
	let { computedAt }: Props = $props();

	const PAGE = 50;
	let category = $state<UserCategory | ''>('');
	let sort = $state<'size' | 'date'>('size');
	let files = $state<StorageFile[] | null>(null);
	let total = $state(0);
	let error = $state('');
	let busy = $state(false);

	async function load(more: boolean): Promise<void> {
		busy = true;
		try {
			const page = await getStorageFiles({
				category,
				sort,
				offset: more ? (files?.length ?? 0) : 0,
				limit: PAGE
			});
			files = more && files ? [...files, ...page.files] : page.files;
			total = page.total;
			error = '';
		} catch (err) {
			error = errorText(err, t('admin.storage.loadError'));
		} finally {
			busy = false;
		}
	}

	// A new scan or another filter starts the list again.
	$effect(() => {
		void computedAt;
		void category;
		void sort;
		void load(false);
	});
</script>

<section aria-labelledby="storage-files-head">
	<SectionHeading text={t('admin.storage.browser.title')} id="storage-files-head" />
	<p class="hint">{t('admin.storage.browser.intro')}</p>
	<div class="filters">
		<Select
			label={t('admin.storage.browser.category')}
			bind:value={category}
			options={[
				{ value: '', label: t('admin.storage.browser.all') },
				...USER_CATEGORIES.map((c) => ({ value: c, label: CATEGORY_LABELS[c] }))
			]}
		/>
		<Select
			label={t('admin.storage.browser.sort')}
			bind:value={sort}
			options={[
				{ value: 'size', label: t('admin.storage.browser.bySize') },
				{ value: 'date', label: t('admin.storage.browser.byDate') }
			]}
		/>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if files}
		{#if files.length === 0}
			<p class="hint">{t('admin.storage.browser.none')}</p>
		{:else}
			<ul class="plain" data-testid="storage-files">
				{#each files as f, i (i)}
					<li>
						<Row
							label={f.username || t('admin.storage.browser.goneUser')}
							sub={`${CATEGORY_LABELS[f.category]} · ${t('admin.storage.files', { count: f.files })} · ${formatDateTime(f.modifiedAt)}`}
							value={formatBytes(f.bytes)}
						/>
					</li>
				{/each}
			</ul>
			{#if files.length < total}
				<Button variant="plain" disabled={busy} onclick={() => load(true)}>{t('admin.storage.more')}</Button>
			{/if}
		{/if}
	{/if}
</section>

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
		margin-top: var(--space-4);
	}
	.filters {
		display: grid;
		gap: var(--space-2);
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		margin-bottom: var(--space-2);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
		margin: 0;
	}
</style>
