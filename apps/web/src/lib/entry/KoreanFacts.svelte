<script lang="ts">
	// The line under a Korean headword (plan K8, owner answer Q5 a): the word's Hanja (學校) with each Han character
	// linked to its character page once one is found, a loanword's source form (television), and whether the entry
	// is one of the dictionary's grammar expressions (-거든요). From the ko-words attrs (koreanFacts.ts). A word with
	// none of these draws nothing. Hanja are shown here only, never in the Reader (Q5 a).
	import { search } from '#lib/api/search.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { hanjaOf, isGrammarExpression, koreanOrigin } from './koreanFacts';

	let {
		language,
		attrs,
		find = (char: string) => search(language, char, { kind: 'character' })
	}: {
		language: string;
		attrs: Readonly<Record<string, string>> | undefined;
		/** A search of the study language's characters (a test passes its own). */
		find?: (char: string) => Promise<readonly { id: number; written: string; kind: string }[]>;
	} = $props();

	const origin = $derived(koreanOrigin(attrs));
	const grammar = $derived(isGrammarExpression(attrs));
	const lang = $derived(studyLang(language));

	// Each Han character's page, once its search finds a character entry written so; until then the character is
	// plain text.
	let pages = $state.raw<ReadonlyMap<string, string>>(new Map());
	$effect(() => {
		const chars = hanjaOf(origin);
		pages = new Map();
		if (chars.length === 0) return;
		let live = true;
		void Promise.all(
			chars.map(async (char): Promise<[string, string] | null> => {
				try {
					const hit = (await find(char)).find((h) => h.kind === 'character' && h.written === char);
					return hit ? [char, `/entry/${hit.id}`] : null;
				} catch {
					return null;
				}
			})
		).then((found) => {
			if (live) pages = new Map(found.filter((f) => f !== null));
		});
		return () => {
			live = false;
		};
	});
</script>

{#if origin !== null || grammar}
	<p class="korean-facts" data-testid="korean-facts">
		{#if origin !== null}<span class="fact">
				{origin.kind === 'hanja' ? t('entry.korean.hanja') : t('entry.korean.loanword')}
				<span class="origin" lang={origin.kind === 'hanja' ? lang : undefined}>
					{#each origin.parts as part, i (i)}{#if part.han && pages.has(part.text)}<a
								href={pages.get(part.text)}
							>
								{part.text}
							</a>{:else}{part.text}{/if}{/each}
				</span>
			</span>{/if}{#if origin !== null && grammar}<span class="sep" aria-hidden="true">
				{' · '}
			</span>{/if}{#if grammar}<span class="fact">{t('entry.korean.grammarExpression')}</span>{/if}
	</p>
{/if}

<style>
	.korean-facts {
		margin: 0;
		color: var(--readable-muted);
	}
	.origin {
		color: var(--text);
	}
	a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}
</style>
