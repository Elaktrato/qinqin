import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { featureEnabled } from './index';
import type { FeatureSwitch } from './switches.svelte';
import { effectiveSwitches, workspaceFeaturePatch, workspaceFeatures } from './workspaceSwitches';

const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/features/switches.json'), 'utf8')
) as {
	workspace: {
		apply: {
			name: string;
			account: Record<string, boolean>;
			settings: unknown;
			enabled: Record<string, boolean>;
		}[];
		patch: { name: string; id: string; enabled: boolean; account: boolean; patch: unknown }[];
	};
};

const rows = (account: Record<string, boolean>): FeatureSwitch[] =>
	Object.entries(account).map(([id, enabled]) => ({ id, enabled, updatedAt: null }));

describe('docs/contracts/features/switches.json workspace', () => {
	it.each(fixture.workspace.apply)('$name', ({ account, settings, enabled }) => {
		const list = effectiveSwitches(rows(account), settings);
		for (const [id, on] of Object.entries(enabled)) expect(featureEnabled(id, list), id).toBe(on);
	});

	it.each(fixture.workspace.patch)('$name', ({ id, enabled, account, patch }) => {
		expect(workspaceFeaturePatch(id, enabled, account)).toEqual(patch);
	});
});

describe('workspace feature switches', () => {
	it('never adds a row the account list does not have', () => {
		expect(effectiveSwitches([], { features: { reader: false } })).toEqual([]);
	});

	it('keeps the account list as it is without overrides', () => {
		const account = rows({ reader: true });
		expect(effectiveSwitches(account, { features: {} })).toBe(account);
	});

	it('reads only booleans', () => {
		expect(workspaceFeatures({ features: { reader: false, journal: 1, grammar: null } })).toEqual({
			reader: false
		});
		expect(workspaceFeatures('x')).toEqual({});
	});
});
