import { describe, expect, it } from 'vitest';
import fx from '../../../../../docs/contracts/safety/safety.json';
import type { BlockedPerson, Report, ReportInput, Warning } from './safety';

// docs/contracts/safety/safety.json (compared with a real server by contract_safety_test.go): every answer has
// exactly the members the client's types read.
const BLOCK: (keyof BlockedPerson)[] = ['userId', 'username', 'blockedAt'];
const WARNING: (keyof Warning)[] = ['id', 'source', 'group', 'reason', 'message', 'createdAt'];
const REPORT: (keyof Report)[] = [
	'id',
	'target',
	'subject',
	'group',
	'reason',
	'note',
	'status',
	'resolution',
	'hidden',
	'hiddenHere',
	'createdAt',
	'resolvedAt'
];
const keys = (o: object) => Object.keys(o).sort();
const sorted = (k: string[]) => [...k].sort();

describe('safety.json answers decode with the client types', () => {
	it('the blocked list and warnings', () => {
		for (const b of fx.blocks.blocks) expect(keys(b)).toEqual(sorted(BLOCK));
		for (const w of fx.warnings.warnings) expect(keys(w)).toEqual(sorted(WARNING));
	});
	it('a warning never names who reported', () => {
		expect(JSON.stringify(fx.warnings)).not.toContain('reporter');
	});
	it("the server's queue has the reporter; a group's never", () => {
		for (const r of fx.serverQueue.reports) expect(keys(r)).toEqual(sorted([...REPORT, 'reporter']));
		for (const r of fx.groupQueue.reports) expect(keys(r)).toEqual(sorted(REPORT));
		expect(keys(fx.actionAnswer.report)).toEqual(sorted(REPORT));
	});
	it('a report request has the input shape and the answer is empty', () => {
		const input: ReportInput = fx.reportRequest;
		expect(keys(input)).toEqual(['groupId', 'note', 'reason', 'target']);
		expect(fx.reportAnswer).toEqual({});
	});
});
