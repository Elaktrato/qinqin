<script lang="ts">
	// Leech rescue (rescue.ts; docs/contracts/study/README.md "Leech rescue"): what a card the learner keeps failing
	// can get instead of more of the same reviews. A memory hook from the AI (only with the AI switch on and a provider
	// that can be used; kept as the learner's note on the entry when asked), the word's characters as cards of their
	// own (a word whose entry lists characters it is not itself), a rest of some days, or a fresh start. The rest and the fresh start are
	// the caller's to write (`onchange`): the card browser runs them as bulk changes with an undo, the session drops
	// the card's showings. The rest writes nothing here.
	import { getAiStatus } from '#lib/api/ai.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getEntry } from '#lib/api/entries.ts';
	import { writeMemoryHook, type MemoryHook } from '#lib/api/mnemonic.ts';
	import { useSession } from '#lib/context/context.ts';
	import { aiOn } from '#lib/features/index.ts';
	import { addCard } from '#lib/features/flashcards/commands/cards.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { loadNote, NoteTooLongError, saveNote } from '#lib/notes/store.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
	import type { StudyCard } from '#lib/studycore/types.ts';
	import { addDays } from '#lib/time/studyDay.ts';
	import Button from '#lib/ui/Button.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { tick } from 'svelte';
	import { charactersToAdd, REST_DAYS, restChange, wordCard, type RescueChange, type WordCharacter } from './rescue';

	let {
		card,
		workspaceId,
		language,
		today,
		busy = false,
		onchange
	}: {
		card: StudyCard;
		workspaceId: number;
		/** The workspace's study language. */
		language: string;
		/** The learner day of now (YYYY-MM-DD): a rest starts on it. */
		today: string;
		/** A write of the caller is running: the rest and the fresh start wait. */
		busy?: boolean;
		onchange: (change: RescueChange) => void;
	} = $props();

	const session = useSession();
	const uid = $props.id();
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);
	const word = $derived(wordCard(card));
	// The effects below follow the entry, not the card object: the browser's reload after any write passes a new one.
	const entryId = $derived(card.entryId);
	const isCharacter = $derived(card.entryKind === 'character');

	// The memory hook: offered for a word card while the AI switch is on and a provider can be used.
	let aiAvailable = $state(false);
	let hook = $state.raw<MemoryHook | null>(null);
	let writing = $state(false);
	let hookError = $state('');
	let kept = $state(false);
	// Where focus goes when the button pressed is replaced by what it brought (the hook, a status line).
	let hookText = $state<HTMLElement | null>(null);
	let keptLine = $state<HTMLElement | null>(null);
	let charsLine = $state<HTMLElement | null>(null);
	async function focusOn(get: () => HTMLElement | null): Promise<void> {
		await tick();
		get()?.focus();
	}
	let keeping = $state(false);
	$effect(() => {
		if (!word || !aiOn(features)) return;
		let live = true;
		getAiStatus().then(
			(s) => live && (aiAvailable = s.available),
			() => live && (aiAvailable = false) // signed out, offline or an old server: no button
		);
		return () => void (live = false);
	});
	const showHook = $derived(word && aiOn(features) && aiAvailable);

	// A new card starts without the last card's hook.
	$effect(() => {
		void entryId;
		hook = null;
		kept = false;
		hookError = '';
	});

	async function writeHook(): Promise<void> {
		const entryId = card.entryId;
		writing = true;
		hookError = '';
		kept = false;
		try {
			const written = await writeMemoryHook(entryId, getLanguage());
			if (entryId === card.entryId) {
				hook = written;
				// The button pressed is gone (Write) or was disabled while writing (Another one): the new hook takes focus,
				// so it is read out.
				void focusOn(() => hookText);
			}
		} catch (err) {
			if (entryId === card.entryId) hookError = errorText(err, t('flashcards.rescue.hook.failed'));
		} finally {
			writing = false;
		}
	}

	async function keepHook(): Promise<void> {
		const shown = hook;
		if (shown === null) return;
		// The workspace and entry as they were when asked: a later prop change never writes elsewhere.
		const ws = workspaceId;
		const entryId = card.entryId;
		keeping = true;
		hookError = '';
		try {
			const previous = await loadNote(ws, entryId);
			const joined =
				previous === null || previous.text.trim() === '' ? shown.text : `${previous.text}\n\n${shown.text}`;
			await saveNote(ws, entryId, joined, previous);
			if (hook === shown) {
				kept = true;
				void focusOn(() => keptLine);
			}
		} catch (err) {
			if (hook === shown)
				hookError =
					err instanceof NoteTooLongError
						? t('notes.shared.copyTooLong')
						: errorText(err, t('flashcards.rescue.hook.keepFailed'));
		} finally {
			keeping = false;
		}
	}

	// The word's characters not studied yet (read for a word card; a one-character word has none).
	let characters = $state.raw<WordCharacter[]>([]);
	let addingChars = $state(false);
	let addedChars = $state(0);
	let charsError = $state('');
	$effect(() => {
		const id = entryId;
		const ws = workspaceId;
		characters = [];
		addedChars = 0;
		charsError = '';
		if (!word || isCharacter) return;
		let live = true;
		Promise.all([getEntry(id), getStudyData(session.study, ws)]).then(
			([entry, data]) => {
				if (live) characters = charactersToAdd(id, entry.written, entry.characters ?? [], data.cards);
			},
			() => {
				// Offline or gone: the choice is not offered.
			}
		);
		return () => void (live = false);
	});

	async function addCharacters(): Promise<void> {
		const chosen = characters;
		const ws = workspaceId;
		const deckIds = [...card.deckIds];
		addingChars = true;
		charsError = '';
		let added = 0;
		try {
			for (const c of chosen) {
				await addCard(session.study, ws, c.id, { written: c.written, entryKind: 'character', deckIds });
				added += 1;
			}
		} catch (err) {
			charsError = errorText(err, t('flashcards.rescue.chars.failed'));
		} finally {
			addedChars = added;
			characters = chosen.slice(added);
			addingChars = false;
			if (added > 0) void focusOn(() => charsLine);
		}
	}

	// Start over asks first; focus moves to the confirm and back to the trigger on Cancel (both replace each other).
	let confirmingRestart = $state(false);
	let restartGroup = $state<HTMLElement | null>(null);
	let restartTrigger = $state<HTMLElement | null>(null);
	async function askRestart(ask: boolean): Promise<void> {
		confirmingRestart = ask;
		await tick();
		const target = ask ? restartGroup : restartTrigger;
		target?.querySelector<HTMLElement>('button')?.focus();
	}
