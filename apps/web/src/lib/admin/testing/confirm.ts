// Test helper (#367): confirms the admin confirm sheet titled `title` with a password; the sheet says the action is
// logged and keeps its button off until the password is there.
import { fireEvent, screen, within } from '@testing-library/svelte';
import { expect } from 'vitest';

/**
 * Test helper: confirms the admin confirm sheet titled `title` with a password, checking its note and disabled
 * button on the way; returns the sheet.
 */
export async function confirmWithPassword(title: string, confirm: string, password = 'own-pw'): Promise<HTMLElement> {
	const sheet = await screen.findByRole('dialog', { name: title });
	expect(within(sheet).getByText('It’s noted in the activity log.')).toBeTruthy();
	const button = within(sheet).getByRole('button', { name: confirm }) as HTMLButtonElement;
	expect(button.disabled).toBe(true);
	await fireEvent.input(within(sheet).getByLabelText('Your own password, to confirm'), {
		target: { value: password }
	});
	await fireEvent.click(button);
	return sheet;
}
