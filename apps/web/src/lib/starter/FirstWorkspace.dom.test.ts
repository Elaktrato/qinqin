// The account without a workspace (#368, FirstWorkspace board): the States pattern with the logo and one way on.
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import FirstWorkspace from './FirstWorkspace.svelte';

describe('FirstWorkspace', () => {
	it('a title, one line of why, and "Choose a language" opening Setup as the one primary', () => {
		const { container } = render(FirstWorkspace);
		expect(screen.getByRole('heading', { level: 1, name: 'Make your first workspace' })).toBeTruthy();
		expect(screen.getByText(/A workspace holds one language/)).toBeTruthy();
		const go = screen.getByRole('link', { name: 'Choose a language' });
		expect(go.getAttribute('href')).toBe('/setup');
		expect(primaryActions(container)).toEqual([go]);
		expect(container.querySelector('.logo svg')).not.toBeNull();
	});
});
