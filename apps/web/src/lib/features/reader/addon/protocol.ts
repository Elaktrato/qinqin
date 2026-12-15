// The messages between the add-on's content script (in the page) and its frame (the add-on's own page in an
// iframe), docs/contracts/addon/README.md "The frame messages" and messages.json. Only the hovered sentence crosses
// to the frame; both sides decode what they receive and ignore anything else (a page can post messages too).

import { SENTENCE_MAX } from '../sentence';
import { MAX_DEPTH } from '../popupStackCore';

/** The type of the one message that is not a frame message: the content script's MessagePort, sent with the frame's key. */
export const CONNECT = 'connect';

export const MESSAGE_LIMITS = { sentenceMax: SENTENCE_MAX, rectsMax: 2 * MAX_DEPTH } as const;

export interface Rect {
	x: number;
	y: number;
	w: number;
	h: number;
}

/** What the page tells the frame. */
export type FrameMessage =
	{ type: 'point'; sentence: string; offset: number; anchor: Rect } | { type: 'noWord' } | { type: 'close' };

/** What the frame tells the page. */
export type PageMessage =
	| { type: 'ready' }
	| { type: 'shown'; start: number; end: number }
	| { type: 'popups'; rects: Rect[] }
	| { type: 'left' }
	| { type: 'closed' };

type Wire<T> = T & { qinqin: 1 };

/** frameMessage: the wire form of a message to the frame. */
export function frameMessage(m: FrameMessage): Wire<FrameMessage> {
	return { qinqin: 1, ...m };
}

/** pageMessage: the wire form of a message to the page. */
export function pageMessage(m: PageMessage): Wire<PageMessage> {
	return { qinqin: 1, ...m };
}

function envelope(data: unknown): Record<string, unknown> | null {
	if (typeof data !== 'object' || data === null || Array.isArray(data)) return null;
	const m = data as Record<string, unknown>;
	return m.qinqin === 1 && typeof m.type === 'string' ? m : null;
}

function rect(v: unknown): Rect | null {
	if (typeof v !== 'object' || v === null) return null;
	const r = v as Record<string, unknown>;
	const n = (k: string): number | null =>
		typeof r[k] === 'number' && Number.isFinite(r[k]) ? (r[k] as number) : null;
	const [x, y, w, h] = [n('x'), n('y'), n('w'), n('h')];
	if (x === null || y === null || w === null || h === null || w < 0 || h < 0) return null;
	return { x, y, w, h };
}

const isIndex = (v: unknown): v is number => typeof v === 'number' && Number.isSafeInteger(v) && v >= 0;

/** parseFrameMessage decodes a message the frame received; null for anything that is not one. */
export function parseFrameMessage(data: unknown): FrameMessage | null {
	const m = envelope(data);
	if (m === null) return null;
	switch (m.type) {
		case 'point': {
			if (typeof m.sentence !== 'string') return null;
			const length = Array.from(m.sentence).length;
			if (length === 0 || length > MESSAGE_LIMITS.sentenceMax) return null;
			if (!isIndex(m.offset) || m.offset >= length) return null;
			const anchor = rect(m.anchor);
			return anchor === null ? null : { type: 'point', sentence: m.sentence, offset: m.offset, anchor };
		}
		case 'noWord':
		case 'close':
			return { type: m.type };
	}
	return null;
}

/** parsePageMessage decodes a message the page received from the frame; null for anything that is not one. */
export function parsePageMessage(data: unknown): PageMessage | null {
	const m = envelope(data);
	if (m === null) return null;
	switch (m.type) {
		case 'shown':
			return isIndex(m.start) && isIndex(m.end) && m.start < m.end
				? { type: 'shown', start: m.start, end: m.end }
				: null;
		case 'popups': {
			if (!Array.isArray(m.rects) || m.rects.length > MESSAGE_LIMITS.rectsMax) return null;
			const rects = m.rects.map(rect);
			return rects.every((r) => r !== null) ? { type: 'popups', rects: rects as Rect[] } : null;
		}
		case 'ready':
		case 'left':
		case 'closed':
			return { type: m.type };
	}
	return null;
}
