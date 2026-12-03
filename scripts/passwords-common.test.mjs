import assert from 'node:assert/strict';
import { test } from 'node:test';
import { filterList } from './passwords/build-common.mjs';

test('filterList keeps long lower-cased ASCII entries with a letter and a digit', () => {
	const got = filterList('Password1234\npassword1234\nshort1\nonlyletters\n1234567890\nпароль12345678\nwith space12\n', 10);
	assert.deepEqual(got, ['password1234']);
});
