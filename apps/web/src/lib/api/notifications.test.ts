import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/notifications/items.json';
import { decodeInbox, NOTIFICATION_KINDS, NOTIFICATION_LIMITS, type NotificationItem } from './notifications.ts';

// docs/contracts/notifications/items.json (compared with the server by notify/contract_test.go): every item has
// exactly the members the client reads and decodes unchanged.
const keys = (o: object) => Object.keys(o).sort();
const ITEM: (keyof NotificationItem)[] = [
	'id',
	'kind',
	'at',
	'read',
	'actor',
	'subject',
	'detail',
	'ref',
	'count',
	'phase',
	'request'
];

describe('notifications items.json', () => {
	it('decodes the list unchanged', () => {
		expect(decodeInbox(fx.list.answer)).toEqual(fx.list.answer);
		for (const it of fx.list.answer.items) expect(keys(it)).toEqual([...ITEM].sort());
	});
	it('the kinds and the limits', () => {
		expect([...NOTIFICATION_KINDS]).toEqual(fx.kinds.map((k) => k.kind));
		expect(NOTIFICATION_LIMITS).toEqual(fx.limits);
	});
	it('drops an item of a kind this client does not know, and reads a broken answer as empty', () => {
		const raw = { unread: 2, items: [{ ...fx.list.answer.items[0], kind: 'later' }, fx.list.answer.items[1]] };
		expect(decodeInbox(raw).items.map((i) => i.id)).toEqual([40]);
		expect(decodeInbox(null)).toEqual({ items: [], unread: 0 });
	});
});
