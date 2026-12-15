import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import {
	applyWorkspaceOrder,
	moveWorkspace,
	moveWorkspaceTo,
	parseWorkspaceOrder,
	withWorkspaceOrder,
	WORKSPACE_ORDER_KEY
} from './order';

// docs/contracts/settings/workspace-order.json: the user-global keyed row "workspace-order" (#398).
const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/settings/workspace-order.json'), 'utf8')
) as {
	key: string;
	scope: string;
	row: unknown;
	parse: { name: string; value: unknown; expect: number[] }[];
	write: { name: string; stored: unknown; order: number[]; expect: unknown }[];
	apply: { name: string; workspaces: number[]; order: number[]; expect: number[] }[];
	move: { name: string; workspaces: number[]; order: number[]; id: number; direction: -1 | 1; expect: number[] }[];
	moveTo: { name: string; workspaces: number[]; order: number[]; id: number; index: number; expect: number[] }[];
};

const ws = (ids: number[]) => ids.map((id) => ({ id, language: 'zh' }));

describe('workspace-order contract', () => {
	it('names the row', () => {
		expect(WORKSPACE_ORDER_KEY).toBe(fixture.key);
		expect(fixture.scope).toBe('user-global');
		expect(parseWorkspaceOrder(fixture.row)).toEqual((fixture.row as { order: number[] }).order);
	});

	it.each(fixture.parse.map((c) => [c.name, c] as const))('parse: %s', (_, c) => {
		expect(parseWorkspaceOrder(c.value)).toEqual(c.expect);
	});

	it.each(fixture.write.map((c) => [c.name, c] as const))('write: %s', (_, c) => {
		const before = JSON.stringify(c.stored);
		expect(withWorkspaceOrder(c.stored, c.order)).toEqual(c.expect);
		expect(JSON.stringify(c.stored)).toBe(before);
	});

	it.each(fixture.apply.map((c) => [c.name, c] as const))('apply: %s', (_, c) => {
		const list = ws(c.workspaces);
		const out = applyWorkspaceOrder(list, c.order);
		expect(out.map((w) => w.id)).toEqual(c.expect);
		// The same objects, never copies.
		for (const w of out) expect(list).toContain(w);
	});

	it.each(fixture.move.map((c) => [c.name, c] as const))('move: %s', (_, c) => {
		expect(moveWorkspace(ws(c.workspaces), c.order, c.id, c.direction)).toEqual(c.expect);
	});

	it.each(fixture.moveTo.map((c) => [c.name, c] as const))('moveTo: %s', (_, c) => {
		expect(moveWorkspaceTo(ws(c.workspaces), c.order, c.id, c.index)).toEqual(c.expect);
	});
});
