<script lang="ts">
	// Under the translation drill on the Practice list (#307): the way to a new exercise.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import { practiceHref } from '../route';
	import type { DrillOverviewProps } from '../types';

	let { items }: DrillOverviewProps = $props();
</script>

<div class="new">
	<Button variant={items.length === 0 ? 'primary' : 'secondary'} href={practiceHref({ view: 'translate' })}>{t('practice.translation.start')}</Button>
</div>

<style>
	.new {
		margin-top: var(--space-2);
	}
</style>
