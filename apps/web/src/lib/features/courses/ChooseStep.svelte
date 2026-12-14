<script lang="ts">
	// A set-up choice of the course (the Chinese start): which characters to learn (simplified or traditional, the
	// workspace's `script` setting) or how to see the sounds (pinyin, bopomofo or both, the workspace's romanisation
	// setting). The pick is saved at once and can be changed later in Settings → Reading aids; the lesson goes on once
	// a pick is saved.
	import type { CourseChoice } from '#lib/api/courses.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { hanScriptPatch } from '#lib/languages/hanScript.ts';
	import { RadioList } from '#lib/ui/index.ts';
	import { readingChoicePatch, type ReadingChoice } from './choices';

	let {
		choice,
		workspaceId,
		onpick,
		heading = $bindable(null)
	}: {
		choice: CourseChoice;
		workspaceId: number;
		onpick: (value: string) => void;
		heading?: HTMLElement | null;
	} = $props();

	const session = useSession();
	let saved = $state(false);
	let error = $state('');
	let value = $state('');

	const options = $derived(
		choice === 'script'
			? [
					{
						value: 'simplified',
						label: t('courses.choose.script.simplified'),
						sub: t('courses.choose.script.simplifiedNote')
					},
					{
						value: 'traditional',
						label: t('courses.choose.script.traditional'),
						sub: t('courses.choose.script.traditionalNote')
					}
				]
			: [
					{
						value: 'pinyin',
						label: t('courses.choose.reading.pinyin'),
						sub: t('courses.choose.reading.pinyinNote')
					},
					{
						value: 'bopomofo',
						label: t('courses.choose.reading.bopomofo'),
						sub: t('courses.choose.reading.bopomofoNote')
					},
					{
						value: 'both',
						label: t('courses.choose.reading.both'),
						sub: t('courses.choose.reading.bothNote')
					}
				]
	);

	// Nothing is picked for the learner: a setting is only shown as chosen once this step saved it.
	async function pick(next: string): Promise<void> {
		error = '';
		saved = false;
		try {
			const patch =
				choice === 'script'
					? hanScriptPatch(next === 'traditional' ? 'traditional' : 'simplified')
					: readingChoicePatch(next as ReadingChoice);
			await session.workspaces.setSettings(workspaceId, patch);
			saved = true;
			onpick(next);
		} catch {
			// Offline or a server error: the lesson goes on (the learner can set it in Settings later), and picking
			// another option tries again.
			error = t('courses.choose.saveFailed');
			onpick(next);
		}
	}

	const TITLE = { script: 'courses.choose.script.title', reading: 'courses.choose.reading.title' } as const;
</script>

<section class="choose">
	<h2 tabindex="-1" bind:this={heading}>{t(TITLE[choice])}</h2>
	<RadioList label={t(TITLE[choice])} bind:value {options} onchange={(v) => void pick(v)} />
	{#if saved}<p class="note">{t('courses.choose.later')}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.choose {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	h2 {
		margin: 0;
		font-size: var(--font-size-l);
	}

	h2:focus {
		outline: none;
	}

	p {
		margin: 0;
	}

	.note {
		color: var(--readable-muted);
	}

	.error {
		color: var(--readable-bad);
		font-weight: var(--weight-medium);
	}
</style>
