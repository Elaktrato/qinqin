<script lang="ts">
	// Server admin → Packs → Default dictionary order (PUT /api/admin/dictionaries/default-order): per study language
	// with two or more server dictionaries, which one answers first for everyone without an order of their own (their
	// own, set in Settings → Dictionaries or by a meaning choice in Setup, always wins). Drag a grip or Move up / Move
	// down; "Clear" goes back to no default (the dictionaries in each person's interface language first). The section
	// is left out when no language has two server dictionaries.
	import { api } from '#lib/api/client.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { setDictionaryDefaultOrder } from '#lib/api/dictionaries.ts';
	import type { Dictionary } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { Button, Row, SectionHeading, SortList, resource } from '#lib/ui/index.ts';
	import { dictionaryRowSub } from './dictionaryView';
	import { defaultOrderGroups, movedOrder } from './dictionaryDefaultOrderView';

	const session = useSession();
	const installed = resource(() => api<Dictionary[], 'GET /api/dictionaries'>('/api/dictionaries'));
	const groups = $derived(defaultOrderGroups(installed.value ?? []));
	let error = $state('');

	async function save(language: string, order: number[]): Promise<void> {
		error = '';
		try {
			installed.set(await setDictionaryDefaultOrder(language, order));
			void session.dictionaries.load();
		} catch (err) {
			error = errorText(err, t('packs.defaultOrder.saveFailed'));
			throw err;
		}
	}
</script>

{#if groups.length > 0}
	<section class="order" aria-labelledby="packs-default-order">
		<SectionHeading text={t('packs.defaultOrder.title')} id="packs-default-order" />
		<p class="hint">{t('packs.defaultOrder.intro')}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#each groups as group (group.language)}
			{@const name = languageLabel(group.language)}
			<SectionHeading text={name} level={3} />
			{#if !group.placed}<p class="hint">{t('packs.defaultOrder.notSet')}</p>{/if}
			<SortList
				items={group.dictionaries}
				key={(d) => d.id}
				name={(d) => d.name}
				label={t('packs.defaultOrder.label', { language: name })}
				onmove={(id, index) => save(group.language, movedOrder(group.dictionaries, Number(id), index))}
			>
				{#snippet row(d, index)}
					<Row
						label={d.name}
						sub={dictionaryRowSub(d)}
						value={group.placed ? t('settings.dictionaryList.position', { position: index + 1 }) : ''}
					/>
				{/snippet}
			</SortList>
			{#if group.placed}
				<div class="end">
					<Button
						variant="plain"
						aria-label={t('packs.defaultOrder.clearNamed', { language: name })}
						onclick={() => void save(group.language, []).catch(() => {})}
					>
						{t('packs.defaultOrder.clear')}
					</Button>
				</div>
			{/if}
		{/each}
	</section>
{/if}

<style>
	.order {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-2);
	}
	p {
		margin: 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.end {
		display: flex;
		justify-content: flex-end;
	}
	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
