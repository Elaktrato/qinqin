<script lang="ts">
	// Settings → Study → Scheduling and leeches (#366, the SettingsScheduling board): the learner's leech policy (#66, docs/contracts/study/leeches.json): after how many
	// lapses a card is a leech and what happens then. One user-global row (`leech-policy`) for every
	// workspace; read fresh before each write so another device's change is kept.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { keyedData } from '#lib/sync/keyed.ts';
	import { saveLeechPolicy } from '#lib/studycore/commands/keyed.ts';
	import {
		LEECH_ACTIONS,
		LEECH_POLICY_KEY,
		parseLeechPolicy,
		writeLeechPolicy,
		type LeechAction,
		type LeechPolicy
	} from '#lib/studycore/leech.ts';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
	import { LEECHES_QUERY } from '#lib/features/flashcards/session/leechStep.ts';
	import { thresholdChoices } from './leechForm';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Row from '#lib/ui/Row.svelte';

	const session = useSession();
	let {
		load = () => keyedData(null).find(LEECH_POLICY_KEY),
		save = (row: Record<string, unknown>) => saveLeechPolicy(session.study, row)
	}: {
		/** Reads the stored row (null: none); a component test passes its own. */
		load?: () => Promise<unknown>;
		save?: (row: Record<string, unknown>) => Promise<void>;
	} = $props();
	let policy = $state<LeechPolicy | null>(null);
	let loadFailed = $state(false);
	let busy = $state(false);
	let error = $state('');
	let status = $state('');

	onMount(() => {
		load()
			.then((row) => (policy = parseLeechPolicy(row)))
			.catch(() => (loadFailed = true));
	});

	const ACTION_LABELS: Record<LeechAction, string> = {
		tag: t('settings.leeches.action.tag'),
		suspend: t('settings.leeches.action.suspend'),
		off: t('settings.leeches.action.off')
	};
	const actionOptions = LEECH_ACTIONS.map((action) => ({ value: action, label: ACTION_LABELS[action] }));
	const thresholdOptions = $derived(
		thresholdChoices(policy?.threshold ?? null).map((n) => ({
			value: String(n),
			label: t('settings.leeches.thresholdOption', { count: n })
		}))
	);

	async function change(patch: Partial<LeechPolicy>): Promise<void> {
		if (policy === null) return;
		const next = { ...policy, ...patch };
		if (next.threshold === policy.threshold && next.action === policy.action) return;
		busy = true;
		error = '';
		status = '';
		try {
			const base = await load();
			await save(writeLeechPolicy(base, next));
			policy = next;
			status = t('settings.leeches.saved');
		} catch (err) {
			error = errorText(err, t('settings.saveFailed'));
		} finally {
			busy = false;
		}
	}

	function onThreshold(raw: string): void {
		const n = Number(raw);
		if (Number.isInteger(n)) void change({ threshold: n });
	}

	function onAction(raw: string): void {
		const action = LEECH_ACTIONS.find((a) => a === raw);
		if (action !== undefined) void change({ action });
	}
</script>

<Section title={t('settings.leeches.title')}>
	<div class="leeches" data-leech-settings>
		<p class="note">{t('settings.leeches.intro')}</p>
		{#if loadFailed}
			<p class="error" role="alert">{t('settings.leeches.loadFailed')}</p>
		{:else if policy !== null}
			<div class="fields">
				<Select
					label={t('settings.leeches.threshold')}
					value={String(policy.threshold)}
					options={thresholdOptions}
					disabled={busy}
					onchange={(e) => onThreshold(e.currentTarget.value)}
				/>
				<Select
					label={t('settings.leeches.action')}
					value={policy.action}
					options={actionOptions}
					disabled={busy}
					onchange={(e) => onAction(e.currentTarget.value)}
				/>
			</div>
			<p class="note">{t('settings.leeches.hint')}</p>
			<Row label={t('settings.leeches.show')} href={`${flashcardsHref({ view: 'cards' })}?${LEECHES_QUERY}`} />
		{/if}
		<p class="visually-hidden" role="status" aria-live="polite">{status}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
</Section>

<style>
	.leeches {
		display: grid;
		gap: var(--space-2);
	}
	.fields {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr));
		gap: var(--space-3);
	}
	.note,
	p {
		margin: 0;
	}
	.note {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