</script>

<div class="rescue">
	<p class="intro">{t('flashcards.rescue.intro')}</p>

	{#if showHook}
		<section aria-labelledby={`${uid}-hook`}>
			<SectionHeading id={`${uid}-hook`} level={3} text={t('flashcards.rescue.hook.title')} />
			{#if hook !== null}
				<p class="hook" data-memory-hook tabindex="-1" bind:this={hookText}>{hook.text}</p>
				<p class="muted small">{t('flashcards.rescue.hook.by', { model: hook.model })}</p>
				{#if kept}
					<p class="muted" role="status" tabindex="-1" bind:this={keptLine}>
						{t('flashcards.rescue.hook.kept')}
					</p>
				{:else}
					<div class="pair">
						<Button variant="primary" disabled={keeping} onclick={() => void keepHook()}>
							{t('flashcards.rescue.hook.keep')}
						</Button>
						<Button
							variant="plain"
							tone="muted"
							disabled={writing || keeping}
							onclick={() => void writeHook()}
						>
							{t('flashcards.rescue.hook.again')}
						</Button>
					</div>
				{/if}
			{:else}
				<p class="muted">{t('flashcards.rescue.hook.text')}</p>
				<Button variant="secondary" disabled={writing} onclick={() => void writeHook()}>
					{writing ? t('flashcards.rescue.hook.writing') : t('flashcards.rescue.hook.write')}
				</Button>
			{/if}
			{#if hookError}<p class="error" role="alert">{hookError}</p>{/if}
		</section>
	{/if}

	{#if characters.length > 0 || addedChars > 0}
		<section aria-labelledby={`${uid}-chars`}>
			<SectionHeading id={`${uid}-chars`} level={3} text={t('flashcards.rescue.chars.title')} />
			{#if characters.length > 0}
				<p class="muted">
					{t('flashcards.rescue.chars.text', { count: characters.length })}
					<span class="chars" lang={studyLang(language)}>{characters.map((c) => c.written).join(' ')}</span>
				</p>
				<Button variant="secondary" disabled={addingChars} onclick={() => void addCharacters()}>
					{t('flashcards.rescue.chars.add', { count: characters.length })}
				</Button>
			{/if}
			{#if addedChars > 0}
				<p class="muted" role="status" tabindex="-1" bind:this={charsLine}>
					{t('flashcards.rescue.chars.added', { count: addedChars })}
				</p>
			{/if}
			{#if charsError}<p class="error" role="alert">{charsError}</p>{/if}
		</section>
	{/if}

	<section aria-labelledby={`${uid}-rest`}>
		<SectionHeading id={`${uid}-rest`} level={3} text={t('flashcards.rescue.rest.title')} />
		<p class="muted">{t('flashcards.rescue.rest.text')}</p>
		<div class="pair">
			{#each REST_DAYS as days (days)}
				<Button variant="secondary" disabled={busy} onclick={() => onchange(restChange(today, days))}>
					{t('flashcards.rescue.rest.days', { count: days })}
					<small class="back">
						{t('flashcards.rescue.rest.back', { day: formatDay(addDays(today, days)) })}
					</small>
				</Button>
			{/each}
		</div>
	</section>

	<section aria-labelledby={`${uid}-restart`}>
		<SectionHeading id={`${uid}-restart`} level={3} text={t('flashcards.rescue.restart.title')} />
		<p class="muted">{t('flashcards.rescue.restart.text')}</p>
		{#if confirmingRestart}
			<div class="pair" role="group" aria-label={t('flashcards.rescue.restart.title')} bind:this={restartGroup}>
				<Button variant="plain" tone="muted" onclick={() => void askRestart(false)}>
					{t('common.action.cancel')}
				</Button>
				<Button
					variant="plain"
					tone="danger"
					disabled={busy}
					onclick={() => {
						confirmingRestart = false;
						onchange({ type: 'restart', at: new Date().toISOString() });
					}}
				>
					{t('flashcards.rescue.restart.confirm')}
				</Button>
			</div>
		{:else}
			<div class="pair" bind:this={restartTrigger}>
				<Button variant="plain" tone="muted" disabled={busy} onclick={() => void askRestart(true)}>
					{t('flashcards.rescue.restart.start')}
				</Button>
			</div>
		{/if}
	</section>
</div>

<style>
	.rescue {
		display: grid;
		gap: var(--space-3);
	}

	section {
		display: grid;
		gap: var(--space-2);
		justify-items: start;
	}

	.intro,
	.muted,
	.hook {
		margin: 0;
	}

	.muted {
		color: var(--readable-muted);
	}

	.small {
		font-size: var(--font-size-label);
	}

	.hook {
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius);
		background: var(--panel);
		box-shadow: inset 0 0 0 1px var(--line);
	}

	.chars {
		color: var(--text);
		font-size: var(--font-size-l);
	}

	.back {
		display: block;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

	.pair {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.error {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-bad);
	}
</style>
