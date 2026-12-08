<script lang="ts">
	import { onMount } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { DEFAULT_LIMITS, type LimitPair } from '#lib/studycore/limits.ts';
	import { saveDeckLimits } from '#lib/features/flashcards/commands/settings.ts';
	import { getStudyData } from '#lib/studycore/data.ts';
		import { deckFieldFrom, deckRowFrom, type FieldMode, type FieldState } from './limitsForm';
	import { Button, InlineChoice, Stepper } from '#lib/ui/index.ts';
	import { MAX_LIMIT } from '#lib/studycore/limits.ts';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	// The per-deck daily limit control (deck settings page, General included; v0.11.0 DeckSettings board, #360): each
	// field follows the workspace, has its own number (a stepper), or is unlimited — an inline choice per limit, and
	// Save limits.
	let { deckId, deckName }: { deckId: string; deckName: string } = $props();

	let newState = $state<FieldState>({ mode: 'workspace', value: '' });
	let reviewsState = $state<FieldState>({ mode: 'workspace', value: '' });
	let workspaceRow = $state.raw<Partial<LimitPair> | null>(null);
	let loaded = $state(false);
	let busy = $state(false);
	let message = $state('');
	let error = $state('');

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const newWorkspace = $derived(workspaceRow?.new === undefined ? DEFAULT_LIMITS.new : workspaceRow.new);
	const reviewsWorkspace = $derived(
		workspaceRow?.reviews === undefined ? DEFAULT_LIMITS.reviews : workspaceRow.reviews
	);

	/** The workspace whose limits the form holds: set together with them, and the one Save writes (#174). */
	let loadedWorkspace = $state<number | null>(null);

	async function load(force = false): Promise<void> {
		const ws = loadedWorkspace ?? workspaceId;
		if (ws === null) return;
		try {
			const data = await getStudyData(session.study, ws, { force });
			// A late answer for a workspace no longer the form's is dropped.
			if (loadedWorkspace !== null && ws !== loadedWorkspace) return;
			loadedWorkspace = ws;
			workspaceRow = data.limits?.workspace ?? null;
			const row = data.limits?.decks[deckId] ?? null;
			newState = deckFieldFrom(row, 'new');
			reviewsState = deckFieldFrom(row, 'reviews');
			loaded = true;
		} catch {
			error = t('settings.deckLimits.loadFailed');
		}
	}
	onMount(() => void load());

	const workspaceText = (value: number | null): string =>
		t('settings.deckLimits.workspace', { value: value === null ? t('settings.limits.unlimited') : value });
	const modes = (workspaceValue: number | null) => [
		{ value: 'workspace', label: workspaceText(workspaceValue) },
		{ value: 'value', label: t('settings.deckLimits.own') },
		{ value: 'unlimited', label: t('settings.limitField.unlimited') }
	];
	// Switching to an own number starts from what applies now.
	function setMode(state: FieldState, mode: string, start: number | null): FieldState {
		const value = state.value !== '' ? state.value : String(start ?? 0);
		return { mode: mode as FieldMode, value };
	}
	const numberOf = (state: FieldState): number => {
		const n = Number(state.value);
		return Number.isFinite(n) ? n : 0;
	};

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		message = '';
		error = '';
		// The workspace whose limits the form shows, captured now (#174).
		const ws = loadedWorkspace;
		if (ws === null) return;
		const plan = deckRowFrom(newState, reviewsState);
		if ('error' in plan) {
			error = plan.error;
			return;
		}
		busy = true;
		try {
			await saveDeckLimits(session.study, ws, deckId, plan.row);
			message = t('common.state.saved');
			await load(true);
		} catch {
			error = t('settings.deckLimits.saveFailed');
		} finally {
			busy = false;
		}
	}
</script>

{#if loaded}
	<form class="limits" novalidate onsubmit={save} aria-label={t('settings.deckLimits.label', { deck: deckName })}>
		<InlineChoice
			label={t('settings.deckLimits.newPerDay')}
			value={newState.mode}
			options={modes(newWorkspace)}
			onchange={(mode) => (newState = setMode(newState, mode, newWorkspace))}
		/>
		{#if newState.mode === 'value'}
			<Stepper
				label={t('settings.deckLimits.newPerDay')}
				value={numberOf(newState)}
				min={0}
				max={MAX_LIMIT}
				lessLabel={t('settings.deckLimits.less')}
				moreLabel={t('settings.deckLimits.more')}
				onchange={(n) => (newState = { mode: 'value', value: String(n) })}
			/>
		{/if}
		<InlineChoice
			label={t('settings.deckLimits.reviewsPerDay')}
			value={reviewsState.mode}
			options={modes(reviewsWorkspace)}
			onchange={(mode) => (reviewsState = setMode(reviewsState, mode, reviewsWorkspace))}
		/>
		{#if reviewsState.mode === 'value'}
			<Stepper
				label={t('settings.deckLimits.reviewsPerDay')}
				value={numberOf(reviewsState)}
				min={0}
				max={MAX_LIMIT}
				step={10}
				lessLabel={t('settings.deckLimits.less')}
				moreLabel={t('settings.deckLimits.more')}
				onchange={(n) => (reviewsState = { mode: 'value', value: String(n) })}
			/>
		{/if}
		<div class="save">
			<Button type="submit" disabled={busy}>{t('settings.deckLimits.save')}</Button>
			{#if message}<span role="status">{message}</span>{/if}
		</div>
	</form>
{/if}
{#if error}
	<p class="error" role="alert">{error}</p>
{/if}

<style>
	.save {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
		margin-top: var(--space-3);
		color: var(--readable-muted);
	}
	.error {
		margin-block: var(--space-2);
		color: var(--readable-bad);
	}
</style>
