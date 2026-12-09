// fitPad follows what changes the free height (#486): the face header (the tags, one line once the deck names have
// arrived) is watched as well as the pad's container, so the pad takes the height the header frees.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { fitPad } from './padSize';

const observed: Element[] = [];
let notify: (() => void) | null = null;

class FakeResizeObserver {
	constructor(callback: () => void) {
		notify = callback;
	}
	observe(target: Element): void {
		observed.push(target);
	}
	disconnect(): void {
		observed.length = 0;
	}
}

afterEach(() => {
	vi.unstubAllGlobals();
	observed.length = 0;
	notify = null;
	document.body.innerHTML = '';
});

describe('fitPad (#486)', () => {
	it('watches the elements it is given besides the container, and refits when one changes size', () => {
		vi.stubGlobal('ResizeObserver', FakeResizeObserver);
		const frames: FrameRequestCallback[] = [];
		vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => frames.push(cb));
		vi.stubGlobal('cancelAnimationFrame', () => {});
		const head = document.createElement('header');
		const parent = document.createElement('div');
		const pad = document.createElement('div');
		const end = document.createElement('p');
		parent.append(pad, end);
		document.body.append(head, parent);
		const action = fitPad(pad, { end: () => end, watch: () => [head, null] });
		expect(observed).toContain(parent);
		expect(observed).toContain(head);
		expect(observed).toHaveLength(2);
		notify?.();
		expect(frames).toHaveLength(1);
		action.destroy();
		expect(observed).toHaveLength(0);
	});
});
