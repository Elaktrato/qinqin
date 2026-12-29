<script lang="ts">
	// The Dictionary place's search form (#361): the search field with its photo and drawing buttons where the
	// workspace's language has them, and, where it has an on-screen keyboard (#712, Russian), the keyboard toggle and
	// the keyboard under the field, whose Search key submits the form. The search also runs as you type: after a short
	// pause (PAUSE_MS) the field hands its text to onpause, never in the middle of an input-method composition
	// (pinyin, kana), so a half-typed syllable is not searched.
	//
	// API: <SearchBox bind:query lang onsubmit onpause? />
	//   lang      the workspace's language; null while there is none (the field is off)
	//   onsubmit  the form's submit (the page runs the search)
	//   onpause   the text after a pause in typing (the page searches it unless it is already the shown search)
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { usesHan } from '#lib/languages/index.ts';
	import { useScreenKeyboard } from '#lib/languages/useScreenKeyboard.svelte.ts';
	import AnswerKeyboard from '#lib/components/AnswerKeyboard.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import SearchField from '#lib/ui/SearchField.svelte';
	import { photoLookupLanguage } from './photo/photoLookup';

	let {
		query = $bindable(''),
		lang,
		onsubmit,
		onpause
	}: {
		query?: string;
		lang: string | null;
		onsubmit: (event: SubmitEvent) => void;
		onpause?: (query: string) => void;
	} = $props();

	// Long enough to skip the words between keystrokes, short enough to feel live; at most one search per pause.
	const PAUSE_MS = 350;

	const session = useSession();
	const keyboard = useScreenKeyboard(() => lang ?? '');
	let form = $state<HTMLFormElement>();
	let field = $state<HTMLInputElement | HTMLTextAreaElement>();
	let composing = $state(false);

	$effect(() => {
		const text = query;
		if (composing || !onpause) return;
		const run = onpause;
		const timer = setTimeout(() => run(text), PAUSE_MS);
		return () => clearTimeout(timer);
	});
</script>

<form
	class="search"
	role="search"
	{onsubmit}
	bind:this={form}
	oncompositionstart={() => (composing = true)}
	oncompositionend={() => (composing = false)}
>
	<SearchField
		label={t('search.input.label')}
		name="q"
		data-testid="search-input"
		bind:value={query}
		bind:element={field}
		inputmode={keyboard.inputMode}
		placeholder={lang !== null
			? t('search.input.placeholder')
			: session.workspaces.loaded
				? t('search.input.selectWorkspace')
				: t('search.input.loadingWorkspaces')}
		disabled={lang === null}
	>
		{#snippet trail()}
			{#if lang !== null && photoLookupLanguage(lang)}
				<IconButton label={t('search.byPhoto')} icon="camera" href="/search/photo" />
			{/if}
			{#if lang !== null && usesHan(lang)}
				<IconButton label={t('search.byDrawing')} icon="draw" href="/search/draw" />
			{/if}
			{#if keyboard.offered}
				<IconButton
					label={t('common.keyboard.show')}
					icon="keyboard"
					pressed={keyboard.on}
					onclick={() => keyboard.toggle(field)}
				/>
			{/if}
		{/snippet}
	</SearchField>
	{#if keyboard.on}
		<div class="keys">
			<AnswerKeyboard
				{keyboard}
				target={field}
				enter={{ label: t('search.title'), run: () => form?.requestSubmit() }}
			/>
		</div>
	{/if}
</form>

<style>
	.keys {
		margin-top: var(--space-3);
	}
</style>
