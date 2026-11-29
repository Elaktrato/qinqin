import { afterEach, describe, expect, it } from 'vitest';
import { acceptPort, frameKey, popupRects } from './frame';

// The add-on frame's side of the connection (#58): it takes one MessagePort, only from its parent and only with the
// key in its own URL (a page cannot read a cross-origin frame's URL, so it cannot forge the key).

function connectEvent(data: unknown, source: unknown, port: MessagePort | null): MessageEvent {
	return new MessageEvent('message', { data, source: source as MessageEventSource, ports: port ? [port] : [] });
}

describe('acceptPort', () => {
	let stop: (() => void) | null = null;
	afterEach(() => stop?.());

	it('takes the first port its parent sends with the key, and no other after it', () => {
		const got: MessagePort[] = [];
		stop = acceptPort(window, 'k123', (p) => got.push(p));
		const one = new MessageChannel();
		const two = new MessageChannel();
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, one.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, two.port2));
		expect(got).toEqual([one.port2]);
		one.port1.close();
		two.port1.close();
	});

	it('refuses a wrong key, another sender, a message without a port and an empty key', () => {
		const got: MessagePort[] = [];
		stop = acceptPort(window, 'k123', (p) => got.push(p));
		const c = new MessageChannel();
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'guess' }, window.parent, c.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, {}, c.port2));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: 'k123' }, window.parent, null));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'point', key: 'k123' }, window.parent, c.port2));
		window.dispatchEvent(connectEvent(null, window.parent, c.port2));
		expect(got).toEqual([]);
		stop();
		stop = acceptPort(window, '', (p) => got.push(p));
		window.dispatchEvent(connectEvent({ qinqin: 1, type: 'connect', key: '' }, window.parent, c.port2));
		expect(got).toEqual([]);
		c.port1.close();
	});
});

describe('frameKey and popupRects', () => {
	it('frameKey is the URL hash without its #', () => {
		expect(frameKey({ hash: '#abc' })).toBe('abc');
		expect(frameKey({ hash: '' })).toBe('');
	});
	it('popupRects reads the boxes of the lookup popups only', () => {
		document.body.innerHTML = '<div data-lookup-popup></div><div></div><div data-lookup-popup></div>';
		const [a, , b] = [...document.body.children] as HTMLElement[];
		a.getBoundingClientRect = () => ({ left: 1, top: 2, width: 3, height: 4 }) as DOMRect;
		b.getBoundingClientRect = () => ({ left: 5, top: 6, width: 7, height: 8 }) as DOMRect;
		expect(popupRects(document.body)).toEqual([
			{ x: 1, y: 2, w: 3, h: 4 },
			{ x: 5, y: 6, w: 7, h: 8 }
		]);
		document.body.innerHTML = '';
	});
});
