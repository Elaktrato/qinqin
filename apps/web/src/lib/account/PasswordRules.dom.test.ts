import { cleanup, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import PasswordRules from './PasswordRules.svelte';
import { DEFAULT_POLICY } from './passwordRules';

afterEach(cleanup);

describe('PasswordRules', () => {
	it('ticks each rule as it is met and tells screen readers', () => {
		render(PasswordRules, { props: { id: 'r', password: 'abc1', username: 'alice', policy: { ...DEFAULT_POLICY, minLength: 14, notCommon: true } } });
		const list = screen.getByRole('list', { name: 'Password rules' });
		const items = [...list.querySelectorAll('li')].map((li) => li.textContent?.replace(/\s+/g, ' ').trim());
		expect(items).toEqual([
			'○ Not yet: At least 14 characters',
			'✓ Met: A number',
			'○ Not yet: An uppercase letter',
			'✓ Met: A lowercase letter',
			'○ Not yet: A special character, such as ! or %',
			'✓ Met: Not your username',
			'· Not a common password (checked when you save)'
		]);
	});
});
