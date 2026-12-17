<script lang="ts">
	// The Import board (#362, design §10 "Read"): /reader/import. A back button and the title, then Your own text (the
	// import panel: paste, a file or a web address, then its check step) and the Free libraries — each source with
	// texts in the workspace language, a row to its tab of the source browser. Without the upload permission (#319)
	// or in a language the reader does not support, the panel gives way to a line saying why; the libraries stay.
	import { t } from '#lib/i18n/index.ts';
	import { listSources } from '#lib/api/library.ts';
	import type { SourceInfo } from '#lib/api/types.ts';
	import { useSession } from '#lib/context/context.ts';
	import { languageLabel } from '#lib/languages/index.ts';
	import { IconButton, Row, SectionHeading, StateNote } from '#lib/ui/index.ts';
	import ImportPanel from './ImportPanel.svelte';
	import { apiErrorMessage } from './errors';
	import { FEEDS_HREF, LIBRARY_HREF, VIDEO_HREF, sourceTabHref } from './route';
	import { initialUploadLanguage } from './uploadLanguage';
	import type { Book } from '#lib/api/types.ts';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const workspaceId = $derived(workspace?.id ?? null);
	const bookLanguage = $derived(initialUploadLanguage(workspace?.language ?? null));

	let sources = $state<SourceInfo[] | null>(null);
	let sourcesError = $state('');
	const here = $derived(
		(sources ?? []).filter((s) => workspace !== null && s.languages.includes(workspace.language))
	);

	$effect(() => {
		let alive = true;
		listSources().then(
			(list) => alive && (sources = list),
			(err) => alive && (sourcesError = apiErrorMessage(err, 'list'))
		);
		return () => (alive = false);
	});

	/** The panel says the text was added and links it; nothing else here changes. */
	function imported(_book: Book): void {}
</script>

<div class="page-body import-view">
	<div class="top">
		<IconButton icon="back" label={t('reader.sources.back')} href={LIBRARY_HREF} />
		<h1>{t('reader.import.heading')}</h1>
	</div>

	{#if workspace}
		<section aria-labelledby="own-heading">
			<SectionHeading id="own-heading" text={t('reader.import.own')} />
			{#if bookLanguage && workspaceId !== null}
				{#if session.permissions.can('uploadTexts')}
					<p class="hint">{t('reader.import.hint', { language: languageLabel(bookLanguage) })}</p>
					{#key workspaceId}<ImportPanel {workspaceId} language={bookLanguage} onimported={imported} />{/key}
				{:else}
					<p class="hint">{t('groups.permissions.off.uploadTexts')}</p>
				{/if}
			{:else}
				<p class="hint">{t('reader.library.unsupported')}</p>
			{/if}
		</section>

		{#if bookLanguage}
			<section aria-labelledby="video-heading">
				<SectionHeading id="video-heading" text={t('reader.import.video')} />
				<Row label={t('reader.import.watchVideo')} sub={t('reader.import.watchVideoSub')} href={VIDEO_HREF} />
			</section>

			<section aria-labelledby="feeds-heading">
				<SectionHeading id="feeds-heading" text={t('reader.import.feeds')} />
				<Row label={t('reader.import.followFeeds')} sub={t('reader.import.followFeedsSub')} href={FEEDS_HREF} />
			</section>
		{/if}

		<section aria-labelledby="libraries-heading">
			<SectionHeading id="libraries-heading" text={t('reader.import.libraries')} />
			{#if sourcesError}
				<StateNote kind="error" layout="inline" text={sourcesError} />
			{:else if sources === null}
				<p class="hint">{t('reader.sources.loading')}</p>
			{:else if here.length === 0}
				<p class="hint">{t('reader.sources.none')}</p>
			{:else}
				<ul class="libraries" aria-labelledby="libraries-heading">
					{#each here as source (source.id)}
						<li><Row label={source.name} href={sourceTabHref(source.id)} /></li>
					{/each}
				</ul>
			{/if}
		</section>
	{/if}
</div>

<style>
	.top {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin-inline-start: calc(-1 * var(--space-2));
	}

	.top h1 {
		margin: 0;
		min-width: 0;
	}

	section {
		margin-top: var(--space-6);
	}

	.hint {
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.libraries {
		list-style: none;
		margin: 0;
		padding: 0;
	}
</style>
