import { testContext, updateWorkspaces, type TestContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '#lib/api/types.ts';

import VisualAidsSettings from './VisualAidsSettings.svelte';

let ctx: TestContext = testContext();

function open(settings: Record<string, unknown> = {}, language = 'zh') {
	const ws: Workspace = { id: 4, language, name: '', settings, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return render(VisualAidsSettings, { context: ctx.context });
}

beforeEach(() => {
	ctx = testContext();
	vi.spyOn(ctx.session.workspaces, 'setSettings').mockResolvedValue({} as never);
});
afterEach(() => {
	cleanup();
	vi.restoreAllMocks();
});

describe('Settings > Study > Visual aids (#212)', () => {
	it('has a switch per aid, all on by default', () => {
		open();
		for (const name of [
			'Pictures',
			'Tone colours',
			'Tone contour',
			'Character anatomy',
			'Grammar diagrams',
			'Word maps'
		]) {
			expect((screen.getByRole('checkbox', { name }) as HTMLInputElement).checked).toBe(true);
		}
	});

	it('lists only the aids that apply to the workspace language', () => {
		const names = () => screen.getAllByRole('checkbox').map((c) => c.closest('label')?.textContent?.trim());
		open({}, 'zh');
		expect(names()).toEqual([
			'Pictures',
			'Tone colours',
			'Tone contour',
			'Character anatomy',
			'Grammar diagrams',
			'Word maps'
		]);
		cleanup();
		open({}, 'ja');
		expect(names()).toEqual([
			'Pictures',
			'Character anatomy',
			'Grammar diagrams',
			'Word maps',
			'Pitch-accent lines'
		]);
		cleanup();
		open({}, 'de');
		expect(names()).toEqual(['Pictures', 'Gender colours', 'Case colours']);
		cleanup();
		open({}, 'es');
		expect(names()).toEqual(['Pictures', 'Gender colours']);
	});

	it('shows the stored choice', () => {
		open({ visualAids: { toneColors: false } });
		expect((screen.getByRole('checkbox', { name: 'Tone colours' }) as HTMLInputElement).checked).toBe(false);
		expect((screen.getByRole('checkbox', { name: 'Pictures' }) as HTMLInputElement).checked).toBe(true);
	});

	it('the contour is its own switch, on by default, and is saved alone', async () => {
		open();
		expect((screen.getByRole('checkbox', { name: 'Tone contour' }) as HTMLInputElement).checked).toBe(true);
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Tone contour' }));
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { visualAids: { toneContour: false } })
		);
	});

	it('an older stored "tone colours off" shows the contour off too (it was one switch)', () => {
		open({ visualAids: { toneColors: false } });
		expect((screen.getByRole('checkbox', { name: 'Tone contour' }) as HTMLInputElement).checked).toBe(false);
	});

	it('saves one switch by merge patch', async () => {
		open();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Character anatomy' }));
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { visualAids: { anatomy: false } })
		);
	});

	it('previews the tone colours and contours even when the switch is off', () => {
		const { container } = open({ visualAids: { toneColors: false } });
		expect(container.querySelectorAll('[data-testid="tone-preview"] .syl')).toHaveLength(5);
		expect(container.querySelectorAll('[data-testid="tone-preview"] .contour')).toHaveLength(0);
		expect(container.querySelectorAll('[data-testid="contour-preview"] .contour')).toHaveLength(5);
		expect(screen.getByTestId('anatomy-preview').textContent).toContain('明');
		expect(container.querySelectorAll('[data-testid="diagram-preview"] li')).toHaveLength(4);
		expect(container.querySelectorAll('[data-testid="word-map-preview"] .branch')).toHaveLength(2);
	});

	it('shows a failed save', async () => {
		vi.spyOn(ctx.session.workspaces, 'setSettings').mockRejectedValue(new Error('offline'));
		open();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Pictures' }));
		await waitFor(() => expect(screen.getByRole('alert')).toBeTruthy());
	});

	it('the pitch-accent lines are their own switch with a preview that names each line (#281)', async () => {
		open({ visualAids: { pitchAccent: false } }, 'ja');
		const preview = screen.getByTestId('pitch-preview');
		expect([...preview.querySelectorAll('[role="img"]')].map((i) => i.getAttribute('aria-label'))).toEqual([
			'Pitch of はし: odaka, drops after mora 2',
			'Pitch of さくら: heiban, no drop'
		]);
		expect(preview.querySelector('.pitch-credit')).toBeNull();
		await fireEvent.click(screen.getByRole('checkbox', { name: 'Pitch-accent lines' }));
		await waitFor(() =>
			expect(ctx.session.workspaces.setSettings).toHaveBeenCalledWith(4, { visualAids: { pitchAccent: true } })
		);
	});
});
