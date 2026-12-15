import { afterEach, describe, expect, it, vi } from 'vitest';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));

import fx from '../../../../../docs/contracts/uploads/answers.json';
import intake from '../../../../../docs/contracts/uploads/intake.json';
import { ApiError, setApiObserver } from './client';
import { uploadWithProgress } from './upload';

// docs/contracts/uploads/answers.json (compared with a live server by contract_dictionary_test.go): every refusal
// of the intake reaches the caller of uploadWithProgress as an ApiError with its status, code and body.
class FakeXHR {
	status = 0;
	responseText = '';
	upload = { onprogress: null };
	onload: (() => void) | null = null;
	onerror: (() => void) | null = null;
	onabort: (() => void) | null = null;
	open() {}
	setRequestHeader() {}
	send() {}
	abort() {}
}

async function refusal(status: number, answer: object): Promise<ApiError> {
	const x = new FakeXHR();
	const pending = uploadWithProgress('/api/admin/packs', new FormData(), {
		xhr: () => x as unknown as XMLHttpRequest
	});
	x.status = status;
	x.responseText = JSON.stringify(answer);
	x.onload?.();
	const err = await pending.catch((e: unknown) => e);
	expect(err).toBeInstanceOf(ApiError);
	return err as ApiError;
}

const rule = (name: string) => intake.rules.find((r) => r.name === name);

describe('uploads answers.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		setApiObserver(null);
	});

	it('the codes are intake.json’s', () => {
		expect(fx.badType.answer.error).toBe(rule('pack')?.badType.code);
		expect(fx.badType.status).toBe(rule('pack')?.badType.status);
		expect(fx.tooLarge.answer.error).toBe(rule('theme')?.tooLarge.code);
		expect(fx.tooLarge.status).toBe(rule('theme')?.tooLarge.status);
		expect(fx.malformed.answer.error).toBe(intake.shared.malformed.code);
		expect(fx.malformed.status).toBe(intake.shared.malformed.status);
	});

	it.each(['badType', 'tooLarge', 'signedOut', 'malformed'] as const)(
		'uploadWithProgress() rejects %s with its status, code and body',
		async (member) => {
			const { status, answer } = fx[member];
			const err = await refusal(status, answer);
			expect(err.status).toBe(status);
			expect(err.code).toBe(answer.error);
			expect(err.body).toEqual(answer);
			expect(Object.keys(answer).sort()).toEqual(['error', 'message']);
		}
	);
});
