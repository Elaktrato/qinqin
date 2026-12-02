import { cleanup, render } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import AnnouncementBody from './AnnouncementBody.svelte';

afterEach(cleanup);

// #320 and #326: an announcement's body is user content. It is shown as text nodes and http(s) links only, never
// parsed as HTML, so nothing in it can run a script, load an image or carry a javascript: link.
describe('AnnouncementBody never renders user content as HTML', () => {
	const attacks = [
		'<script>window.__xss = 1</script>',
		'<img src=x onerror="window.__xss = 2">',
		'<a href="javascript:window.__xss=3">click</a>',
		'<svg onload="window.__xss=4"></svg>',
		'<iframe src="https://evil.example"></iframe>',
		'"><style>body{display:none}</style>',
		'javascript:window.__xss=5 data:text/html,<b>x</b>'
	];
	for (const body of attacks) {
		it(JSON.stringify(body), () => {
			const { container } = render(AnnouncementBody, { props: { text: body } });
			const p = container.querySelector('p')!;
			expect(p.textContent).toBe(body);
			expect(container.querySelectorAll('script, img, svg, iframe, style, b').length).toBe(0);
			for (const a of container.querySelectorAll('a')) {
				expect(a.getAttribute('href')).toMatch(/^https?:\/\//i);
				expect(a.getAttribute('rel')).toBe('noopener noreferrer nofollow');
			}
			expect((window as unknown as { __xss?: number }).__xss).toBeUndefined();
		});
	}
	it('turns addresses into links and keeps the rest as text', () => {
		const { container } = render(AnnouncementBody, { props: { text: 'See https://example.org/a.\nThanks' } });
		const links = container.querySelectorAll('a');
		expect(links.length).toBe(1);
		expect(links[0].getAttribute('href')).toBe('https://example.org/a');
		expect(links[0].getAttribute('target')).toBe('_blank');
		expect(container.querySelector('p')!.textContent).toBe('See https://example.org/a.\nThanks');
	});
	it('uses no inline style or script attribute (#326 CSP)', () => {
		const { container } = render(AnnouncementBody, { props: { text: 'x https://example.org' } });
		for (const el of container.querySelectorAll('*')) {
			expect(el.hasAttribute('style')).toBe(false);
			for (const attr of el.getAttributeNames()) expect(attr.startsWith('on')).toBe(false);
		}
	});
});
