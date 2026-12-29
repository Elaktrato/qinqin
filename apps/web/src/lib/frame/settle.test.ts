import { describe, expect, it } from 'vitest';
import { shellKnown, type ShellState } from './settle';

const base: ShellState = {
	signedIn: true,
	restricted: false,
	workspacesLoaded: true,
	workspaceError: '',
	featuresStatus: 'ready'
};

describe('shellKnown', () => {
	it('is known signed out and for a restricted session', () => {
		expect(shellKnown({ ...base, signedIn: false, workspacesLoaded: false, featuresStatus: null })).toBe(true);
		expect(shellKnown({ ...base, restricted: true, workspacesLoaded: false, featuresStatus: 'idle' })).toBe(true);
	});

	it('waits for the workspace list and the feature switches', () => {
		expect(shellKnown(base)).toBe(true);
		expect(shellKnown({ ...base, workspacesLoaded: false })).toBe(false);
		expect(shellKnown({ ...base, featuresStatus: 'idle' })).toBe(false);
		expect(shellKnown({ ...base, featuresStatus: 'loading' })).toBe(false);
		expect(shellKnown({ ...base, featuresStatus: null })).toBe(false);
	});

	it('counts a failure as known (the shell shows Try again)', () => {
		expect(shellKnown({ ...base, workspacesLoaded: false, workspaceError: 'offline' })).toBe(true);
		expect(shellKnown({ ...base, featuresStatus: 'error' })).toBe(true);
	});
});
