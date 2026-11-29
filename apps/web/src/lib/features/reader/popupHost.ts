// What one lookup popup (PopupFrameView) asks of whatever opened it: the stack it belongs to, what the stack shares,
// the pointer delegate that keeps hover grace and nested scanning, and two actions. The reader's LookupController is
// one; the browser add-on's frame (addon/frameHost.svelte.ts) is another (#58).
import type { PopupPointer } from './popupPointer.svelte';
import type { PopupStack } from './popupStack.svelte';
import type { StackInfo } from './useLookup.svelte';

export interface PopupHost {
	readonly stack: PopupStack;
	readonly info: StackInfo | null;
	readonly popups: Pick<PopupPointer, 'enter' | 'leave' | 'move' | 'shiftHeld'>;
	/** Pins the stack while a menu inside a popup is open. */
	hold(on: boolean): void;
	/** Closes the frame and every frame above it (the root closes the stack). */
	closeFrame(id: number): void;
}
