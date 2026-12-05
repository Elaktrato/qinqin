<script lang="ts">
	// Bring cards from Anki (#60, docs/contracts/anki-import/): choose a file, see what the server found (the field
	// of each note type that holds the word and its reading, where the cards go), import. The same File goes to the
	// preview and to the import; the server keeps nothing between them. #360 restyles this screen with the Cards
	// redesign; it is built from today's components only.
	import { t } from '#lib/i18n/index.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		ANKI_MAX_BYTES,
		previewAnkiImport,
		runAnkiImport,
		type AnkiMapping,
		type AnkiPreview,
		type AnkiResult
	} from '#lib/api/ankiImport.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { Button, Section, Select } from '#lib/ui/index.ts';
	import { flashcardsHref } from '../route';
	import { ankiDeckOptions, mappingOptions, sampleWord } from './ankiView';

	const session = useSession();
	const workspaceId = $derived(session.workspaces.current?.id ?? null);

	let file = $state<File | null>(null);
	let preview = $state.raw<AnkiPreview | null>(null);
	let mappings = $state<Record<string, AnkiMapping>>({});
	let deck = $state('anki');
	let decks = $state.raw<{ id: string; name: string }[]>([]);
	let busy = $state<'' | 'reading' | 'importing'>('');
	let error = $state('');
	let result = $state.raw<AnkiResult | null>(null);

	$effect(() => {
		const ws = workspaceId;
		if (ws === null) return;
		void getStudyData(session.study, ws).then(
			(data) => {
				if (workspaceId === ws) decks = data.decks.filter((d) => d.id !== GENERAL_DECK_ID).map((d) => ({ id: d.id, name: d.name }));
			},
			() => undefined
		);
	});

	async function read(): Promise<void> {
		const ws = workspaceId;
		if (file === null || ws === null) return;
		busy = 'reading';
		error = '';
		try {
			const p = await previewAnkiImport(file, { workspaceId: ws, mappings, deck });
			preview = p;
			mappings = Object.fromEntries(p.noteTypes.map((n) => [n.id, n.mapping]));
		} catch (err) {
			preview = null;
			error = errorText(err, t('flashcards.anki.failed'));
		} finally {
			busy = '';
		}
	}

	function pick(event: Event): void {
		const input = event.currentTarget as HTMLInputElement;
		const chosen = input.files?.[0] ?? null;
		preview = null;
		result = null;
		error = '';
		mappings = {};
		file = null;
		if (chosen === null) return;
		if (chosen.size > ANKI_MAX_BYTES) {
			error = t('flashcards.anki.tooLarge');
			return;
		}
		file = chosen;
		void read();
	}

	function remap(id: string, part: 'written' | 'reading', value: string): void {
		const current = mappings[id];
		if (current === undefined) return;
		mappings = { ...mappings, [id]: { ...current, [part]: Number(value) } };
		void read();
	}

	async function importNow(): Promise<void> {
		const ws = workspaceId;
		if (file === null || ws === null || preview === null) return;
		busy = 'importing';
		error = '';
		try {
			result = await runAnkiImport(file, { workspaceId: ws, mappings, deck });
			// The server wrote the rows: the next read waits for a fresh round, and the views that listen follow
			// the round after it (a row written in this second ships one round later).
			session.study.cache.markStale(ws);
			session.study.deps.events.invalidate(ws);
		} catch (err) {
			error = errorText(err, t('flashcards.anki.failed'));
		} finally {
			busy = '';
		}
	}

	function again(): void {
		file = null;
		preview = null;
		result = null;
		mappings = {};
		error = '';
	}

	const deckOptions = $derived(ankiDeckOptions(decks));
</script>

<h1>{t('flashcards.anki.title')}</h1>
<p class="muted">{t('flashcards.anki.hint')}</p>

