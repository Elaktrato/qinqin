// The focus frame (design review 2026-12-29): a task flow (a study session, a course lesson, a drill round, a
// practice exam) calls useFocusFrame() while it is on screen, and the root layout hides the app's top bar and the
// phone's bottom bar meanwhile, so the flow's own ✕, progress and one main button are all there is.
import { onMount } from 'svelte';
import { useApp } from '#lib/context/context.ts';

/** useFocusFrame: call in a flow component's setup; the frame's bars come back when it unmounts. */
export function useFocusFrame(): void {
	const app = useApp();
	onMount(() => {
		app.focusFlows += 1;
		return () => {
			app.focusFlows = Math.max(0, app.focusFlows - 1);
		};
	});
}
