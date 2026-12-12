<script lang="ts">
	// Assign something to a class (#187; #364 AssignForm board): a bottom sheet — what kind (an underline choice: deck,
	// text, grammar lesson, course unit), which one (a radio list of what the app has for this group, under its pack
	// or course), when it is due (none or a date) and a note to the class; one primary Assign. The server checks the
	// choice again (assignment_target_unknown).
	//
	// API: <AssignForm bind:open groupId groupName onassigned />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { createAssignment, type AssignmentKind } from '#lib/api/classes.ts';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { Button, Field, InlineChoice, RadioList, Sheet } from '#lib/ui/index.ts';
	import { KINDS, LIMITS, validDueDate } from './assignments';
	import { kindLabel, noTargets } from './labels';
	import { loadTargets, type TargetGroup } from './targets';

	let {
		open = $bindable(false),
		groupId,
		groupName,
		onassigned
	}: { open?: boolean; groupId: number; groupName: string; onassigned: () => void } = $props();

	const language = getLanguage();
	let kind = $state<string>('deck');
	let target = $state('');
	let dueKind = $state('none');
	let due = $state('');
	let note = $state('');
	let targets = $state<TargetGroup[] | null>(null);
	let busy = $state(false);
	let error = $state('');

	$effect(() => {
		const k = kind as AssignmentKind;
		targets = null;
		target = '';
		loadTargets(k, groupId, language).then(
			(g) => {
				if (k === kind) targets = g;
			},
			() => (targets = [])
		);
	});

	const options = $derived(
		(targets ?? []).flatMap((g) =>
			g.options.map((o) => ({ value: o.value, label: o.label, sub: g.label || undefined }))
		)
	);
	const dueError = $derived(
		dueKind === 'date' && due !== '' && !validDueDate(due) ? t('groups.class.assign.dueInvalid') : ''
	);
	const ready = $derived(target !== '' && !busy && dueError === '' && !(dueKind === 'date' && due === ''));

	async function assign(e: SubmitEvent): Promise<void> {
		e.preventDefault();
		if (!ready) return;
		busy = true;
		error = '';
		try {
			await createAssignment(groupId, {
				kind: kind as AssignmentKind,
				target,
				note: note.trim(),
				dueDate: dueKind === 'date' ? due : null
			});
			open = false;
			note = '';
			due = '';
			dueKind = 'none';
			onassigned();
		} catch (err) {
			error = errorText(err, t('groups.class.error.action'));
		} finally {
			busy = false;
		}
	}
</script>

<Sheet
	bind:open
	label={t('groups.class.assign.titleNamed', { name: groupName })}
	title={t('groups.class.assign.titleNamed', { name: groupName })}
>
	<form class="assign" onsubmit={assign}>
		<InlineChoice
			label={t('groups.class.assign.kind')}
			bind:value={kind}
			options={KINDS.map((k) => ({ value: k, label: kindLabel(k) }))}
		/>
		{#if targets === null}
			<p class="quiet" role="status">{t('groups.class.loading')}</p>
		{:else if options.length === 0}
			<p class="quiet">{noTargets(kind as AssignmentKind)}</p>
		{:else}
			<RadioList label={t('groups.class.assign.target')} bind:value={target} {options} />
		{/if}
		<InlineChoice
			label={t('groups.class.assign.due')}
			bind:value={dueKind}
			options={[
				{ value: 'none', label: t('groups.class.assign.dueNone') },
				{ value: 'date', label: t('groups.class.assign.dueDate') }
			]}
		/>
		{#if dueKind === 'date'}
			<Field label={t('groups.class.field.due')} type="date" bind:value={due} error={dueError} />
		{/if}
		<Field label={t('groups.class.assign.note')} multiline bind:value={note} maxlength={LIMITS.maxNote} />
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<Button type="submit" variant="primary" wide disabled={!ready} {busy}>{t('groups.class.assign.submit')}</Button>
	</form>
</Sheet>

<style>
	.assign {
		display: grid;
		gap: var(--space-4);
	}
	.quiet,
	.error {
		margin: 0;
		font-size: var(--font-size-s);
	}
	.quiet {
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
</style>
