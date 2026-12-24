<script lang="ts">
	// One question of the particle drill (Korean plan K19): a short Korean frame with the noun and a blank, and four
	// particles to choose from, each shown on the noun (책이, 책가, 책은, 책을). After the answer the particle is shown in
	// the blank. The component stays mounted across items; a pick counts only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type ParticleItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as ParticleItemData);
	const lang = studyLang('ko');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	const choices = $derived(data.choices.map((value) => ({ value, label: `${data.noun}${value}` })));
</script>

<div class="question">
	<p class="ask">{t('practice.particles.ask')}</p>
	<p class="frame" {lang} data-testid="particle-frame">
		{data.before}{data.noun}{#if done}<strong>{data.answer}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.particles.gap')}
			>
				___
			</span>{/if}{data.after}
	</p>
</div>
<ChoiceGrid
	label={t('practice.particles.choicesLabel')}
	{choices}
	answered={done}
	right={data.answer}
	{picked}
	big
	{lang}
	onpick={pick}
/>

<style>
	.question {
		display: grid;
		gap: var(--space-1);
	}
	.ask {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.frame {
		margin: 0;
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.frame strong {
		font-weight: var(--weight-bold);
	}
</style>
