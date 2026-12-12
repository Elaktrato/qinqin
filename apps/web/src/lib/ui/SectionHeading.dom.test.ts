import { render, screen } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import SectionHeading from './SectionHeading.svelte';
import source from './SectionHeading.svelte?raw';
import sectionSource from './Section.svelte?raw';

const css = source.slice(source.indexOf('<style>'));

describe('SectionHeading', () => {
	it('is a heading at the given level whose name is the sentence-case text', () => {
		render(SectionHeading, { text: 'In “Study all”', level: 3, id: 'h1' });
		const h = screen.getByRole('heading', { level: 3, name: 'In “Study all”' });
		expect(h.id).toBe('h1');
		expect(h.textContent).toBe('In “Study all”');
	});

	it('draws upper case with tokens: 12px, weight 700, tracking, muted, a 1px line rule (design §5)', () => {
		expect(css).toMatch(/font-size: var\(--font-size-section\)/);
		expect(css).toMatch(/font-weight: var\(--weight-bold\)/);
		expect(css).toMatch(/letter-spacing: var\(--tracking-section\)/);
		expect(css).toMatch(/text-transform: uppercase/);
		expect(css).toMatch(/color: var\(--readable-muted\)/);
		expect(css).toMatch(/border-bottom: 1px solid var\(--line\)/);
	});

	it('keeps a 1rem step from its rule to the content below; a Section does not override it (#505)', () => {
		expect(css).toMatch(/\.section-heading \{[^}]*margin-bottom: var\(--space-4\)/);
		expect(sectionSource.slice(sectionSource.indexOf('<style>'))).not.toMatch(/section-heading/);
	});

	it('shows an action at the end and can take script focus', () => {
		const actions = createRawSnippet(() => ({ render: () => '<a href="#change">Change</a>' }));
		render(SectionHeading, { text: 'Characters', actions, focusable: true });
		expect(screen.getByRole('link', { name: 'Change' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Characters' }).getAttribute('tabindex')).toBe('-1');
	});
});
