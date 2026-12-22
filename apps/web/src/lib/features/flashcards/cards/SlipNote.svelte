<script lang="ts">
	// What a typed answer graded right as a slip had wrong (#745; Portuguese plan rulings 8.6 and P1.9), said after
	// "Correct!": its accents, a spelling from before 1990, or its hyphens. The answer the card shows is the right
	// spelling. Nothing for an exact answer.
	import { t } from '#lib/i18n/index.ts';
	import type { Slip } from '#lib/languages/typedSpelling.ts';

	let { slip }: { slip: Slip | null | undefined } = $props();

	const TEXT: Record<Slip, () => string> = {
		marks: () => t('flashcards.card.slip.marks'),
		older: () => t('flashcards.card.slip.older'),
		hyphen: () => t('flashcards.card.slip.hyphen')
	};
</script>

{#if slip}{' '}<span class="slip" data-testid="typed-slip" data-slip={slip}>{TEXT[slip]()}</span>{/if}

<style>
	.slip {
		color: var(--readable-muted);
		font-weight: var(--weight-regular);
	}
</style>
