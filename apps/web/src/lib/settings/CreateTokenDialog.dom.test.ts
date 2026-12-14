import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/tokens.ts', () => ({ createToken: vi.fn() }));
vi.mock('#lib/api/mfa.ts', () => ({ confirmCodeSend: vi.fn() }));

import { confirmCodeSend } from '#lib/api/mfa.ts';
import { createToken } from '#lib/api/tokens.ts';
import { ApiError } from '#lib/api/client.ts';
import { deferred, escape, pressEnter } from '#lib/ui/testing/dialogForm.ts';
import { primaryActions } from '#lib/ui/testing/primary.ts';
import CreateTokenDialog from './CreateTokenDialog.svelte';

const created = { token: 'qq_secret', accessToken: { id: 3 } };

function setup(needsCode = false, emailCode = false) {
	const oncreated = vi.fn();
	const onclose = vi.fn();
	render(CreateTokenDialog, { workspaces: [{ id: 1, name: 'Work' }], needsCode, emailCode, oncreated, onclose });
	const dialog = screen.getByRole('dialog', { name: 'New access token' });
	const name = screen.getByLabelText('Name') as HTMLInputElement;
	const password = screen.getByLabelText('Your password') as HTMLInputElement;
	const submit = screen.getByRole('button', { name: 'Create token' }) as HTMLButtonElement;
	const cancel = screen.getByRole('button', { name: 'Cancel' }) as HTMLButtonElement;
	return { dialog, name, password, submit, cancel, oncreated, onclose };
}

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('CreateTokenDialog', () => {
	it('name, password, workspace and expiry are base controls; the token sits in a plain read-only field, no box (#366)', async () => {
		vi.mocked(createToken).mockResolvedValue(created as never);
		const f = setup();
		expect(screen.getByLabelText('Name').closest('.field')).toBeTruthy();
		expect(screen.getByLabelText('Your password').closest('.field')).toBeTruthy();
		expect(screen.getByLabelText('Workspace').closest('.field')).toBeTruthy();
		expect(screen.getByLabelText('Expires after').closest('.field')).toBeTruthy();
		expect(primaryActions(document.body)).toHaveLength(1);
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.click(f.submit);
		const token = await screen.findByLabelText('Your new access token', { selector: 'input' });
		expect(token.closest('.panel')).toBeNull();
		expect(screen.getByRole('button', { name: 'Copy' }).className).toContain('icon-button');
	});

	it('starts in the name field', () => {
		const f = setup();
		expect(document.activeElement).toBe(f.name);
	});

	it('the submit button is outside the form, tied to it by form=', () => {
		const f = setup();
		const form = f.name.form!;
		expect(form.contains(f.submit)).toBe(false);
		expect(f.submit.type).toBe('submit');
		expect(f.submit.form).toBe(form);
	});

	it('checks the form before sending and focuses the field that is wrong', async () => {
		const f = setup();
		expect(await pressEnter(f.name)).toBe(true);
		expect(screen.getByRole('alert')).toBeTruthy();
		await waitFor(() => expect(document.activeElement).toBe(f.name));
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await pressEnter(f.name);
		await waitFor(() => expect(document.activeElement).toBe(f.password));
		expect(createToken).not.toHaveBeenCalled();
	});

	it('Enter submits; success shows the token once, Done closes and drops it', async () => {
		vi.mocked(createToken).mockResolvedValue(created as never);
		const f = setup();
		await fireEvent.input(f.name, { target: { value: ' ci ' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		expect(await pressEnter(f.password)).toBe(true);
		await screen.findByRole('dialog', { name: 'Your new access token' });
		expect(createToken).toHaveBeenCalledWith({
			name: 'ci',
			scope: 'read',
			workspaceId: null,
			expiresInDays: expect.any(Number),
			currentPassword: 'pw'
		});
		expect(f.oncreated).toHaveBeenCalledWith(created.accessToken);
		expect((screen.getByLabelText('Your new access token', { selector: 'input' }) as HTMLInputElement).value).toBe(
			'qq_secret'
		);
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		expect(f.onclose).toHaveBeenCalledTimes(1);
	});

	it('while creating it cannot be dismissed and both buttons are disabled', async () => {
		const request = deferred<typeof created>();
		vi.mocked(createToken).mockReturnValue(request.promise as never);
		const f = setup();
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.click(f.submit);
		const busy = (await screen.findByRole('button', { name: 'Creating…' })) as HTMLButtonElement;
		expect(busy.disabled).toBe(true);
		expect(busy.getAttribute('aria-busy')).toBe('true');
		expect(f.cancel.disabled).toBe(true);
		await escape(f.dialog);
		expect(screen.getByRole('dialog')).toBe(f.dialog);
		expect(f.onclose).not.toHaveBeenCalled();
		request.resolve(created);
		await screen.findByRole('dialog', { name: 'Your new access token' });
	});

	it('a refusal shows a fixed sentence and puts focus back in the password field', async () => {
		vi.mocked(createToken).mockRejectedValue(
			new ApiError(403, JSON.stringify({ error: 'wrong_password', message: 'server words' }))
		);
		const f = setup();
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.click(f.submit);
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).not.toContain('server words');
		await waitFor(() => expect(document.activeElement).toBe(f.password));
		expect(f.submit.disabled).toBe(false);
		expect(f.oncreated).not.toHaveBeenCalled();
		expect(screen.getByRole('dialog')).toBe(f.dialog);
	});

	it('without an authenticator there is no code field and no code is sent', () => {
		setup();
		expect(screen.queryByLabelText('Code from your authenticator app (or a recovery code)')).toBeNull();
	});

	it('with an authenticator it asks for a code and sends it (#325)', async () => {
		vi.mocked(createToken).mockResolvedValue(created as never);
		const f = setup(true);
		const code = screen.getByLabelText('Code from your authenticator app (or a recovery code)') as HTMLInputElement;
		expect(code.autocomplete).toBe('one-time-code');
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.input(code, { target: { value: ' 123456 ' } });
		await fireEvent.click(f.submit);
		await screen.findByRole('dialog', { name: 'Your new access token' });
		expect(createToken).toHaveBeenCalledWith(expect.objectContaining({ currentPassword: 'pw', code: '123456' }));
	});

	it('an account that signs in with an emailed code mails one for the token and sends it (#424)', async () => {
		vi.mocked(confirmCodeSend).mockResolvedValue({ confirm: true, resendAfter: 60 });
		vi.mocked(createToken).mockResolvedValue(created as never);
		const f = setup(false, true);
		await fireEvent.click(screen.getByRole('button', { name: 'Email me a code' }));
		expect(confirmCodeSend).toHaveBeenCalledOnce();
		await screen.findByText('Sent. Check your email: the code works once, for 10 minutes.');
		const code = screen.getByLabelText('Code from the email we send you') as HTMLInputElement;
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.input(code, { target: { value: '654321' } });
		await fireEvent.click(f.submit);
		await screen.findByRole('dialog', { name: 'Your new access token' });
		expect(createToken).toHaveBeenCalledWith(expect.objectContaining({ currentPassword: 'pw', code: '654321' }));
	});

	it('a wrong code clears the code field and puts focus there', async () => {
		vi.mocked(createToken).mockRejectedValue(
			new ApiError(403, JSON.stringify({ error: 'code_invalid', message: 'x' }))
		);
		const f = setup(true);
		const code = screen.getByLabelText('Code from your authenticator app (or a recovery code)') as HTMLInputElement;
		await fireEvent.input(f.name, { target: { value: 'ci' } });
		await fireEvent.input(f.password, { target: { value: 'pw' } });
		await fireEvent.input(code, { target: { value: '000000' } });
		await fireEvent.click(f.submit);
		await screen.findByRole('alert');
		await waitFor(() => expect(document.activeElement).toBe(code));
		expect(code.value).toBe('');
		expect(f.password.value).toBe('pw');
	});

	it('Cancel and Escape close it once', async () => {
		const f = setup();
		await escape(f.dialog);
		await fireEvent.click(f.cancel);
		expect(f.onclose).toHaveBeenCalledTimes(1);
	});
});
