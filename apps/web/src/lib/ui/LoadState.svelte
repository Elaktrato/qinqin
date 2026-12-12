<script lang="ts" generics="T">
	// A screen's loaded content and its states in one place (#403; v0.11.0 design §5 "States": one pattern where the
	// content would be). It draws a Resource (resource.svelte.ts) with the library's parts: Skeleton while loading,
	// StateNote for an error (with "Try again"), empty, switched off, no workspace and not found, and the content
	// when ready. A refresh keeps the content; a failed refresh adds one quiet line above it.
	//
	// API: <LoadState resource layout? level? shape? count? loadingLabel? empty? off? noWorkspace? notFound? error?
	//        errorText?>{#snippet children(value)}…{/snippet}</LoadState>
	//   resource     a Resource (from resource(...) in the screen's script)
	//   layout       'page' (default: a whole view) | 'inline' (inside a section) — StateNote's layout
	//   level        the state title's heading level (default 2)
	//   shape, count the Skeleton while loading (default rows × 3); loadingLabel its announced text
	//   empty        { title, text?, action? } — the screen names what is missing ("No cards yet"); without it an
	//                empty value is shown through children like any other
	//   off          { title, text?, action? } — when the gate can say switched off (the title names the feature)
	//   noWorkspace, notFound, error  { title?, text?, action? } — instead of the catalogue defaults
	//   errorText    (error) => the error's line (lib/api's loadErrorText: a known API code, else the default)
	//   An error offers "Try again" (resource.retry) unless `error.action` says otherwise.
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import Button from './Button.svelte';
	import Skeleton from './Skeleton.svelte';
	import StateNote from './StateNote.svelte';
	import type { Resource } from './resource.svelte';

	type Action = { label: string; href?: string; onclick?: (e: MouseEvent) => void };
	type Note = { title?: string; text?: string; action?: Action };

	let {
		resource,
		layout = 'page',
		level = 2,
		shape = 'rows',
		count = 3,
		loadingLabel,
		empty,
		off,
		noWorkspace,
		notFound,
		error,
		errorText,
		children
	}: {
		resource: Resource<T>;
		layout?: 'page' | 'inline';
		level?: 1 | 2 | 3 | 4;
		shape?: 'rows' | 'text' | 'grid';
		count?: number;
		loadingLabel?: string;
		empty?: Note & { title: string };
		off?: Note & { title: string };
		noWorkspace?: Note;
		notFound?: Note;
		error?: Note;
		errorText?: (error: unknown) => string;
		children: Snippet<[T]>;
	} = $props();

	const retry: Action = $derived({ label: t('common.action.retry'), onclick: () => void resource.retry() });
</script>

{#if resource.phase === 'loading'}
	<Skeleton {shape} {count} label={loadingLabel} />
{:else if resource.phase === 'error'}
	<StateNote
		kind="error"
		{layout}
		{level}
		title={error?.title}
		text={error?.text ?? errorText?.(resource.error)}
		action={error?.action ?? retry}
	/>
{:else if resource.phase === 'not-found'}
	<StateNote
		kind="not-found"
		{layout}
		{level}
		title={notFound?.title}
		text={notFound?.text}
		action={notFound?.action}
	/>
{:else if resource.phase === 'no-workspace'}
	<StateNote
		kind="no-workspace"
		{layout}
		{level}
		title={noWorkspace?.title}
		text={noWorkspace?.text}
		action={noWorkspace?.action}
	/>
{:else if resource.phase === 'off'}
	<StateNote kind="off" {layout} {level} title={off?.title} text={off?.text} action={off?.action} />
{:else if resource.phase === 'empty' && empty}
	<StateNote kind="empty" {layout} {level} title={empty.title} text={empty.text} action={empty.action} />
{:else if resource.value !== undefined}
	{#if resource.refreshError !== undefined}
		<p class="not-refreshed" role="status">
			<span>{t('common.notRefreshed')}</span>
			<Button variant="plain" onclick={() => void resource.reload()}>{t('common.action.retry')}</Button>
		</p>
	{/if}
	{@render children(resource.value)}
{/if}

<style>
	.not-refreshed {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		margin: 0 0 var(--space-2);
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.not-refreshed :global(.button) {
		padding-inline: 0;
	}
</style>
