import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { barHiddenOn, barItems, MORE } from './barItems';
import { DEFAULT_BAR } from './navLayout';
import type { FrameSection } from './sections';

// docs/contracts/settings/nav-layout.json, `items`: (visible sections, bar) → the bar.
const fixture = JSON.parse(
	readFileSync(resolve(__dirname, '../../../../../docs/contracts/settings/nav-layout.json'), 'utf8')
) as {
	parents: Record<string, string>;
	items: {
		name: string;
		visible: string[];
		bar: string[] | null;
		current: string | null;
		expect: { items: string[]; more: string[]; current: string | null };
	}[];
};

function section(id: string): FrameSection {
	const parent = fixture.parents[id];
	return { id, label: id, href: `/${id}`, icon: 'plugin', match: [`/${id}`], ...(parent ? { parent } : {}) };
}

function ids(visible: string[], bar: readonly string[], current: string | null) {
	const result = barItems(visible.map(section), bar, current);
	return {
		items: result.items.map((item) => (item === MORE ? 'more' : item.id)),
		more: result.more.map((s) => s.id),
		current: result.current
	};
}

describe('barItems: the contract cases', () => {
	it.each(fixture.items.map((c) => [c.name, c] as const))('%s', (_, c) => {
		expect(ids(c.visible, c.bar ?? DEFAULT_BAR, c.current)).toEqual(c.expect);
	});
});

describe('barItems: rules', () => {
	const all = [
		'home',
		'study',
		'reader',
		'search',
		'stats',
		'community',
		'cards-plus',
		'flashcards',
		'journal',
		'grammar'
	];

	it('never more than five items; More only when the list does not fit; every top-level section but Home is reachable', () => {
		for (let n = 1; n <= all.length; n++) {
			const visible = all.slice(0, n);
			for (const bar of [
				DEFAULT_BAR,
				[],
				[...visible].reverse(),
				['stats', 'home', 'stats'],
				['grammar', 'journal']
			]) {
				const r = ids(visible, bar, null);
				expect(r.items.length).toBeLessThanOrEqual(5);
				if (r.items.includes('more')) expect(r.items.at(-1)).toBe('more');
				expect(r.more.length > 0).toBe(r.items.includes('more'));
				const reach = [...r.items.filter((id) => id !== 'more'), ...r.more];
				// Each once.
				expect(new Set(reach).size).toBe(reach.length);
				// The places and plugin sections always; Home and members when pinned, or under More.
				for (const id of visible.filter((v) => v !== 'home' && !fixture.parents[v]))
					expect(reach).toContain(id);
				for (const id of visible.filter((v) => bar.includes(v))) expect(reach).toContain(id);
				if (r.items.includes('more'))
					for (const id of visible.filter((v) => fixture.parents[v])) expect(reach).toContain(id);
			}
		}
	});

	it('the default bar is the five places, whatever members are on', () => {
		expect(
			ids(
				all.filter((id) => id !== 'cards-plus'),
				DEFAULT_BAR,
				null
			).items
		).toEqual([...DEFAULT_BAR]);
	});

	it('a current id that is not visible (a stale path) marks nothing', () => {
		expect(ids(all, DEFAULT_BAR, 'stats-of-a-removed-plugin').current).toBeNull();
	});

	it('keeps the section objects (label, href, icon) for rendering', () => {
		const visible = ['home', 'search', 'reader'].map(section);
		const r = barItems(visible, DEFAULT_BAR, 'search');
		expect(r.items[0]).toBe(visible[2]);
	});
});

describe('barHiddenOn', () => {
	it('hides the bar in the study session and the course lesson player, not on the roadmap (#222)', () => {
		expect(barHiddenOn('/study/session')).toBe(true);
		expect(barHiddenOn('/courses/play/zh-course/hello/words-1')).toBe(true);
		expect(barHiddenOn('/courses')).toBe(false);
		expect(barHiddenOn('/courses/zh-course')).toBe(false);
		expect(barHiddenOn('/courses/player')).toBe(false);
	});
	it('hides it in Setup (#368)', () => {
		expect(barHiddenOn('/setup')).toBe(true);
		expect(barHiddenOn('/settings')).toBe(false);
	});
});