{#if workspaceId === null}
	<p role="status">{t('flashcards.deck.noWorkspace')}</p>
{:else if result !== null}
	<Section title={t('flashcards.anki.doneTitle')}>
		<dl class="done" role="status">
			<dt>{t('flashcards.anki.doneCreated')}</dt>
			<dd>{result.cardsCreated}</dd>
			{#if result.cardsJoined > 0}<dt>{t('flashcards.anki.doneJoined')}</dt><dd>{result.cardsJoined}</dd>{/if}
			{#if result.cardsAlready > 0}<dt>{t('flashcards.anki.doneAlready')}</dt><dd>{result.cardsAlready}</dd>{/if}
			<dt>{t('flashcards.anki.doneReviews')}</dt>
			<dd>{result.reviewsAdded}</dd>
		</dl>
		<div class="actions">
			<Button href={flashcardsHref({ view: 'list' })} variant="primary">{t('flashcards.anki.back')}</Button>
			<Button variant="plain" onclick={again}>{t('flashcards.anki.another')}</Button>
		</div>
	</Section>
{:else}
	<label class="file">
		<span>{t('flashcards.anki.file')}</span>
		<input type="file" accept=".apkg,.colpkg,.csv,.tsv,.txt" disabled={busy !== ''} onchange={pick} />
	</label>
	{#if busy === 'reading'}<p role="status">{t('flashcards.anki.reading')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if preview !== null}
		{@const c = preview.counts}
		<Section title={t('flashcards.anki.found', { matched: c.matched, notes: c.notes })}>
			{#if c.reviews > 0}<p>{t('flashcards.anki.reviews', { count: c.reviews })}</p>{/if}
			{#if c.matched === 0}<p class="muted">{t('flashcards.anki.nothing')}</p>{/if}
			{#if preview.unmatched.length > 0}
				<details>
					<summary>{t('flashcards.anki.notFound', { count: c.unmatched })}</summary>
					<p class="words">{preview.unmatched.map((u) => u.written).join('、')}</p>
				</details>
			{/if}
			{#if c.withoutHistory > 0}<p class="small muted">{t('flashcards.anki.withoutHistory', { count: c.withoutHistory })}</p>{/if}
			{#if c.otherCards > 0}<p class="small muted">{t('flashcards.anki.otherCards', { count: c.otherCards })}</p>{/if}
			{#if c.media > 0}<p class="small muted">{t('flashcards.anki.media', { count: c.media })}</p>{/if}
		</Section>

		{#each preview.noteTypes as nt (nt.id)}
			{@const m = mappings[nt.id] ?? nt.mapping}
			{@const opts = mappingOptions(nt.fields)}
			<Section title={nt.name} level={3}>
				<p class="small muted">{t('flashcards.anki.notes', { count: nt.notes })}</p>
				<div class="mapping">
					<Select
						label={t('flashcards.anki.word')}
						value={String(m.written)}
						options={opts.written}
						disabled={busy !== ''}
						onchange={(e: Event) => remap(nt.id, 'written', (e.currentTarget as HTMLSelectElement).value)}
					/>
					{#if !nt.cloze}
						<Select
							label={t('flashcards.anki.readingField')}
							value={String(m.reading)}
							options={[{ value: '-1', label: t('flashcards.anki.noReading') }, ...opts.written]}
							disabled={busy !== ''}
							onchange={(e: Event) => remap(nt.id, 'reading', (e.currentTarget as HTMLSelectElement).value)}
						/>
					{/if}
				</div>
				{#if sampleWord(nt, m) !== ''}<p class="small">{t('flashcards.anki.sample', { word: sampleWord(nt, m) })}</p>{/if}
			</Section>
		{/each}

		<Section>
			<Select
				label={t('flashcards.anki.into')}
				bind:value={deck}
				options={deckOptions}
				disabled={busy !== ''}
				onchange={() => void read()}
			/>
			{#if deck === 'anki' && preview.decks.length > 0}
				<p class="small muted">{preview.decks.map((d) => d.name).join(' · ')}</p>
			{/if}
			<div class="actions">
				<Button variant="primary" disabled={busy !== '' || c.matched === 0} onclick={() => void importNow()}>
					{busy === 'importing' ? t('flashcards.anki.importing') : t('flashcards.anki.import', { count: c.matched })}
				</Button>
			</div>
		</Section>
	{/if}
{/if}

<style>
	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-label);
	}

	.file {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		min-height: 44px;
		margin-block: var(--space-3);
	}

	.file input {
		max-width: 100%;
	}

	.mapping {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: var(--space-3);
	}

	.words {
		overflow-wrap: anywhere;
	}

	summary {
		min-height: 44px;
		display: flex;
		align-items: center;
		cursor: pointer;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		margin-top: var(--space-3);
	}

	.done {
		display: grid;
		grid-template-columns: auto auto;
		justify-content: start;
		gap: var(--space-1) var(--space-4);
		margin: 0;
	}

	.done dd {
		margin: 0;
		font-weight: var(--weight-strong);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
