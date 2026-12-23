import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import type { SearchHit, Workspace } from '#lib/api/types.ts';
import { testContext, updateWorkspaces } from '#lib/testing/context.ts';
import CharacterParts from './CharacterParts.svelte';

afterEach(cleanup);

function context() {
	const ctx = testContext();
	const ws: Workspace = { id: 4, language: 'ko', name: '', settings: {}, updatedAt: 't' };
	updateWorkspaces(ctx.session.workspaces, () => ({ list: [ws], current: ws }));
	return ctx.context;
}

const hit = (id: number, written: string, pron: string) =>
	({
		id,
		written,
		language: 'ko',
		kind: 'word',
		readings: [{ type: 'pron', value: pron }],
		senses: []
	}) as unknown as SearchHit;

describe('CharacterParts: the words written with a Hanja (#209 K9)', () => {
	it('shows a pronunciation in brackets, and none where it sounds as written', () => {
		render(CharacterParts, {
			props: {
				written: '學',
				kind: 'character',
				language: 'ko',
				tree: [],
				words: [hit(1, '학생', '학쌩'), hit(2, '나무', '나무')]
			},
			context: context()
		});
		const rows = screen.getAllByRole('listitem').map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(rows[0]).toContain('[학쌩]');
		expect(rows[1]).not.toContain('[');
		expect(rows[1]?.match(/나무/g)).toHaveLength(1);
	});
});
