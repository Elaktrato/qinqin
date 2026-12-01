import { describe, expect, it } from 'vitest';
import policy from '../../../../../docs/contracts/headers/policy.json';
import { allowedHtml, allowedScriptUrl, installDefaultPolicy, POLICY_NAME } from './trustedTypes';

const origin = 'https://qinqin.example.org';

describe('the default Trusted Types policy (#326)', () => {
	it('passes only the empty string to an HTML sink', () => {
		expect(allowedHtml('')).toBe('');
		for (const html of ['<b>x</b>', ' ', '<img src=x onerror=alert(1)>', 'text']) expect(allowedHtml(html)).toBeNull();
	});

	it('passes only this origin’s built scripts and the service worker as script URLs', () => {
		expect(allowedScriptUrl('/service-worker.js', origin)).toBe(`${origin}/service-worker.js`);
		expect(allowedScriptUrl(`${origin}/_app/immutable/workers/optimizer.worker-BwXe9rcZ.js`, origin)).toBe(
			`${origin}/_app/immutable/workers/optimizer.worker-BwXe9rcZ.js`
		);
		for (const url of [
			'https://evil.example/_app/immutable/workers/x.js',
			'//evil.example/service-worker.js',
			'/service-worker.js?x=1',
			'/service-worker.js#x',
			'/_app/immutable/workers/x.ts',
			'/_app/version.json',
			'/api/backup',
			'/_app/immutable/../../api/x.js',
			'/_app/immutable/%2e%2e/x.js',
			'data:text/javascript,alert(1)',
			'blob:https://qinqin.example.org/0000',
			'javascript:alert(1)',
			`https://user:pw@qinqin.example.org/service-worker.js`,
			''
		]) {
			expect(allowedScriptUrl(url, origin), url).toBeNull();
		}
	});

	it('is the policy name the content security policy allows, beside Svelte’s', () => {
		expect(policy.trustedTypesPolicies).toEqual(['svelte-trusted-html', POLICY_NAME]);
	});

	it('installs once, refuses script text, and does nothing without Trusted Types', () => {
		const made: { name: string; rules: Record<string, unknown> }[] = [];
		const tt = {
			defaultPolicy: null as unknown,
			createPolicy(name: string, rules: Record<string, unknown>) {
				made.push({ name, rules });
				this.defaultPolicy = rules;
				return rules;
			}
		};
		expect(installDefaultPolicy(tt, origin)).toBe(true);
		expect(installDefaultPolicy(tt, origin)).toBe(false);
		expect(made.map((m) => m.name)).toEqual(['default']);
		expect(Object.keys(made[0].rules).sort()).toEqual(['createHTML', 'createScriptURL']);
		expect(installDefaultPolicy(undefined, origin)).toBe(false);
		const throwing = {
			defaultPolicy: null,
			createPolicy() {
				throw new TypeError('policy not allowed');
			}
		};
		expect(installDefaultPolicy(throwing, origin)).toBe(false);
	});
});
