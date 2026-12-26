import { describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { itemChoice } from './choice.svelte';
import type { DrillAnswerInput, DrillItem } from './types';

function setup(right = 'b') {
	const props = $state({ item: { key: 'one' } as DrillItem, answered: false });
	const answers: DrillAnswerInput[] = [];
	const onAnswer = vi.fn((a: DrillAnswerInput) => answers.push(a));
	const choice = itemChoice(
		() => ({ ...props, onAnswer }),
		(c) => c === right
	);
	return { props, choice, answers, onAnswer };
}

describe('itemChoice', () => {
	it('grades a right pick Good and a wrong one Again, with the choice as given', () => {
		const a = setup();
		a.choice.pick('b');
		expect(a.answers).toEqual([{ mode: 'choose', grade: 3, extra: { given: 'b' } }]);
		const b = setup();
		b.choice.pick('c');
		expect(b.answers).toEqual([{ mode: 'choose', grade: 1, extra: { given: 'c' } }]);
	});

	it('takes one pick per item and none on an answered item', () => {
		const s = setup();
		expect(s.choice.picked).toBeNull();
		expect(s.choice.done).toBe(false);
		s.choice.pick('a');
		s.choice.pick('b');
		expect(s.onAnswer).toHaveBeenCalledTimes(1);
		expect(s.choice.picked).toBe('a');
		expect(s.choice.done).toBe(true);

		const t = setup();
		t.props.answered = true;
		flushSync();
		expect(t.choice.done).toBe(true);
		t.choice.pick('b');
		expect(t.onAnswer).not.toHaveBeenCalled();
	});

	it('forgets the pick when the next item comes', () => {
		const s = setup();
		s.choice.pick('a');
		s.props.item = { key: 'two' };
		flushSync();
		expect(s.choice.picked).toBeNull();
		expect(s.choice.done).toBe(false);
		s.choice.pick('b');
		expect(s.answers.map((a) => a.grade)).toEqual([1, 3]);
	});
});
