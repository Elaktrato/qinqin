<script lang="ts">
	// Suggest a correction of one field of an entry (#333): what is wrong (reading, meaning, part of speech, measure
	// word, example), the new value, for everyone on the server or one of the learner's groups, a reason and an
	// optional source link. The licence it is shared under and who reviews it are said before sending. The reading
	// starts from the readings the page shows, so a personal edit becomes a suggestion in one step.
	//
	// API: <SuggestCorrection entry initialKind? onclose />
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { CORRECTION_KINDS, suggestCorrection, type CorrectionKind } from '#lib/api/corrections.ts';
	import { myGroups, type GroupView } from '#lib/api/groups.ts';
	import type { Entry } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { buildPatch, CORRECTION_LIMITS, entryLicense, senseChoices, type CorrectionForm } from './corrections';
	import { kindLabel } from './labels';

	let {
		entry,
		initialKind = 'reading',
		onclose
	}: { entry: Entry; initialKind?: CorrectionKind; onclose: (sent: boolean) => void } = $props();

	// The initial kind is read once, when the form opens.
	// svelte-ignore state_referenced_locally
	let kind = $state<CorrectionKind>(initialKind);
	let scope = $state('server');
	let groups = $state<GroupView[]>([]);
	const choices = $derived(senseChoices(entry.senseGroups ?? []));
	// The sense kinds: a sense of a group dictionary only for that group (the server checks which group).
	const senseOptions = $derived(
		choices
			.filter((c) => !c.group || scope !== 'server')
			.map((c) => ({
				value: c.key,
				label:
					c.ord < 0
						? t('entry.corrections.form.addSense', { dictionary: c.dictionaryName })
						: `${c.dictionaryName} ${c.ord + 1}: ${c.glosses.join('; ')}`
			}))
	);
	// svelte-ignore state_referenced_locally
	let form = $state<CorrectionForm>({
		readings: entry.readings.map((r) => ({ type: r.type, value: r.value })),
		sense: '',
		glosses: '',
		pos: '',
		exampleText: '',
		exampleTranslation: ''
	});
	let reason = $state('');
	let source = $state('');
	let busy = $state(false);
	let error = $state('');

	// Picking a sense starts its fields from what the dictionary says (a measure word: a CL: line).
	function pickSense(key: string): void {
		form.sense = key;
		const c = choices.find((x) => x.key === key);
		if (!c) return;
		form.glosses = c.ord < 0 && kind === 'measureWord' ? 'CL:' : c.glosses.join('\n');
		form.pos = c.pos.join(', ');
	}
	$effect(() => {
		if (
			(kind === 'meaning' || kind === 'partOfSpeech' || kind === 'measureWord') &&
			!senseOptions.some((o) => o.value === form.sense)
		) {
			pickSense(senseOptions[0]?.value ?? '');
		}
	});

	onMount(() => {
		myGroups().then(
			(list) => (groups = list.filter((g) => g.status === 'active')),
			() => undefined
		);
	});

	const license = $derived(entryLicense(kind, form.sense, entry.senseGroups ?? []));
	const groupName = $derived(groups.find((g) => String(g.id) === scope)?.name ?? '');
	const senseKind = $derived(kind === 'meaning' || kind === 'partOfSpeech' || kind === 'measureWord');

	async function send(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (busy) return;
		busy = true;
		error = '';
		try {
			await suggestCorrection(entry.id, {
				kind,
				groupId: scope === 'server' ? undefined : Number(scope),
				patch: buildPatch(kind, form),
				reason,
				source
			});
			onclose(true);
		} catch (err) {
			error = errorText(err, t('entry.corrections.form.failed'));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('entry.corrections.form.title')} level={3}>
	<form class="suggest" onsubmit={send}>
		<Select
			label={t('entry.corrections.form.kind')}
			bind:value={kind}
			options={CORRECTION_KINDS.map((k) => ({ value: k, label: kindLabel(k) }))}
		/>
		{#if kind === 'reading'}
			{#each form.readings as reading, i (i)}
				<Field
					label={t('entry.corrections.form.reading', { type: reading.type })}
					bind:value={form.readings[i].value}
					lang={studyLang(entry.language)}
				/>
			{/each}
		{:else if senseKind}
			<Select
				label={t('entry.corrections.form.sense')}
				value={form.sense}
				options={senseOptions}
				onchange={(e) => pickSense((e.currentTarget as HTMLSelectElement).value)}
			/>
			{#if kind === 'partOfSpeech'}
				<Field label={t('entry.corrections.form.pos')} bind:value={form.pos} />
			{/if}
			<Field
				label={t('entry.corrections.form.glosses')}
				bind:value={form.glosses}
				multiline
				hint={kind === 'measureWord' ? t('entry.corrections.form.measureHint') : undefined}
			/>
		{:else}
			<Field
				label={t('entry.corrections.form.exampleText')}
				bind:value={form.exampleText}
				lang={studyLang(entry.language)}
			/>
			<Field label={t('entry.corrections.form.exampleTranslation')} bind:value={form.exampleTranslation} />
		{/if}
		<Select
			label={t('entry.corrections.form.scope')}
			bind:value={scope}
			options={[
				{ value: 'server', label: t('entry.corrections.form.everyone') },
				...groups.map((g) => ({ value: String(g.id), label: g.name }))
			]}
		/>
		<Field
			label={t('entry.corrections.form.reason')}
			bind:value={reason}
			multiline
			maxlength={CORRECTION_LIMITS.reason}
			required
		/>
		<Field
			label={t('entry.corrections.form.source')}
			bind:value={source}
			type="url"
			maxlength={CORRECTION_LIMITS.source}
		/>
		<p class="muted">
			{t('entry.corrections.form.license', { license })}
			{scope === 'server'
				? t('entry.corrections.form.reviewed')
				: t('entry.corrections.form.reviewedGroup', { group: groupName })}
		</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<Button type="submit" variant="primary" {busy}>{t('entry.corrections.form.submit')}</Button>
			<Button disabled={busy} onclick={() => onclose(false)}>{t('common.action.cancel')}</Button>
		</div>
	</form>
</Section>

<style>
	.suggest {
		display: grid;
		gap: var(--space-3);
		max-inline-size: 40rem;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.muted {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}
</style>
