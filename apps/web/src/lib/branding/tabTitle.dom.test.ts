import { describe, expect, it } from 'vitest';
import { watchTitle } from './tabTitle';

describe('watchTitle', () => {
	it('brands the title now and whenever a page sets it, until stopped', async () => {
		document.title = 'Stats · qinqin';
		const stop = watchTitle(document, 'Acme', 'qinqin');
		expect(document.title).toBe('Stats · Acme · qinqin');
		document.title = 'Search · qinqin';
		await new Promise((r) => setTimeout(r, 0));
		expect(document.title).toBe('Search · Acme · qinqin');
		stop();
		document.title = 'Home · qinqin';
		await new Promise((r) => setTimeout(r, 0));
		expect(document.title).toBe('Home · qinqin');
	});
});
