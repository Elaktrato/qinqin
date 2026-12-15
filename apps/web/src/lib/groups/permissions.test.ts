import { describe, expect, it } from 'vitest';
import { Permissions } from './permissions.svelte';

function make(answer: unknown, alive = () => true) {
	const calls: string[] = [];
	const api = (async (path: string) => {
		calls.push(path);
		if (answer instanceof Error) throw answer;
		return answer;
	}) as never;
	return { p: new Permissions({ api, alive }), calls };
}

describe('Permissions (session state)', () => {
	it('allows everything until the answer is in', () => {
		const { p } = make({});
		expect(p.status).toBe('idle');
		expect(p.can('aiOwnKey')).toBe(true);
	});
	it('hides what the answer denies', async () => {
		const { p, calls } = make({
			permissions: {
				aiOwnKey: { allowed: false, reason: 'denied' },
				uploadTexts: { allowed: true, reason: 'group' }
			}
		});
		await p.load();
		expect(calls).toEqual(['/api/account/permissions']);
		expect(p.status).toBe('ready');
		expect(p.can('aiOwnKey')).toBe(false);
		expect(p.can('uploadTexts')).toBe(true);
		expect(p.can('changeTheme')).toBe(true);
	});
	it('a failed load keeps everything allowed (the server still refuses)', async () => {
		const { p } = make(new Error('offline'));
		await p.load();
		expect(p.status).toBe('error');
		expect(p.can('changeLanguage')).toBe(true);
	});
	it('a late answer of an ended session sets nothing', async () => {
		const { p } = make({ permissions: { aiOwnKey: { allowed: false, reason: 'denied' } } }, () => false);
		await p.load();
		expect(p.can('aiOwnKey')).toBe(true);
	});
	it('ignores malformed decisions', async () => {
		const { p } = make({ permissions: { aiOwnKey: { allowed: 'no' }, changeTheme: null } });
		await p.load();
		expect(p.can('aiOwnKey')).toBe(true);
	});
});
