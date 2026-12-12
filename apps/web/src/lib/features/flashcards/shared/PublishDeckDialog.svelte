<script lang="ts">
	// Share a deck (#142): publish it as a list of its words (no progress, no notes, no glosses) under a chosen
	// licence, to the whole server or one of the learner's groups. Publishing the same deck again updates it.
	// v0.11.0 DeckPublish board (#360): a bottom sheet — the fields as underlines, who can find it as a radio list,
	// what stays private, one wide Share.
	//
	// API: <PublishDeckDialog bind:open workspaceId deckId deckName />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import { publishDeck, type SharedDeck } from '#lib/api/sharedDecks.ts';
	import { useApp } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field, RadioList, Select, Sheet } from '#lib/ui/index.ts';
	import { flashcardsHref } from '../route';
	import { LICENCES, LIMITS } from './deckFile';
	import { licenceLabel } from './sharedView';

	let {
		open = $bindable(false),
		workspaceId,
		deckId,
		deckName
	}: { open?: boolean; workspaceId: number; deckId: string; deckName: string } = $props();

	const app = useApp();

	let name = $state('');
	let description = $state('');
	let level = $state('');
	let licence = $state('');
	let author = $state('');
	let group = $state('');
	let groups = $state.raw<GroupView[]>([]);
	let busy = $state(false);
	let error = $state('');
	let published = $state.raw<SharedDeck | null>(null);

	$effect(() => {
		if (!open) return;
		name = deckName.slice(0, LIMITS.name);
		description = '';
		level = '';
		licence = '';
		author = (app.auth.user?.username ?? '').slice(0, LIMITS.author);
		group = '';
		error = '';
		published = null;
		myGroups()
			.then((all) => (groups = all.filter((g) => g.status === 'active')))
			.catch(() => (groups = []));
	});

	const licenceOptions = $derived([
		{ value: '', label: t('flashcards.publish.licenceChoose'), disabled: true },
		...LICENCES.map((l) => ({ value: l, label: licenceLabel(l) }))
	]);
	const groupOptions = $derived([
		{ value: '', label: t('flashcards.publish.everyone'), sub: t('flashcards.publish.everyoneSub') },
		...groups.map((g) => ({ value: String(g.id), label: g.name, sub: t('flashcards.publish.groupSub') }))
	]);
	const ready = $derived(name.trim() !== '' && author.trim() !== '' && licence !== '');

	async function submit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!ready || busy) return;
		busy = true;
		error = '';
		try {
			published = await publishDeck({
				workspaceId,
				deckId,
				name: name.trim(),
				description: description.trim(),
				level: level.trim(),
				licence,
				author: author.trim(),
				...(group !== '' ? { groupId: Number(group) } : {})
			});
		} catch (err) {
			error = errorText(err, t('flashcards.publish.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<Sheet bind:open label={t('flashcards.publish.title')} title={t('flashcards.publish.titleNamed', { name: deckName })}>
	{#if published !== null}
		<p role="status">
			{published.status === 'pending'
				? t('flashcards.publish.doneWaiting')
				: t('flashcards.publish.done', { version: published.version })}
		</p>
		{#if published.id !== undefined}
			<p>
				<a href={flashcardsHref({ view: 'shared-deck', id: published.id })}>{t('flashcards.publish.view')}</a>
			</p>
		{/if}
		<Button variant="primary" wide onclick={() => (open = false)}>{t('flashcards.publish.close')}</Button>
	{:else}
		<form class="form" onsubmit={(e) => void submit(e)}>
			<Field label={t('flashcards.publish.name')} bind:value={name} maxlength={LIMITS.name} required />
			<Field
				label={t('flashcards.publish.description')}
				bind:value={description}
				maxlength={LIMITS.description}
			/>
			<Field
				label={t('flashcards.publish.level')}
				placeholder={t('flashcards.publish.levelHint')}
				bind:value={level}
				maxlength={LIMITS.level}
			/>
			<Field label={t('flashcards.publish.author')} bind:value={author} maxlength={LIMITS.author} required />
			<Select
				label={t('flashcards.publish.licence')}
				hint={t('flashcards.publish.licenceHint')}
				options={licenceOptions}
				bind:value={licence}
				required
			/>
			<RadioList label={t('flashcards.publish.audience')} bind:value={group} options={groupOptions} />
			<p class="hint">{t('flashcards.publish.privacy')}</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<Button variant="primary" wide type="submit" disabled={!ready || busy} {busy}>
				{t('flashcards.publish.submit')}
			</Button>
		</form>
	{/if}
</Sheet>

<style>
	.form {
		display: grid;
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}

	.error {
		color: var(--readable-bad);
	}
</style>
