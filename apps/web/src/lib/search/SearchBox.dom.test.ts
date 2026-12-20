// The search form (#712): in a Russian workspace the keyboard toggle sits at the end of the field, and the keyboard's
// Search key submits what its keys typed; a language without a layout has no toggle.
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import SearchBox from './SearchBox.svelte';

function open(language: string, onsubmit = vi.fn((event: SubmitEvent) => event.preventDefault())) {
	const ctx = testContext();
	const ws = { id: 3, language, name: '', settings: {}, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	render(SearchBox, { props: { lang: language, onsubmit }, context: ctx.context });
	return onsubmit;
}

afterEach(() => {
	cleanup();
	localStorage.clear();
});

describe('SearchBox', () => {
	it('a Russian workspace types the query with the keyboard and searches with its Search key', async () => {
		const onsubmit = open('ru');
		await fireEvent.click(screen.getByRole('button', { name: 'On-screen keyboard' }));
		const keys = screen.getByRole('group', { name: 'Russian keyboard' });
		for (const letter of 'еще') await fireEvent.click(within(keys).getByRole('button', { name: letter }));
		expect((screen.getByRole('searchbox') as HTMLInputElement).value).toBe('еще');
		await fireEvent.click(within(keys).getByRole('button', { name: 'Search' }));
		expect(onsubmit).toHaveBeenCalledOnce();
	});

	it('a Japanese workspace has no keyboard toggle', () => {
		open('ja');
		expect(screen.queryByRole('button', { name: 'On-screen keyboard' })).toBeNull();
	});
});
