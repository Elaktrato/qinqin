<script lang="ts">
	// A Korean word page's own sections (plan K8), from the ko-words attrs (koreanFacts.ts): the dictionary's sample
	// forms (활용: 가객이 [가개기]), folded under "Forms", each with its standard pronunciation where it differs from
	// the spelling (ruling 8.4); and its related words (synonyms, antonyms, short and full forms, sound variants,
	// honorific and humble forms, derived words, see also), each a search link. A word without them draws nothing.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { koreanForms, koreanRelated, type RelatedGroup } from './koreanFacts';

	let {
		language,
		attrs,
		word
	}: { language: string; attrs: Readonly<Record<string, string>> | undefined; word: string } = $props();

	const forms = $derived(koreanForms(attrs));
	const related = $derived(koreanRelated(attrs, word));
	const lang = $derived(studyLang(language));

	const GROUP: Record<RelatedGroup, () => string> = {
		synonym: () => t('entry.korean.related.synonym'),
		antonym: () => t('entry.korean.related.antonym'),
		derivative: () => t('entry.korean.related.derivative'),
		short: () => t('entry.korean.related.short'),
		full: () => t('entry.korean.related.full'),
		variant: () => t('entry.korean.related.variant'),
		honorific: () => t('entry.korean.related.honorific'),
		humble: () => t('entry.korean.related.humble'),
		see: () => t('entry.korean.related.see')
	};
</script>

{#if forms.length > 0}
	<details class="section korean-forms" data-testid="korean-forms">
		<summary>{t('entry.korean.forms')}</summary>
		<ul class="forms" {lang}>
			{#each forms as form (form.written)}
				<li>
					{form.written}{#if form.pron !== null}{' '}<span class="pron">[{form.pron}]</span>{/if}
				</li>
			{/each}
		</ul>
	</details>
{/if}
{#if related.length > 0}
	<section class="section korean-related" aria-labelledby="korean-related-heading" data-testid="korean-related">
		<SectionHeading id="korean-related-heading" text={t('entry.page.related')} />
		<dl class="groups">
			{#each related as row (row.group)}
				<div class="group">
					<dt>{GROUP[row.group]()}</dt>
					<dd>
						{#each row.words as w, i (w)}{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}<a
								href={`/search?q=${encodeURIComponent(w)}`}
								{lang}
							>
								{w}
							</a>{/each}
					</dd>
				</div>
			{/each}
		</dl>
	</section>
{/if}

<style>
	summary {
		cursor: pointer;
		font-weight: var(--weight-strong);
	}
	.forms {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
		font-size: var(--font-size-m);
	}
	.pron {
		color: var(--readable-muted);
	}
	.groups {
		display: grid;
		gap: var(--space-2);
		margin: 0;
	}
	.group {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: baseline;
	}
	dt {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	dd {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		font-size: var(--font-size-m);
	}
	dd a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}
	.sep {
		color: var(--readable-muted);
	}
</style>
