// The getting-started parts of the library (#368): the password field with its eye, the one-time-code cells and
// the tile checkbox.
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import CheckTile from './CheckTile.svelte';
import OtpField from './OtpField.svelte';
import PasswordField from './PasswordField.svelte';

describe('PasswordField', () => {
	it('is a labelled password input with a named eye that shows and hides it', async () => {
		render(PasswordField, { label: 'Password', name: 'password', autocomplete: 'current-password' });
		const input = screen.getByLabelText('Password') as HTMLInputElement;
		expect(input.type).toBe('password');
		expect(input.getAttribute('autocomplete')).toBe('current-password');
		const eye = screen.getByRole('button', { name: 'Show password' });
		expect(eye.getAttribute('aria-pressed')).toBe('false');
		await fireEvent.click(eye);
		expect(input.type).toBe('text');
		// One name, the state in aria-pressed; the autocomplete hint stays for the password manager.
		expect(screen.getByRole('button', { name: 'Show password' }).getAttribute('aria-pressed')).toBe('true');
		expect(input.getAttribute('autocomplete')).toBe('current-password');
		await fireEvent.click(eye);
		expect(input.type).toBe('password');
	});
});

describe('OtpField', () => {
	it('one labelled text input over six hidden cells; a pasted code with spaces keeps its digits', async () => {
		const { container } = render(OtpField, { label: 'Code from your authenticator app', name: 'code' });
		const input = screen.getByLabelText('Code from your authenticator app') as HTMLInputElement;
		expect(input.getAttribute('autocomplete')).toBe('one-time-code');
		expect(input.getAttribute('inputmode')).toBe('numeric');
		expect(input.maxLength).toBe(6);
		const cells = [...container.querySelectorAll('.cell')];
		expect(cells).toHaveLength(6);
		expect(cells.every((c) => c.getAttribute('aria-hidden') === 'true')).toBe(true);
		input.value = '123 4';
		await fireEvent.input(input);
		expect(input.value).toBe('1234');
		expect(cells.map((c) => c.textContent)).toEqual(['1', '2', '3', '4', '', '']);
		expect(cells.filter((c) => c.classList.contains('filled'))).toHaveLength(4);
	});

	it('the next cell is in the accent while focused; a caller rule cleans; an error is linked', async () => {
		const clean = vi.fn((el: HTMLInputElement) => el.value.toUpperCase().slice(0, 4));
		const { container } = render(OtpField, { label: 'Code', length: 4, clean, error: 'That code is not right.' });
		const input = screen.getByLabelText('Code') as HTMLInputElement;
		await fireEvent.focus(input);
		expect(container.querySelectorAll('.cell')[0].classList.contains('current')).toBe(true);
		input.value = 'ab';
		await fireEvent.input(input);
		expect(clean).toHaveBeenCalled();
		expect(input.value).toBe('AB');
		expect(container.querySelectorAll('.cell')[2].classList.contains('current')).toBe(true);
		expect(input.getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByRole('alert').textContent).toBe('That code is not right.');
		expect(input.getAttribute('aria-describedby')).toBe(screen.getByRole('alert').id);
	});
});

describe('CheckTile', () => {
	it('a labelled checkbox; the tick badge and the ring follow the state', async () => {
		const onchange = vi.fn();
		const { container } = render(CheckTile, { label: 'Chinese', onchange });
		const box = screen.getByRole('checkbox', { name: 'Chinese' }) as HTMLInputElement;
		expect(box.checked).toBe(false);
		expect(container.querySelector('.badge svg')).toBeNull();
		await fireEvent.click(box);
		expect(box.checked).toBe(true);
		expect(onchange).toHaveBeenCalledWith(true);
		expect(container.querySelector('.tile')!.classList.contains('selected')).toBe(true);
		expect(container.querySelector('.badge svg')).not.toBeNull();
	});
});
