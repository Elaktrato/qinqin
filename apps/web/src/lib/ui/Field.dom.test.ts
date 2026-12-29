import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import Field from './Field.svelte';
import FieldHarness from './testing/FieldHarness.svelte';
import source from './Field.svelte?raw';

describe('Field', () => {
	it('labels its input with a visible label', () => {
		render(Field, { label: 'Name', value: 'Mei' });
		const input = screen.getByLabelText('Name') as HTMLInputElement;
		expect(input.tagName).toBe('INPUT');
		expect(input.value).toBe('Mei');
		expect(input.getAttribute('type')).toBe('text');
		const label = document.querySelector('label')!;
		expect(label.className).not.toContain('visually-hidden');
	});

	it('its own label link, invalid state and descriptions win over passed-through attributes', () => {
		render(Field, {
			label: 'Name',
			hint: 'As shown',
			error: 'Too long',
			'aria-invalid': 'false',
			'aria-describedby': 'x'
		});
		const input = screen.getByLabelText('Name');
		expect(input.getAttribute('aria-invalid')).toBe('true');
		expect(input.getAttribute('aria-describedby')).toMatch(/-hint \S+-error x$/);
	});

	it('refuses an empty or blank label', () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		expect(() => render(Field, { label: '' })).toThrow(/label/);
		expect(() => render(Field, { label: ' ' })).toThrow(/label/);
		vi.restoreAllMocks();
	});

	it('can hide the label visually and keep the name (search fields)', () => {
		render(Field, { label: 'Search', type: 'search', hideLabel: true, placeholder: '汉字' });
		const input = screen.getByRole('searchbox', { name: 'Search' });
		expect(input.getAttribute('placeholder')).toBe('汉字');
		expect(document.querySelector('label')!.className).toContain('visually-hidden');
	});

	it('links the hint and the error, and marks the field invalid', () => {
		render(Field, { label: 'Email', hint: 'We never share it', error: 'Not an email address' });
		const input = screen.getByLabelText('Email');
		expect(input.getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByRole('textbox', { description: 'We never share it Not an email address' })).toBe(input);
	});

	it('has no aria-invalid and no description when there is neither', () => {
		render(Field, { label: 'Title' });
		const input = screen.getByLabelText('Title');
		expect(input.hasAttribute('aria-invalid')).toBe(false);
		expect(input.hasAttribute('aria-describedby')).toBe(false);
	});

	it('is a textarea when multiline', () => {
		render(Field, { label: 'Note', multiline: true });
		expect(screen.getByLabelText('Note').tagName).toBe('TEXTAREA');
	});

	it('binds its value both ways', async () => {
		render(FieldHarness);
		const input = screen.getByLabelText('Word') as HTMLInputElement;
		await fireEvent.input(input, { target: { value: '学' } });
		expect(screen.getByTestId('echo').textContent).toBe('学');
	});

	it('is a filled box with a full edge (never like a heading or a label); a 2px focus-colour edge marks focus', () => {
		const css = source.slice(source.indexOf('<style>'));
		expect(css).toMatch(/\.control \{[^}]*border: 1px solid [^;]*var\(--readable-muted\)/);
		expect(css).toMatch(/\.control \{[^}]*background: var\(--raised\)/);
		expect(css).toMatch(/\.label \{[^}]*color: var\(--text\)/);
		expect(css).toMatch(/:focus-within \{[^}]*outline: 2px solid var\(--focus-colour\)/);
		expect(css).toMatch(/color: var\(--readable-bad\)/);
		expect(css).toMatch(/var\(--bad\)/);
		expect(css).toMatch(/@media \(forced-colors: active\)/);
	});
});
