// The admin confirm sheet (#367, AdminConfirm board): a destructive admin action opens a sheet named by its title;
// a re-authenticated one asks for the administrator's own password, then the action's button confirms.
import { expect, type Page } from '@playwright/test';
import { ADMIN } from './build';
import { msg } from './messages';

/** Confirms the open sheet titled `title` with the e2e administrator's password and waits for it to close. */
export async function confirmAsAdmin(page: Page, title: string, confirmLabel: string): Promise<void> {
	const sheet = page.getByRole('dialog', { name: title });
	await expect(sheet).toBeVisible();
	await sheet.getByLabel(msg('common.confirm.password')).fill(ADMIN.password);
	await sheet.getByRole('button', { name: confirmLabel, exact: true }).click();
	await expect(sheet).toBeHidden();
}

/** Confirms the open plain sheet titled `title` (no re-authentication) with its red action. */
export async function confirmPlain(page: Page, title: string, confirmLabel: string): Promise<void> {
	const sheet = page.getByRole('dialog', { name: title });
	await expect(sheet).toBeVisible();
	await sheet.getByRole('button', { name: confirmLabel, exact: true }).click();
	await expect(sheet).toBeHidden();
}
