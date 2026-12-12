import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import PasswordRules from './PasswordRules.svelte';
import { DEFAULT_POLICY } from './passwordRules';

afterEach(cleanup);

describe('PasswordRules', () => {
	it('ticks each rule as it is met and tells screen readers', () => {
		render(PasswordRules, {
			props: {
				id: 'r',
				password: 'abc1',
				username: 'alice',
				policy: { ...DEFAULT_POLICY, minLength: 14, notCommon: true }
			}
		});
		const list = screen.getByRole('list', { name: 'Password rules' });
		const items = [...list.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(items).toEqual([
			'· Not yet: At least 14 characters',
			'✓ Met: A number',
			'· Not yet: An uppercase letter',
			'✓ Met: A lowercase letter',
			'· Not yet: A special character, such as ! or %',
			'✓ Met: Not your username',
			'· Not a common password (checked when you save)'
		]);
		// The board's two columns; a met rule in the good colour (the tick says it too).
		expect(list.classList.contains('rules')).toBe(true);
		expect([...list.querySelectorAll('li.met')]).toHaveLength(3);
	});

	it('follows the server policy: a rule the server does not ask for is not listed', () => {
		render(PasswordRules, {
			props: {
				id: 'r',
				password: '',
				policy: {
					...DEFAULT_POLICY,
					minLength: 14,
					digit: false,
					upper: false,
					lower: false,
					special: false,
					notUsername: false,
					notCommon: false
				}
			}
		});
		const items = [...screen.getByRole('list', { name: 'Password rules' }).querySelectorAll('li')].map((li) =>
			li.textContent?.replace(/\s+/g, ' ').trim()
		);
		expect(items).toEqual(['· Not yet: At least 14 characters']);
	});
});
