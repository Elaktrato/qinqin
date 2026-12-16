<script lang="ts">
	import { useSession } from '#lib/context/context.ts';
	import { onStudyChange } from '#lib/studycore/data.ts';
	import PopupFrameView from '../PopupFrameView.svelte';
	import { popupRects } from './frame';
	import type { FrameHost } from './frameHost.svelte';
	import { loadStateLine } from './wordStates';

	// The add-on frame's popups (#58): the reader's PopupFrameView for every frame of the host's stack, the word state
	// line from the workspace's known index, and the popups' rectangles reported to the page whenever they change.
	let { host, workspaceId }: { host: FrameHost; workspaceId: number } = $props();
	const session = useSession();

	// Every tab has a frame (#595): the workspace's study history (the state line's known index, and the popup's own
	// ring and deck buttons) is read once the tab shows its first popup, not when the frame starts. A tab the learner
	// never looks anything up in downloads none of it.
	let looked = $state(false);
	$effect(() => {
		if (host.info !== null) looked = true;
	});

	let stateLine = $state<((entryId: number) => string) | null>(null);
	$effect(() => {
		if (!looked) return;
		const ws = workspaceId;
		let live = true;
		const load = (): void =>
			void loadStateLine(session, ws).then(
				(line) => {
					if (live) stateLine = line;
				},
				() => undefined
			);
		load();
		const off = onStudyChange(session.study, (changed) => {
			if (changed === ws) load();
		});
		return () => {
			live = false;
			off();
		};
	});

	let root = $state<HTMLElement | null>(null);
	$effect(() => {
		const el = root;
		if (el === null) return;
		const report = (): void => host.reportRects(popupRects(el));
		const observer = new MutationObserver(report);
		observer.observe(el, { subtree: true, childList: true, attributes: true, characterData: true });
		window.addEventListener('resize', report);
		report();
		return () => {
			observer.disconnect();
			window.removeEventListener('resize', report);
		};
	});
</script>

<div class="addon" bind:this={root}>
	{#if host.info}
		{#each host.stack.frames as frame (frame.id)}
			<PopupFrameView {frame} info={host.info} lookup={host} studyWorkspaceId={workspaceId} {stateLine} />
		{/each}
	{/if}
</div>

<style>
	.addon {
		display: contents;
	}
</style>
