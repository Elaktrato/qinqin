<script lang="ts">
	interface Props {
		/** The primary button: opens the camera on a phone. */
		takeLabel: string;
		/** The secondary button: opens the gallery or the file dialog. */
		chooseLabel: string;
		/** Either input changed; the handler reads (and clears) the input from the event. */
		onPick: (e: Event) => void;
	}

	let { takeLabel, chooseLabel, onPick }: Props = $props();

	const ACCEPT = 'image/jpeg,image/png,image/webp';
</script>

<!-- Two inputs: with `capture` a phone's chooser opens the camera only (no gallery), so the picker is its own button.
     In the Android app both go through the WebView's file chooser (the system camera app, the system picker): no
     camera permission of the app's own. A desktop browser ignores `capture` and opens its file dialog either way. -->
<div class="picks">
	<label class="pick primary">
		<span class="face">{takeLabel}</span>
		<input type="file" accept={ACCEPT} capture="environment" onchange={onPick} />
	</label>
	<label class="pick">
		<span class="face">{chooseLabel}</span>
		<input type="file" accept={ACCEPT} onchange={onPick} />
	</label>
</div>

<style>
	/* The two photo buttons look like the library's (Take a photo the one primary); the native input stays
	   reachable for keyboards and screen readers. */
	.picks {
		display: grid;
		gap: var(--space-2);
	}

	.pick {
		position: relative;
		display: block;
	}

	.pick .face {
		display: flex;
		align-items: center;
		justify-content: center;
		min-height: var(--control-secondary);
		padding: 0 var(--space-4);
		border: var(--outline-width) solid var(--line);
		border-radius: var(--radius-button);
		color: var(--text);
		font-weight: var(--weight-strong);
		cursor: pointer;
	}

	.pick.primary .face {
		min-height: var(--control-primary);
		border-color: transparent;
		background: var(--accent);
		color: var(--on-accent);
	}

	.pick input {
		position: absolute;
		width: 1px;
		height: 1px;
		opacity: 0;
		overflow: hidden;
	}

	.pick:focus-within .face {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
</style>
