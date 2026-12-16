import { cleanup, render } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import Markdown from './Markdown.svelte';

afterEach(cleanup);

// #339: a legal page is drawn element by element; nothing in its source becomes markup.
describe('Markdown', () => {
	it('draws headings, lists and links, and leaves HTML as text', () => {
		const { container } = render(Markdown, {
			source: '# Terms\n\n<img src=x onerror=alert(1)> **bold**\n\n- [site](https://example.org)\n- [bad](javascript:alert(1))\n\n<script>alert(2)</script>'
		});
		expect(container.querySelector('h2')?.textContent).toBe('Terms');
		expect(container.querySelector('img')).toBeNull();
		expect(container.querySelector('script')).toBeNull();
		expect(container.querySelector('strong')?.textContent).toBe('bold');
		expect(container.textContent).toContain('<img src=x onerror=alert(1)>');
		const links = [...container.querySelectorAll('a')];
		expect(links.map((a) => a.getAttribute('href'))).toEqual(['https://example.org']);
		expect(links[0].getAttribute('rel')).toBe('noopener noreferrer');
		expect(container.querySelectorAll('li')).toHaveLength(2);
	});
});
